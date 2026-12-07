package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"

	internalai "github.com/axonops/cqlai/internal/ai"
	"github.com/axonops/cqlai/internal/policy"
	"github.com/axonops/cqlai/internal/validation"
	"github.com/axonops/cqlai/pkg/config"
	"github.com/axonops/cqlai/pkg/db"
)

// ErrNotConfigured is returned by New when the configuration names no provider
// that can answer: none at all, one that is unknown, one missing the key or
// URL it needs, or mock, which answers nothing.
var ErrNotConfigured = errors.New("no AI provider is configured")

// schemaContextTables is how many tables are described to the model up front.
// It finds the rest through its tools.
const schemaContextTables = 20

// Assistant answers questions about one connection's data with CQL.
//
// Its methods are safe for concurrent use. Questions in different
// conversations run in parallel; turns of one conversation run one at a time.
type Assistant struct {
	schema   *internalai.AI
	policy   policy.Policy
	settings *internalai.AIConfig
	convs    *internalai.ConversationManager
}

// New builds an Assistant for a session. It answers from the session's own
// schema cache, so RefreshSchema refreshes that cache for the session too.
//
// It returns ErrNotConfigured when cfg cannot reach a provider, and an error
// when session is nil.
func New(session *db.Session, cfg *config.AIConfig) (*Assistant, error) {
	if session == nil {
		return nil, errors.New("ai: a session is required")
	}
	schema, err := internalai.NewSchemaTools(session)
	if err != nil {
		return nil, fmt.Errorf("ai: %w", err)
	}
	return newAssistant(schema, cfg)
}

func newAssistant(schema *internalai.AI, cfg *config.AIConfig) (*Assistant, error) {
	if !IsConfigured(cfg) {
		return nil, ErrNotConfigured
	}
	return &Assistant{
		schema:   schema,
		policy:   policy.ReadOnly(),
		settings: internalai.ConvertDBConfigToAIConfig(cfg),
		convs:    internalai.NewConversationManager(),
	}, nil
}

// IsConfigured reports whether cfg names a provider that can answer a
// question: one that is known, has the key or URL it needs, and is not mock.
func IsConfigured(cfg *config.AIConfig) bool {
	if !internalai.IsConfigured(cfg) {
		return false
	}
	for _, p := range internalai.ProviderDetails() {
		if p.Name == cfg.Provider {
			return p.Converses
		}
	}
	return false
}

// Check asks the provider cfg names for one short answer, without tools, to
// find out whether it accepts the key and the model before anything is asked
// of it. A refusal is a *ProviderError: see ErrAuth and ErrModelNotFound.
func Check(ctx context.Context, cfg *config.AIConfig) error {
	if !IsConfigured(cfg) {
		return ErrNotConfigured
	}
	return publicError(internalai.CheckProvider(ctx, internalai.ConvertDBConfigToAIConfig(cfg)))
}

// ListModels is every model the provider cfg names offers, by the ID to put
// in the configuration, sorted. The configuration needs no model for this.
func ListModels(ctx context.Context, cfg *config.AIConfig) ([]string, error) {
	if !IsConfigured(cfg) {
		return nil, ErrNotConfigured
	}
	models, err := internalai.ListProviderModels(ctx, internalai.ConvertDBConfigToAIConfig(cfg))
	return models, publicError(err)
}

// Ask starts a conversation with a question.
//
// The answer is CQL, an explanation, or a clarification the model needs
// before it can write either. Nothing is run.
func (a *Assistant) Ask(ctx context.Context, question string) (*Answer, error) {
	if strings.TrimSpace(question) == "" {
		return nil, errors.New("ai: the question is empty")
	}

	conv, err := a.convs.StartConversationFor(
		a.schema, a.policy, a.settings.HTTPClient,
		a.settings.Provider, a.settings.Model, a.settings.APIKey, a.settings.URL,
		question, a.schema.SchemaContextFor(a.policy, schemaContextTables),
	)
	if err != nil {
		return nil, fmt.Errorf("ai: %w", err)
	}
	return a.turn(ctx, conv, question)
}

// Reply answers a clarification, or asks a follow-up, in a conversation Ask
// started on this Assistant.
func (a *Assistant) Reply(ctx context.Context, conversationID, reply string) (*Answer, error) {
	if strings.TrimSpace(reply) == "" {
		return nil, errors.New("ai: the reply is empty")
	}

	conv, err := a.convs.GetConversation(conversationID)
	if err != nil {
		return nil, fmt.Errorf("ai: %w", err)
	}
	return a.turn(ctx, conv, reply)
}

// RefreshSchema fetches the schema again, after DDL for instance. Questions in
// progress carry on, and see the new schema from their next tool call.
func (a *Assistant) RefreshSchema() error {
	if err := a.schema.Reload(); err != nil {
		return fmt.Errorf("ai: %w", err)
	}
	return nil
}

// turn takes one turn of a conversation. A turn of the same conversation
// already in progress is waited for.
func (a *Assistant) turn(ctx context.Context, conv *internalai.AIConversation, input string) (*Answer, error) {
	plan, interaction, err := conv.Turn(ctx, input)
	if interaction != nil {
		return interactionAnswer(conv.ID, interaction), nil
	}
	if err != nil {
		return nil, publicError(err)
	}
	if plan == nil {
		return nil, errors.New("ai: the model returned nothing")
	}
	return planAnswer(conv.ID, plan)
}

// interactionAnswer is an answer that needs the user before it can go on.
func interactionAnswer(id string, req *internalai.InteractionRequest) *Answer {
	answer := &Answer{ConversationID: id}
	switch req.Type {
	case "selection":
		answer.Clarification = &Clarification{
			Question: fmt.Sprintf("Which %s?", req.SelectionType),
			Kind:     req.SelectionType,
			Options:  append([]string(nil), req.SelectionOptions...),
		}
	case "not_relevant":
		answer.NotRelevant = true
		answer.Explanation = req.InfoMessage
	default:
		answer.Clarification = &Clarification{Question: req.InfoMessage}
	}
	return answer
}

// planAnswer renders a plan and says what running it would do.
func planAnswer(id string, plan *internalai.AIResult) (*Answer, error) {
	answer := &Answer{ConversationID: id, Confidence: plan.Confidence}

	if strings.EqualFold(plan.Operation, "INFO") {
		answer.Explanation = plan.InfoContent
		if plan.InfoTitle != "" {
			answer.Explanation = plan.InfoTitle + "\n\n" + plan.InfoContent
		}
		return answer, nil
	}

	cql, err := internalai.RenderCQL(plan)
	if err != nil {
		return nil, fmt.Errorf("ai: the model's plan cannot be written as CQL: %w", err)
	}
	answer.CQL = cql
	if plan.Warning != "" {
		answer.Warnings = append(answer.Warnings, plan.Warning)
	}

	// What the statement does is read from the CQL, not taken from the model.
	statement, err := validation.Classify(cql)
	switch {
	case err != nil:
		answer.Mutating = true
		answer.Warnings = append(answer.Warnings, "the statement could not be classified, so it is treated as one that changes data: "+err.Error())
	case statement.Kind != validation.KindRead:
		answer.Mutating = true
	}
	return answer, nil
}
