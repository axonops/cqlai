package ai

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/axonops/cqlai/internal/policy"
	"github.com/axonops/cqlai/pkg/db"
)

// What OpenAI itself is sent.
//
// Its current models call tools only through the Responses API and refuse
// max_tokens and a temperature, all of which every question used to carry.

// openAIStub answers each request with the next of its bodies, the last one
// again once they run out, and keeps what it was sent.
type openAIStub struct {
	status int // 200 when not set
	bodies []string
	paths  []string
	sent   []map[string]any
}

func (s *openAIStub) RoundTrip(r *http.Request) (*http.Response, error) {
	var sent map[string]any
	if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
		return nil, err
	}
	s.paths = append(s.paths, r.URL.Host+r.URL.Path)
	s.sent = append(s.sent, sent)
	body := s.bodies[min(len(s.sent), len(s.bodies))-1]
	return &http.Response{
		StatusCode: cmp.Or(s.status, http.StatusOK),
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    r,
	}, nil
}

// completed is a finished response holding the output items given.
func completed(items ...string) string {
	return fmt.Sprintf(`{"id":"r","object":"response","status":"completed","output":[%s]}`, strings.Join(items, ","))
}

func functionCall(name, arguments string) string {
	return fmt.Sprintf(`{"type":"function_call","id":"f","call_id":"c","name":%q,"arguments":%q}`, name, arguments)
}

const (
	reasoningItem = `{"type":"reasoning","id":"rs","summary":[],"encrypted_content":"x"}`
	plannedSelect = `{"operation":"SELECT","keyspace":"shop","table":"orders","read_only":true,"confidence":0.9}`
)

// askStub asks a question of a provider at url, "" being the provider's own.
func askStub(t *testing.T, stub *openAIStub, provider, url string) (*AIResult, error) {
	t.Helper()
	return askModel(t, stub, provider, "a-model", url)
}

func askModel(t *testing.T, stub *openAIStub, provider, model, url string) (*AIResult, error) {
	t.Helper()
	plan, _, err := startWith(t, stub, provider, model, url).Continue(context.Background(), "")
	return plan, err
}

func startWith(t *testing.T, stub *openAIStub, provider, model, url string) *AIConversation {
	t.Helper()
	schema, err := NewAIFromCache(nil, &db.SchemaCache{
		Keyspaces:   []string{"shop"},
		SearchIndex: &db.SearchIndex{TableTokens: map[string][]string{}},
	})
	require.NoError(t, err)
	conv, err := NewConversationManager().StartConversationFor(schema, policy.ReadOnly(),
		&http.Client{Transport: stub}, provider, model, "k", url, "show me the orders", "")
	require.NoError(t, err)
	return conv
}

func TestAQuestionToOpenAIUsesTheResponsesAPI(t *testing.T) {
	stub := &openAIStub{bodies: []string{
		completed(reasoningItem, functionCall("list_keyspaces", `{}`)),
		completed(reasoningItem, functionCall("submit_query_plan", plannedSelect)),
	}}

	plan, err := askStub(t, stub, "openai", "")
	require.NoError(t, err)
	require.NotNil(t, plan)
	assert.Equal(t, "orders", plan.Table)

	require.Len(t, stub.sent, 2, "a lookup, then the plan")
	for i, sent := range stub.sent {
		assert.Equal(t, "api.openai.com/v1/responses", stub.paths[i])
		for _, refused := range []string{"temperature", "top_p", "max_tokens", "max_output_tokens", "reasoning", "messages"} {
			assert.NotContains(t, sent, refused)
		}
		assert.Equal(t, false, sent["store"], "OpenAI is not to keep the schema and the question")

		tools, _ := sent["tools"].([]any)
		require.Len(t, tools, len(GetCommonToolDefinitions()))
		for _, tool := range tools {
			fields := tool.(map[string]any)
			assert.Equal(t, "function", fields["type"])
			assert.NotEmpty(t, fields["name"], "the name is on the tool itself in this API")
			assert.Equal(t, false, fields["strict"], "%s has optional arguments", fields["name"])
		}
	}

	input := stub.sent[1]["input"].([]any)
	last := input[len(input)-1].(map[string]any)
	assert.Equal(t, "user", last["role"])
	assert.Contains(t, last["content"], "Tool list_keyspaces result:")
	assert.Contains(t, last["content"], "shop")
}

// TestAnythingButOpenAIIsStillAskedForChatCompletions, the "openai" provider
// with a url of its own included: that is how a compatible service is used.
func TestAnythingButOpenAIIsStillAskedForChatCompletions(t *testing.T) {
	for _, c := range []struct{ provider, url, path string }{
		{"openrouter", "", "openrouter.ai/api/v1/chat/completions"},
		{"gemini", "", "generativelanguage.googleapis.com/v1beta/openai/chat/completions"},
		{"ollama", "", "localhost:11434/v1/chat/completions"},
		{"openai", "https://api.synthetic.new/openai/v1", "api.synthetic.new/openai/v1/chat/completions"},
	} {
		t.Run(c.path, func(t *testing.T) {
			stub := &openAIStub{bodies: []string{fmt.Sprintf(
				`{"choices":[{"message":{"role":"assistant","tool_calls":[{"id":"1","type":"function","function":{"name":"submit_query_plan","arguments":%q}}]}}]}`,
				plannedSelect)}}

			plan, err := askStub(t, stub, c.provider, c.url)
			require.NoError(t, err)
			require.NotNil(t, plan)

			assert.Equal(t, []string{c.path}, stub.paths)
			assert.NotEmpty(t, stub.sent[0]["tools"])
			assert.EqualValues(t, 1024, stub.sent[0]["max_tokens"])
			assert.EqualValues(t, 0.2, stub.sent[0]["temperature"])
		})
	}
}

// TestAnOpenAIModelBehindOpenRouter is asked for chat completions, without what
// OpenAI's models refuse and with room for the reasoning.
func TestAnOpenAIModelBehindOpenRouter(t *testing.T) {
	stub := &openAIStub{bodies: []string{fmt.Sprintf(
		`{"choices":[{"message":{"role":"assistant","content":%q}}]}`, plannedSelect)}}

	_, err := askModel(t, stub, "openrouter", DefaultOpenRouterModel, "")
	require.NoError(t, err)

	assert.Equal(t, []string{"openrouter.ai/api/v1/chat/completions"}, stub.paths)
	assert.NotEmpty(t, stub.sent[0]["tools"])
	assert.NotContains(t, stub.sent[0], "temperature")
	assert.NotContains(t, stub.sent[0], "max_tokens")
	assert.EqualValues(t, openRouterOpenAIMaxTokens, stub.sent[0]["max_completion_tokens"])
}

func TestWhichAddressesAreOpenAI(t *testing.T) {
	for url, want := range map[string]bool{
		openAiBaseURL:                       true,
		"https://api.openai.com/v1/":        true,
		"https://eu.api.openai.com/v1":      true,
		"https://API.OpenAI.com/v1":         true,
		openRouterBaseURL:                   false,
		geminiBaseURL:                       false,
		ollamaBaseURL:                       false,
		"https://api.openai.com.example/v1": false,
		"https://notapi.openai.com.evil":    false,
		"https://proxy/api.openai.com/v1":   false,
		"":                                  false,
		"://":                               false,
	} {
		assert.Equal(t, want, takesResponses(url), "%q", url)
	}
}

// TestAResponseThatIsNotAnAnswerIsAnError, once, rather than asked for again
// until the rounds run out.
func TestAResponseThatIsNotAnAnswerIsAnError(t *testing.T) {
	for name, c := range map[string]struct{ body, says string }{
		"cut short": {`{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},"output":[` + reasoningItem + `]}`, "max_output_tokens"},
		"failed":    {`{"status":"failed","error":{"code":"server_error","message":"it broke"},"output":[]}`, "it broke"},
		"declined":  {completed(`{"type":"message","role":"assistant","content":[{"type":"refusal","refusal":"I will not"}]}`), "I will not"},
		"empty":     {completed(reasoningItem), "empty"},
	} {
		t.Run(name, func(t *testing.T) {
			stub := &openAIStub{bodies: []string{c.body}}
			_, err := askStub(t, stub, "openai", "")
			assert.ErrorContains(t, err, c.says)
			assert.Len(t, stub.sent, 1)
		})
	}
}

// TestAPlanWrittenAsText: a model may write the plan out instead of calling
// the tool with it.
func TestAPlanWrittenAsText(t *testing.T) {
	stub := &openAIStub{bodies: []string{completed(reasoningItem, fmt.Sprintf(
		`{"type":"message","role":"assistant","content":[{"type":"output_text","text":%q}]}`, plannedSelect))}}

	plan, err := askStub(t, stub, "openai", "")
	require.NoError(t, err)
	assert.Equal(t, "orders", plan.Table)
}

// TestTheCheckGoesWhereAQuestionWould.
func TestTheCheckGoesWhereAQuestionWould(t *testing.T) {
	for url, path := range map[string]string{
		openAiBaseURL:                         "api.openai.com/v1/responses",
		"https://api.synthetic.new/openai/v1": "api.synthetic.new/openai/v1/chat/completions",
	} {
		stub := &openAIStub{bodies: []string{`{}`}}
		require.NoError(t, CheckProvider(context.Background(), &AIConfig{
			Provider: "openai", Model: "a-model", APIKey: "k", URL: url, HTTPClient: &http.Client{Transport: stub},
		}))
		assert.Equal(t, []string{path}, stub.paths)
		assert.NotContains(t, stub.sent[0], "tools")
	}
}

func TestTheCheckFailsWhenTheModelDoes(t *testing.T) {
	stub := &openAIStub{bodies: []string{`{"status":"failed","error":{"code":"server_error","message":"it broke"},"output":[]}`}}
	assert.ErrorContains(t, CheckProvider(context.Background(), &AIConfig{
		Provider: "openai", Model: "a-model", APIKey: "k", URL: openAiBaseURL, HTTPClient: &http.Client{Transport: stub},
	}), "it broke")
}

func TestARefusalByTheResponsesAPIIsAProviderError(t *testing.T) {
	stub := &openAIStub{status: http.StatusUnauthorized, bodies: []string{`{"error":{"message":"Incorrect API key"}}`}}
	_, err := askStub(t, stub, "openai", "")

	var failure *ProviderError
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, FailureAuth, failure.Failure)
	assert.Equal(t, "Incorrect API key", failure.Message)
	assert.Len(t, stub.sent, 1)
}

// TestAFollowUpCarriesTheConversation, marked as one for the model and kept as
// it was typed in the history.
func TestAFollowUpCarriesTheConversation(t *testing.T) {
	said := completed(fmt.Sprintf(
		`{"type":"message","role":"assistant","content":[{"type":"output_text","text":%q}]}`, plannedSelect))
	stub := &openAIStub{bodies: []string{said}}
	conv := startWith(t, stub, "openai", "a-model", "")

	_, _, err := conv.Continue(context.Background(), "")
	require.NoError(t, err)
	_, _, err = conv.Continue(context.Background(), "only ten")
	require.NoError(t, err)

	var roles []any
	input := stub.sent[1]["input"].([]any)
	for _, item := range input {
		roles = append(roles, item.(map[string]any)["role"])
	}
	assert.Equal(t, []any{"system", "user", "assistant", "user"}, roles)
	assert.Contains(t, input[3].(map[string]any)["content"], "Follow-up question")
	assert.Equal(t, "only ten", conv.Messages[3].Content)
}
