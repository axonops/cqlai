package ai

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	anthropicoption "github.com/anthropics/anthropic-sdk-go/option"
	"github.com/openai/openai-go"
	openaioption "github.com/openai/openai-go/option"
)

// providerClient is the SDK client for whichever API a provider speaks: one
// of the two is set. httpClient, when given, carries every request, so a
// caller's proxy and CA bundle apply to them.
type providerClient struct {
	anthropic *anthropic.Client
	openai    *openai.Client
}

func newProviderClient(speaks api, apiKey, baseURL string, httpClient *http.Client) providerClient {
	switch speaks {
	case anthropicAPI:
		opts := []anthropicoption.RequestOption{anthropicoption.WithAPIKey(apiKey)}
		if httpClient != nil {
			opts = append(opts, anthropicoption.WithHTTPClient(httpClient))
		}
		client := anthropic.NewClient(opts...)
		return providerClient{anthropic: &client}
	case openAIAPI:
		opts := []openaioption.RequestOption{
			openaioption.WithAPIKey(apiKey),
			openaioption.WithBaseURL(baseURL),
		}
		if httpClient != nil {
			opts = append(opts, openaioption.WithHTTPClient(httpClient))
		}
		client := openai.NewClient(opts...)
		return providerClient{openai: &client}
	}
	return providerClient{}
}

// clientFor is the client for settings, which ConvertDBConfigToAIConfig has
// filled in, or an error when the provider cannot answer.
func clientFor(settings *AIConfig) (providerClient, error) {
	p, known := providerNamed(Provider(settings.Provider))
	if !known || p.speaks == noAPI {
		return providerClient{}, fmt.Errorf(ErrInvalidProvider, settings.Provider)
	}
	return newProviderClient(p.speaks, settings.APIKey, settings.URL, settings.HTTPClient), nil
}

// CheckProvider sends the provider one short request, without tools, to see
// whether the key and the model are accepted. A refusal is a *ProviderError.
func CheckProvider(ctx context.Context, settings *AIConfig) error {
	client, err := clientFor(settings)
	if err != nil {
		return err
	}
	const prompt = "Reply with the single word OK."
	switch {
	case client.anthropic != nil:
		_, err = client.anthropic.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     anthropic.Model(settings.Model),
			MaxTokens: 16,
			Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(prompt))},
		})
	case takesResponses(settings.URL):
		// The API a question will go to, so that a model that passes here is
		// not refused there.
		_, err = newResponse(ctx, client.openai, settings.Model,
			[]ConversationMessage{{Role: "user", Content: prompt}}, nil)
	default:
		// No token limit: newer OpenAI models refuse max_tokens, and the
		// prompt asks for one word anyway.
		_, err = client.openai.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
			Model:    openai.ChatModel(settings.Model),
			Messages: []openai.ChatCompletionMessageParamUnion{openai.UserMessage(prompt)},
		})
	}
	return providerFailure(ctx, settings.Provider, settings.Model, settings.APIKey, err)
}

// ListProviderModels is every model the provider offers, by the ID it takes
// in a request, sorted. Gemini lists its models as "models/<id>" and is
// asked for them by <id>, so the prefix is taken off.
func ListProviderModels(ctx context.Context, settings *AIConfig) ([]string, error) {
	client, err := clientFor(settings)
	if err != nil {
		return nil, err
	}
	var ids []string
	if client.anthropic != nil {
		pager := client.anthropic.Models.ListAutoPaging(ctx, anthropic.ModelListParams{})
		for pager.Next() {
			ids = append(ids, pager.Current().ID)
		}
		err = pager.Err()
	} else {
		pager := client.openai.Models.ListAutoPaging(ctx)
		for pager.Next() {
			ids = append(ids, strings.TrimPrefix(pager.Current().ID, "models/"))
		}
		err = pager.Err()
	}
	if err != nil {
		return nil, providerFailure(ctx, settings.Provider, settings.Model, settings.APIKey, err)
	}
	sort.Strings(ids)
	return ids, nil
}
