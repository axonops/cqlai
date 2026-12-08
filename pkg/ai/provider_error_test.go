package ai

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/axonops/cqlai/pkg/config"
)

// geminiError is an error body in the shape Gemini's OpenAI-compatible
// endpoint sends: an array, which the OpenAI SDK cannot read.
func geminiError(code int, status, message string) string {
	return fmt.Sprintf(`[{"error":{"code":%d,"message":%q,"status":%q}}]`, code, message, status)
}

func providerErrorOf(t *testing.T, err error) *ProviderError {
	t.Helper()
	var failure *ProviderError
	if !errors.As(err, &failure) {
		t.Fatalf("error %v (%T) is not a *ProviderError", err, err)
	}
	return failure
}

func TestARefusedKeyIsReportedWithTheProvidersReason(t *testing.T) {
	const key = "secret-key-123"
	model := newFakeModel(t).fails(http.StatusBadRequest,
		geminiError(400, "INVALID_ARGUMENT", "API key not valid: "+key+". Please pass a valid API key."))
	cfg := model.config()
	cfg.APIKey = key
	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), cfg)
	if err != nil {
		t.Fatal(err)
	}

	_, err = a.Ask(context.Background(), "the order with id 42")
	failure := providerErrorOf(t, err)
	if failure.Status != http.StatusBadRequest || !strings.Contains(failure.Message, "API key not valid") {
		t.Errorf("got status %d, message %q", failure.Status, failure.Message)
	}
	if !errors.Is(err, ErrAuth) {
		t.Errorf("errors.Is(err, ErrAuth) is false for %v", err)
	}
	if errors.Is(err, ErrModelNotFound) || errors.Is(err, ErrRateLimited) || errors.Is(err, ErrUnreachable) {
		t.Errorf("%v matches more than one kind", err)
	}
	if strings.Contains(err.Error(), key) || strings.Contains(failure.Message, key) {
		t.Errorf("the key is in the error: %v", err)
	}
	// Nothing below the public error, where the SDK keeps the request and
	// its Authorization header, can be reached from it.
	if inner := errors.Unwrap(err); inner != nil {
		t.Errorf("the error unwraps to %T", inner)
	}
}

func TestAnUnknownModelIsReported(t *testing.T) {
	model := newFakeModel(t).fails(http.StatusNotFound,
		geminiError(404, "NOT_FOUND", "models/test-model is not found for API version v1main"))
	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.Ask(context.Background(), "the order with id 42")
	if failure := providerErrorOf(t, err); failure.Status != http.StatusNotFound || !strings.Contains(failure.Message, "is not found") {
		t.Errorf("got status %d, message %q", failure.Status, failure.Message)
	}
	if !errors.Is(err, ErrModelNotFound) {
		t.Errorf("errors.Is(err, ErrModelNotFound) is false for %v", err)
	}
}

func TestAProviderThatIsNotThereIsUnreachable(t *testing.T) {
	model := newFakeModel(t)
	cfg := model.config()
	model.server.Close()

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), cfg)
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.Ask(context.Background(), "the order with id 42")
	if failure := providerErrorOf(t, err); failure.Status != 0 {
		t.Errorf("status %d for a provider that never answered", failure.Status)
	}
	if !errors.Is(err, ErrUnreachable) {
		t.Errorf("errors.Is(err, ErrUnreachable) is false for %v", err)
	}
}

func TestACancelledQuestionIsNotAProviderFailure(t *testing.T) {
	model, release := newHeldFakeModel(t)
	defer release()
	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { <-model.arrived; cancel() }()

	_, err = a.Ask(ctx, "the order with id 42")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
	var failure *ProviderError
	if errors.As(err, &failure) {
		t.Errorf("cancellation was reported as a provider failure: %v", err)
	}
}

// Gemini refuses a request that ends on the model's turn, which is where a
// tool's result used to be put.
func TestAToolResultIsSentAsTheUsers(t *testing.T) {
	model := newFakeModel(t).
		callsTool("list_keyspaces", map[string]any{}).
		callsTool("submit_query_plan", plan(map[string]any{"operation": "SELECT", "keyspace": "shop", "table": "orders"}))
	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Ask(context.Background(), "everything in orders"); err != nil {
		t.Fatal(err)
	}
	if got := model.lastRole(1); got != "user" {
		t.Errorf("the request after a tool call ends on a %q message, want user", got)
	}
}

// countingTransport counts the requests that go through it.
type countingTransport struct{ n atomic.Int32 }

func (c *countingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.n.Add(1)
	return http.DefaultTransport.RoundTrip(r)
}

func TestTheCallersHTTPClientCarriesEveryRequest(t *testing.T) {
	model := newFakeModel(t).
		callsTool("list_keyspaces", map[string]any{}).
		callsTool("submit_query_plan", plan(map[string]any{"operation": "SELECT", "keyspace": "shop", "table": "orders"}))
	model.models = []string{"test-model"}
	transport := &countingTransport{}
	cfg := model.config()
	cfg.HTTPClient = &http.Client{Transport: transport}

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Ask(context.Background(), "everything in orders"); err != nil {
		t.Fatal(err)
	}
	if err := Check(context.Background(), cfg); err == nil {
		t.Fatal("Check succeeded with nothing queued for it")
	}
	if _, err := ListModels(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	if got, want := int(transport.n.Load()), model.requestCount()+1; got != want {
		t.Errorf("%d requests went through the caller's client, want %d", got, want)
	}
}

// anthropicStub answers every request to Anthropic with one response.
type anthropicStub struct {
	status int
	body   string
	paths  []string
}

func (s *anthropicStub) RoundTrip(r *http.Request) (*http.Response, error) {
	s.paths = append(s.paths, r.URL.Path)
	return &http.Response{
		StatusCode: s.status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(s.body)),
		Request:    r,
	}, nil
}

func anthropicConfig(stub *anthropicStub) *config.AIConfig {
	return &config.AIConfig{Provider: "anthropic", APIKey: "anthropic-key", HTTPClient: &http.Client{Transport: stub}}
}

func TestAnthropicRefusalsAreReportedToo(t *testing.T) {
	stub := &anthropicStub{status: http.StatusUnauthorized,
		body: `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`}
	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), anthropicConfig(stub))
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.Ask(context.Background(), "the order with id 42")
	if failure := providerErrorOf(t, err); failure.Status != http.StatusUnauthorized || failure.Message != "invalid x-api-key" {
		t.Errorf("got status %d, message %q", failure.Status, failure.Message)
	}
	if !errors.Is(err, ErrAuth) {
		t.Errorf("errors.Is(err, ErrAuth) is false for %v", err)
	}
	if len(stub.paths) == 0 {
		t.Error("the request did not go through the caller's client")
	}
}

func TestCheck(t *testing.T) {
	t.Run("a provider that answers", func(t *testing.T) {
		model := newFakeModel(t).says("OK")
		if err := Check(context.Background(), model.config()); err != nil {
			t.Fatal(err)
		}
		if got := model.request(0); strings.Contains(got, "submit_query_plan") {
			t.Errorf("Check sent cqlai's prompt or tools: %s", got)
		}
	})
	t.Run("a refused key", func(t *testing.T) {
		model := newFakeModel(t).fails(http.StatusBadRequest, geminiError(400, "INVALID_ARGUMENT", "Please pass a valid API key"))
		if err := Check(context.Background(), model.config()); !errors.Is(err, ErrAuth) {
			t.Fatalf("got %v, want ErrAuth", err)
		}
	})
	t.Run("an unknown model", func(t *testing.T) {
		model := newFakeModel(t).fails(http.StatusNotFound, `{"error":"model \"test-model\" not found, try pulling it first"}`)
		err := Check(context.Background(), model.config())
		if !errors.Is(err, ErrModelNotFound) || !strings.Contains(err.Error(), "try pulling it first") {
			t.Fatalf("got %v, want ErrModelNotFound with Ollama's reason", err)
		}
	})
	t.Run("nothing configured", func(t *testing.T) {
		if err := Check(context.Background(), &config.AIConfig{Provider: "openai"}); !errors.Is(err, ErrNotConfigured) {
			t.Fatalf("got %v, want ErrNotConfigured", err)
		}
	})
}

func TestListModels(t *testing.T) {
	t.Run("an OpenAI-compatible provider, Gemini's prefix taken off", func(t *testing.T) {
		model := newFakeModel(t)
		model.models = []string{"models/gemini-3.8-flash", "llama3"}
		cfg := model.config()
		cfg.Model = ""
		got, err := ListModels(context.Background(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"gemini-3.8-flash", "llama3"}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("Anthropic", func(t *testing.T) {
		stub := &anthropicStub{status: http.StatusOK, body: `{"data":[` +
			`{"id":"claude-b","type":"model","display_name":"B","created_at":"2026-01-01T00:00:00Z"},` +
			`{"id":"claude-a","type":"model","display_name":"A","created_at":"2026-01-01T00:00:00Z"}],` +
			`"has_more":false,"first_id":"claude-b","last_id":"claude-a"}`}
		got, err := ListModels(context.Background(), anthropicConfig(stub))
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"claude-a", "claude-b"}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
		if len(stub.paths) != 1 || stub.paths[0] != "/v1/models" {
			t.Errorf("asked %v, want /v1/models", stub.paths)
		}
	})
	t.Run("a refused key", func(t *testing.T) {
		stub := &anthropicStub{status: http.StatusForbidden, body: `{"type":"error","error":{"type":"permission_error","message":"no access"}}`}
		if _, err := ListModels(context.Background(), anthropicConfig(stub)); !errors.Is(err, ErrAuth) {
			t.Fatalf("got %v, want ErrAuth", err)
		}
	})
}
