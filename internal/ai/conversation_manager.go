package ai

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	anthropicoption "github.com/anthropics/anthropic-sdk-go/option"
	"github.com/axonops/cqlai/internal/logger"
	"github.com/axonops/cqlai/internal/policy"
	"github.com/openai/openai-go"
	openaioption "github.com/openai/openai-go/option"
)

const (
	openAiBaseURL     = "https://api.openai.com/v1"
	openRouterBaseURL = "https://openrouter.ai/api/v1"

	// ollamaBaseURL is Ollama's OpenAI-compatible endpoint, not its own API
	// at /api. It is the one cqlai has always pointed at.
	ollamaBaseURL = "http://localhost:11434/v1"

	// geminiBaseURL is Gemini's OpenAI-compatible endpoint, which answers
	// chat completions with tool calls the same way the others do.
	geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta/openai"

	maxConversations   = 100            // Maximum number of conversations to keep
	conversationMaxAge = 24 * time.Hour // Maximum age before cleanup
)

// ConversationManager manages ongoing AI conversations
type ConversationManager struct {
	mu            sync.RWMutex
	conversations map[string]*AIConversation
}

var conversationManager = NewConversationManager()

// NewConversationManager is a manager of its own, for a caller that keeps its
// conversations apart from the CHAT view's.
func NewConversationManager() *ConversationManager {
	return &ConversationManager{conversations: make(map[string]*AIConversation)}
}

// GetConversationManager returns the singleton conversation manager
func GetConversationManager() *ConversationManager {
	return conversationManager
}

// StartConversation starts a new AI conversation whose tool calls answer from
// the CHAT view's schema cache under the shell's policy.
func (cm *ConversationManager) StartConversation(provider, model, apiKey, baseURL, request, schemaContext string) (*AIConversation, error) {
	return cm.start(nil, nil, provider, model, apiKey, baseURL, request, schemaContext)
}

// StartConversationFor starts a conversation whose tool calls answer from
// schema under p, so that it never sees another session's schema.
func (cm *ConversationManager) StartConversationFor(schema *AI, p policy.Policy, provider, model, apiKey, baseURL, request, schemaContext string) (*AIConversation, error) {
	if schema == nil {
		return nil, fmt.Errorf("a conversation needs a schema to answer from")
	}
	return cm.start(schema, &p, provider, model, apiKey, baseURL, request, schemaContext)
}

func (cm *ConversationManager) start(schema *AI, pol *policy.Policy, provider, model, apiKey, baseURL, request, schemaContext string) (*AIConversation, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Cleanup old conversations if we have too many
	if len(cm.conversations) >= maxConversations {
		cm.cleanupLocked()
	}

	conv := &AIConversation{
		ID:              fmt.Sprintf("conv-%d", time.Now().UnixNano()),
		Provider:        provider,
		Model:           model,
		APIKey:          apiKey,
		BaseURL:         baseURL,
		OriginalRequest: request,
		SchemaContext:   schemaContext,
		CreatedAt:       time.Now(),
		LastActivity:    time.Now(),
		Messages:        []ConversationMessage{},
		CurrentRound:    0,
		MaxRounds:       10,
		schema:          schema,
		policy:          pol,
	}

	// Build the client for whichever API this provider speaks. Which one,
	// and where it lives, come from the provider table.
	p, known := providerNamed(Provider(provider))
	if !known || p.speaks == noAPI {
		return nil, fmt.Errorf(ErrInvalidProvider, provider)
	}

	url := baseURL
	if url == "" {
		url = p.url
	}
	conv.BaseURL = url

	switch p.speaks {
	case anthropicAPI:
		client := anthropic.NewClient(anthropicoption.WithAPIKey(apiKey))
		conv.anthropicClient = &client
	case openAIAPI:
		client := openai.NewClient(
			openaioption.WithAPIKey(apiKey),
			openaioption.WithBaseURL(url),
		)
		conv.openaiClient = &client
	case noAPI:
		return nil, fmt.Errorf(ErrInvalidProvider, provider)
	}

	// Store the conversation
	cm.conversations[conv.ID] = conv

	logger.DebugfToFile("ConversationManager", "Started new conversation %s with provider %s", conv.ID, provider)

	return conv, nil
}

// GetConversation retrieves an existing conversation
func (cm *ConversationManager) GetConversation(id string) (*AIConversation, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	conv, exists := cm.conversations[id]
	if !exists {
		return nil, fmt.Errorf("conversation %s not found", id)
	}

	return conv, nil
}

// GetConversationMessages returns the messages from a conversation
func (cm *ConversationManager) GetConversationMessages(conversationID string) []ConversationMessage {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if conv, exists := cm.conversations[conversationID]; exists {
		// Return a copy to avoid external modifications
		messages := make([]ConversationMessage, len(conv.Messages))
		copy(messages, conv.Messages)
		return messages
	}
	return nil
}

// CleanupOldConversations removes conversations older than the specified duration
func (cm *ConversationManager) CleanupOldConversations(maxAge time.Duration) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cutoff := time.Now().Add(-maxAge)
	for id, conv := range cm.conversations {
		if conv.lastActivity().Before(cutoff) {
			delete(cm.conversations, id)
			logger.DebugfToFile("ConversationManager", "Cleaned up old conversation %s", id)
		}
	}
}

// cleanupLocked removes old conversations (must be called with lock held)
func (cm *ConversationManager) cleanupLocked() {
	cutoff := time.Now().Add(-conversationMaxAge)
	cleaned := 0

	// First pass: remove conversations older than maxAge
	for id, conv := range cm.conversations {
		if conv.lastActivity().Before(cutoff) {
			delete(cm.conversations, id)
			cleaned++
			logger.DebugfToFile("ConversationManager", "Cleaned up old conversation %s", id)
		}
	}

	// Second pass: if still over limit, remove oldest conversations
	for len(cm.conversations) >= maxConversations {
		var oldestID string
		var oldestTime time.Time
		first := true

		for id, conv := range cm.conversations {
			if last := conv.lastActivity(); first || last.Before(oldestTime) {
				oldestID = id
				oldestTime = last
				first = false
			}
		}

		if oldestID != "" {
			delete(cm.conversations, oldestID)
			cleaned++
			logger.DebugfToFile("ConversationManager", "Evicted oldest conversation %s to stay under limit", oldestID)
		} else {
			break
		}
	}

	if cleaned > 0 {
		logger.DebugfToFile("ConversationManager", "Cleanup complete: removed %d conversations, %d remaining", cleaned, len(cm.conversations))
	}
}

func (conv *AIConversation) touch() {
	conv.activityMu.Lock()
	conv.LastActivity = time.Now()
	conv.activityMu.Unlock()
}

func (conv *AIConversation) lastActivity() time.Time {
	conv.activityMu.Lock()
	defer conv.activityMu.Unlock()
	return conv.LastActivity
}

// Turn is Continue for a conversation more than one caller can reach: a turn
// started while another is in progress waits for it, or for ctx.
func (conv *AIConversation) Turn(ctx context.Context, userInput string) (*AIResult, *InteractionRequest, error) {
	locked := make(chan struct{})
	go func() {
		conv.turnMu.Lock()
		close(locked)
	}()
	select {
	case <-locked:
	case <-ctx.Done():
		// The lock is still taken when the turn ahead finishes; give it back.
		go func() {
			<-locked
			conv.turnMu.Unlock()
		}()
		return nil, nil, ctx.Err()
	}
	defer conv.turnMu.Unlock()
	return conv.Continue(ctx, userInput)
}

// runCommand runs a tool against the conversation's own schema and policy, or
// the CHAT view's when it has none.
func (conv *AIConversation) runCommand(toolName ToolName, arg string) *CommandResult {
	if conv.schema == nil || conv.policy == nil {
		return ExecuteCommand(toolName, arg)
	}
	return executeCommandFor(*conv.policy, conv.schema, toolName, arg)
}

// executeToolCall is ExecuteToolCall for this conversation.
func (conv *AIConversation) executeToolCall(toolName string, args map[string]any) *CommandResult {
	return executeToolCallWith(conv.runCommand, toolName, args)
}

// Continue continues the conversation with user input (or empty string for continuation)
func (conv *AIConversation) Continue(ctx context.Context, userInput string) (*AIResult, *InteractionRequest, error) {
	conv.touch()
	conv.CurrentRound++

	if conv.CurrentRound > conv.MaxRounds {
		return nil, nil, fmt.Errorf("conversation exceeded maximum rounds (%d)", conv.MaxRounds)
	}

	logger.DebugfToFile("AIConversation", "[%s] Round %d: Continuing with input: %s", conv.ID, conv.CurrentRound, userInput)

	p, known := providerNamed(Provider(conv.Provider))
	if !known || p.continues == nil {
		return nil, nil, fmt.Errorf(ErrInvalidProvider, conv.Provider)
	}
	return p.continues(conv, ctx, userInput)
}
