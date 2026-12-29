package ai

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/packages/param"
	"github.com/openai/openai-go/responses"
)

// takesResponses reports whether baseURL is OpenAI itself, whose current
// models call tools only through the Responses API.
//
// It is the address that decides and not the provider: "openai" with a url of
// its own is how cqlai is pointed at any service that speaks chat completions,
// and most of those have no /responses.
func takesResponses(baseURL string) bool {
	u, err := url.Parse(baseURL)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	// OpenAI's regional addresses are of the form eu.api.openai.com.
	return host == "api.openai.com" || strings.HasSuffix(host, ".api.openai.com")
}

// newResponse asks the Responses API for one reply. A model that failed is
// reported in a 200, and is an error here.
//
// The request names no temperature, reasoning effort or token limit: which of
// them a model takes differs from model to model, and a limit counts the
// reasoning as well, so a small one is spent before the answer is begun.
func newResponse(ctx context.Context, client *openai.Client, model string, input []ConversationMessage, tools []responses.ToolUnionParam) (*responses.Response, error) {
	items := make(responses.ResponseInputParam, 0, len(input))
	for _, msg := range input {
		items = append(items, responses.ResponseInputItemParamOfMessage(msg.Content, responses.EasyInputMessageRole(msg.Role)))
	}
	response, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Model: model,
		Input: responses.ResponseNewParamsInputUnion{OfInputItemList: items},
		Tools: tools,
		// The conversation is sent whole each time, so OpenAI has no need to
		// keep a copy of the schema and the questions.
		Store: param.NewOpt(false),
	})
	if err != nil {
		return nil, err
	}
	if response.Status == responses.ResponseStatusFailed {
		return nil, fmt.Errorf("the model failed to answer: %s", response.Error.Message)
	}
	return response, nil
}

// getResponsesTools is getOpenAITools in the shape the Responses API takes.
func getResponsesTools() []responses.ToolUnionParam {
	commonTools := GetCommonToolDefinitions()
	tools := make([]responses.ToolUnionParam, len(commonTools))
	for i, tool := range commonTools {
		tools[i] = responses.ToolUnionParam{OfFunction: &responses.FunctionToolParam{
			Name:        tool.Name,
			Description: param.NewOpt(tool.Description),
			Parameters:  toolSchema(tool),
			// Left out, it means strict, which makes every argument required.
			Strict: param.NewOpt(false),
		}}
	}
	return tools
}

// askResponses sends the conversation to OpenAI's Responses API.
//
// Tool results go as text, as they do to chat completions, and not as
// function_call_output items: those have to be sent back with the call and the
// reasoning they answer, which the history does not keep.
func (conv *AIConversation) askResponses(ctx context.Context, history []ConversationMessage) (*openAIReply, error) {
	response, err := retryWithBackoffOpenAI(ctx, 3, func(ctx context.Context) (*responses.Response, error) {
		return newResponse(ctx, conv.openaiClient, conv.Model, history, getResponsesTools())
	})
	if err != nil {
		return nil, err
	}
	return readResponse(response)
}

// readResponse is what the model said, or an error where it did not finish or
// said nothing. The API answers 200 to those, and passing them on as a reply
// would only have the model asked again until the conversation ran out of
// rounds.
func readResponse(response *responses.Response) (*openAIReply, error) {
	if response.Status == responses.ResponseStatusIncomplete {
		return nil, fmt.Errorf("the answer was cut short: %s", response.IncompleteDetails.Reason)
	}

	reply := &openAIReply{text: response.OutputText()}
	var refusal string
	for _, item := range response.Output {
		if item.Type == "function_call" {
			reply.calls = append(reply.calls, openAIToolCall{name: item.Name, arguments: item.Arguments})
		}
		for _, content := range item.Content {
			if content.Type == "refusal" {
				refusal = content.Refusal
			}
		}
	}
	if len(reply.calls) == 0 && strings.TrimSpace(reply.text) == "" {
		if refusal != "" {
			return nil, fmt.Errorf("the model declined to answer: %s", refusal)
		}
		return nil, errors.New("the answer came back empty")
	}
	return reply, nil
}
