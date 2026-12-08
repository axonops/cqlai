package ai

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/openai/openai-go"
)

func TestProviderMessage(t *testing.T) {
	long := strings.Repeat("x", maxMessage+10)
	for _, tc := range []struct {
		name, body, want string
	}{
		{"OpenAI", `{"error":{"message":"Incorrect API key provided","type":"invalid_request_error"}}`, "Incorrect API key provided"},
		{"Gemini, an array", `[{"error":{"code":400,"message":"API key not valid.","status":"INVALID_ARGUMENT"}}]`, "API key not valid."},
		{"Anthropic", `{"type":"error","error":{"type":"not_found_error","message":"model: claude-x"}}`, "model: claude-x"},
		{"Ollama", `{"error":"model \"llama9\" not found, try pulling it first"}`, `model "llama9" not found, try pulling it first`},
		{"a bare message", `{"message":"Forbidden"}`, "Forbidden"},
		{"not JSON", "<html>Bad Gateway</html>", "<html>Bad Gateway</html>"},
		{"JSON with no reason in it", `{"status":"bad"}`, `{"status":"bad"}`},
		{"empty", "  ", ""},
		{"too long", long, long[:maxMessage] + "..."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := providerMessage([]byte(tc.body)); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFailureOf(t *testing.T) {
	const model = "gemini-3.8-flash"
	for _, tc := range []struct {
		name    string
		status  int
		message string
		want    Failure
	}{
		{"401", 401, "Unauthorized", FailureAuth},
		{"403", 403, "Forbidden", FailureAuth},
		{"Gemini's bad key", 400, "API key not valid. Please pass a valid API key.", FailureAuth},
		{"Gemini's missing key", 400, "Please pass a valid API key", FailureAuth},
		{"404", 404, "models/x is not found", FailureModel},
		{"400 saying the model is not found", 400, "model " + model + " not found", FailureModel},
		{"400 naming the model for something else", 400, "model " + model + " does not support temperature", FailureOther},
		{"429", 429, "Resource exhausted", FailureRateLimited},
		{"a 400 mentioning a model in passing", 400, "missing thought_signature may lead to degraded model performance", FailureOther},
		{"Gemini busy", 503, "This model is currently experiencing high demand.", FailureOther},
		{"a 500", 500, "internal error", FailureOther},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := failureOf(tc.status, tc.message, model); got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestProviderFailureLeavesOtherErrorsAlone(t *testing.T) {
	ctx := context.Background()
	if err := providerFailure(ctx, "openai", "m", "k", nil); err != nil {
		t.Errorf("nil became %v", err)
	}
	other := errors.New("no response")
	if err := providerFailure(ctx, "openai", "m", "k", other); err != other {
		t.Errorf("an error that is not the provider's became %v", err)
	}

	// Once the caller's context is done, the error is about that, whatever
	// it looks like.
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	refused := &url.Error{Op: "Post", URL: "http://x", Err: context.Canceled}
	if err := providerFailure(cancelled, "openai", "m", "k", refused); err != refused {
		t.Errorf("cancellation became %v", err)
	}
}

// http.Client's own Timeout matches context.DeadlineExceeded, but it is the
// provider not answering, not the caller giving up.
func TestAClientTimeoutIsUnreachable(t *testing.T) {
	timeout := &url.Error{Op: "Post", URL: "http://x", Err: fmt.Errorf("Client.Timeout exceeded: %w", context.DeadlineExceeded)}
	var failure *ProviderError
	if err := providerFailure(context.Background(), "ollama", "m", "", timeout); !errors.As(err, &failure) || failure.Failure != FailureUnreachable {
		t.Errorf("got %v, want an unreachable provider", err)
	}
}

func TestRedact(t *testing.T) {
	const key = "sk-abcdefgh123"
	if got := redact("key "+key+" is not valid", key); strings.Contains(got, key) {
		t.Errorf("the key is in %q", got)
	}
	// Local providers take placeholder keys, which must not be cut out of
	// words.
	for _, short := range []string{"", "k", "ollama"} {
		if got := redact("API key not valid", short); got != "API key not valid" {
			t.Errorf("with key %q, got %q", short, got)
		}
	}
}

func TestAnErrorBodyIsReadOnlyInPart(t *testing.T) {
	res := &http.Response{Body: io.NopCloser(strings.NewReader(strings.Repeat("x", maxBody*2)))}
	if got := len(responseBody(res)); got != maxBody {
		t.Errorf("read %d bytes, want %d", got, maxBody)
	}
}

func TestRetryableReadsTheStatusNotTheText(t *testing.T) {
	// The URL in the text names a port that reads as 502.
	at := func(err error) error { return fmt.Errorf("POST http://127.0.0.1:50299/v1/chat/completions: %w", err) }
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"an OpenAI 400", at(&openai.Error{StatusCode: http.StatusBadRequest}), false},
		{"an Anthropic 401", at(&anthropic.Error{StatusCode: http.StatusUnauthorized}), false},
		{"an OpenAI 429", at(&openai.Error{StatusCode: http.StatusTooManyRequests}), true},
		{"an Anthropic 503", at(&anthropic.Error{StatusCode: http.StatusServiceUnavailable}), true},
		{"not from a provider", errors.New("HTTP 500 rate_limit"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := retryable(tc.err); got != tc.want {
				t.Errorf("retryable(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestARefusalIsAskedOnce(t *testing.T) {
	calls := 0
	_, err := retryWithBackoffOpenAI(context.Background(), 3, func(context.Context) (any, error) {
		calls++
		return nil, fmt.Errorf("POST http://127.0.0.1:42900/v1/chat/completions: %w", &openai.Error{StatusCode: http.StatusBadRequest})
	})
	if err == nil || calls != 1 {
		t.Fatalf("got %d calls and %v, want 1 call and the refusal", calls, err)
	}
}
