package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/openai/openai-go"
)

// Failure is what kind of thing went wrong when a provider was asked.
type Failure int

const (
	FailureOther       Failure = iota
	FailureAuth                // the key was refused
	FailureModel               // the model is not served
	FailureRateLimited         // too many requests
	FailureUnreachable         // nothing answered
)

// ProviderError is a request a provider refused or never answered. Message is
// the provider's own reason, with the API key taken out of it.
type ProviderError struct {
	Provider string
	Status   int // the HTTP status; 0 when nothing answered
	Message  string
	Failure  Failure
	Err      error
}

func (e *ProviderError) Error() string {
	if e.Status == 0 {
		return fmt.Sprintf("%s could not be reached: %s", e.Provider, e.Message)
	}
	return fmt.Sprintf("%s returned %d: %s", e.Provider, e.Status, e.Message)
}

func (e *ProviderError) Unwrap() error { return e.Err }

// maxMessage is how much of a body that is not a recognised error is kept,
// and maxBody how much of an error body is read at all.
const (
	maxMessage = 500
	maxBody    = 64 << 10
)

// minRedacted is the shortest key taken out of messages. Local providers take
// any key, and one such as "x" would be cut out of every word holding it.
const minRedacted = 8

// retryable reports whether a provider refused with a status worth asking
// again for: too many requests, or a server or gateway failure. It reads the
// status the SDK parsed, not the error's text, which holds the URL and with it
// a port that may happen to read as one of those statuses.
func retryable(err error) bool {
	var status int
	var openaiErr *openai.Error
	var anthropicErr *anthropic.Error
	switch {
	case errors.As(err, &openaiErr):
		status = openaiErr.StatusCode
	case errors.As(err, &anthropicErr):
		status = anthropicErr.StatusCode
	default:
		return false
	}
	switch status {
	case http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

// providerFailure turns an error from a provider's SDK into a ProviderError,
// keeping the reason the provider gave. An error once ctx is done, and errors
// that did not come from a provider, are returned as they are. ctx is the
// caller's: a timeout of the HTTP client's own is a provider not answering.
func providerFailure(ctx context.Context, provider, model, apiKey string, err error) error {
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return err
	}

	var status int
	var res *http.Response
	var openaiErr *openai.Error
	var anthropicErr *anthropic.Error
	switch {
	case errors.As(err, &openaiErr):
		status, res = openaiErr.StatusCode, openaiErr.Response
	case errors.As(err, &anthropicErr):
		status, res = anthropicErr.StatusCode, anthropicErr.Response
	default:
		var urlErr *url.Error
		var netErr net.Error
		if errors.As(err, &urlErr) || errors.As(err, &netErr) {
			reason := err
			if urlErr != nil {
				reason = urlErr.Err
			}
			return &ProviderError{
				Provider: provider,
				Message:  redact(reason.Error(), apiKey),
				Failure:  FailureUnreachable,
				Err:      err,
			}
		}
		return err
	}

	message := providerMessage(responseBody(res))
	if message == "" {
		message = http.StatusText(status)
	}
	message = redact(message, apiKey)
	return &ProviderError{
		Provider: provider,
		Status:   status,
		Message:  message,
		Failure:  failureOf(status, message, model),
		Err:      err,
	}
}

// responseBody reads an error response's body, which the SDKs leave readable,
// and leaves it readable again.
func responseBody(res *http.Response) []byte {
	if res == nil || res.Body == nil {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(res.Body, maxBody))
	res.Body = io.NopCloser(bytes.NewReader(body))
	return body
}

// providerMessage is the reason in an error body. Providers put it in
// {"error":{"message":...}} (OpenAI, Anthropic), the same inside an array
// (Gemini), {"error":"..."} (Ollama) or {"message":...}. A body in none of
// these shapes is kept as it is, shortened.
func providerMessage(body []byte) string {
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return ""
	}

	type envelope struct {
		Error   json.RawMessage `json:"error"`
		Message string          `json:"message"`
	}
	var one envelope
	var many []envelope
	found := false
	if json.Unmarshal(body, &many) == nil && len(many) > 0 {
		one, found = many[0], true
	} else if json.Unmarshal(body, &one) == nil {
		found = true
	}
	if found {
		var nested struct {
			Message string `json:"message"`
		}
		var plain string
		switch {
		case json.Unmarshal(one.Error, &nested) == nil && nested.Message != "":
			return nested.Message
		case json.Unmarshal(one.Error, &plain) == nil && plain != "":
			return plain
		case one.Message != "":
			return one.Message
		}
	}

	text := string(body)
	if len(text) > maxMessage {
		text = text[:maxMessage] + "..."
	}
	return text
}

// failureOf sorts a refusal. Gemini answers a bad key with 400 rather than
// 401, so a 400 that speaks of the API key is taken as one. A 400 is about
// the model only when it names it and says it is missing: others mention the
// model in passing ("This model is currently experiencing high demand", "model
// x does not support temperature"). Anything else, 5xx included, is
// FailureOther.
func failureOf(status int, message, model string) Failure {
	lower := strings.ToLower(message)
	missing := strings.Contains(lower, "not found") || strings.Contains(lower, "does not exist") ||
		strings.Contains(lower, "invalid model") || strings.Contains(lower, "unknown model")
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return FailureAuth
	case status == http.StatusBadRequest && strings.Contains(lower, "api key"):
		return FailureAuth
	case status == http.StatusNotFound:
		return FailureModel
	case status == http.StatusBadRequest && model != "" && strings.Contains(message, model) && missing:
		return FailureModel
	case status == http.StatusTooManyRequests:
		return FailureRateLimited
	}
	return FailureOther
}

// redact takes the key out of text a provider sent back, in case it quotes it.
// A key shorter than minRedacted is a placeholder and is left alone.
func redact(text, apiKey string) string {
	if len(apiKey) < minRedacted {
		return text
	}
	return strings.ReplaceAll(text, apiKey, "[redacted]")
}
