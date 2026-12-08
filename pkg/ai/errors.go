package ai

import (
	"errors"
	"fmt"

	internalai "github.com/axonops/cqlai/internal/ai"
)

// The kinds of provider failure a caller can act on. Check for them with
// errors.Is on an error from Ask, Reply, Check or ListModels.
var (
	// ErrAuth is a key the provider refused.
	ErrAuth = errors.New("the provider refused the API key")

	// ErrModelNotFound is a model the provider does not serve.
	ErrModelNotFound = errors.New("the provider does not serve the model")

	// ErrRateLimited is a request refused for coming too soon after others.
	ErrRateLimited = errors.New("the provider is limiting requests")

	// ErrUnreachable is a provider that did not answer at all: the address is
	// wrong, the network or a proxy is in the way, or TLS failed.
	ErrUnreachable = errors.New("the provider could not be reached")
)

// ProviderError is a request the provider refused, or never answered.
//
// Status is the HTTP status, or 0 when nothing answered. Message is the
// provider's own reason, with the API key taken out if it was quoted.
type ProviderError struct {
	Provider string
	Status   int
	Message  string

	kind error // one of the Err sentinels, or nil
}

func (e *ProviderError) Error() string {
	if e.Status == 0 {
		return fmt.Sprintf("ai: %s could not be reached: %s", e.Provider, e.Message)
	}
	return fmt.Sprintf("ai: %s returned %d: %s", e.Provider, e.Status, e.Message)
}

// Is reports whether the failure is of the kind target names.
func (e *ProviderError) Is(target error) bool {
	return e.kind != nil && target == e.kind
}

// publicError turns an error from the internal package into what pkg/ai
// returns: a *ProviderError for a provider's failure, the error itself for
// cancellation, and the error marked as this package's otherwise.
func publicError(err error) error {
	if err == nil {
		return nil
	}
	var failure *internalai.ProviderError
	if !errors.As(err, &failure) {
		return fmt.Errorf("ai: %w", err)
	}
	return &ProviderError{
		Provider: failure.Provider,
		Status:   failure.Status,
		Message:  failure.Message,
		// Not the SDK's error, which keeps the request, key and all.
		kind: kindOf(failure.Failure),
	}
}

func kindOf(f internalai.Failure) error {
	switch f {
	case internalai.FailureAuth:
		return ErrAuth
	case internalai.FailureModel:
		return ErrModelNotFound
	case internalai.FailureRateLimited:
		return ErrRateLimited
	case internalai.FailureUnreachable:
		return ErrUnreachable
	}
	return nil
}
