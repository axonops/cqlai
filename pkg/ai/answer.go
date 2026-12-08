package ai

import internalai "github.com/axonops/cqlai/internal/ai"

// Answer is what the model made of a question.
//
// Exactly one of these holds: CQL is set; Clarification is set; or neither
// is, and Explanation is the whole answer, as it is for a question about the
// schema or one that has nothing to do with Cassandra.
type Answer struct {
	// ConversationID is what to pass to Reply to go on with this
	// conversation.
	ConversationID string

	// CQL is the statement the model wrote. It has not been run. Text that is
	// not a single statement (other than a BATCH) is reported as Mutating,
	// with a warning, because it cannot be read with certainty.
	CQL string

	// Explanation is the model's answer in words, when it gave one.
	Explanation string

	// Mutating says running CQL would write data or change the schema. It is
	// read from the statement itself, and a statement that cannot be read is
	// taken to mutate.
	Mutating bool

	// Warnings are things to show before running CQL.
	Warnings []string

	// Clarification is set when the model needs an answer before it can go
	// on. Send it with Reply.
	Clarification *Clarification

	// NotRelevant says the question was not about Cassandra or CQL.
	NotRelevant bool

	// Confidence is the model's own, from 0 to 1, when it gave one.
	Confidence float64
}

// Clarification is a question the model asks back.
type Clarification struct {
	Question string

	// Kind and Options are set when the model offers a choice: Kind is what
	// is being chosen ("keyspace", "table", "column", ...) and Options are
	// the candidates. Either the option chosen or any other text may be sent
	// back with Reply.
	Kind    string
	Options []string
}

// ProviderInfo describes a provider for a settings screen.
type ProviderInfo struct {
	// Name is how the provider is written in config.AIConfig.Provider.
	Name        string
	DisplayName string

	// DefaultModel and DefaultURL are used when the configuration sets none.
	DefaultModel string
	DefaultURL   string

	// NeedsKey and NeedsURL say what has to be configured before it answers.
	NeedsKey bool
	NeedsURL bool
}

// Providers is every provider an Assistant can use, in the order cqlai's
// PREFERENCES window offers them. Mock is left out: it answers nothing.
func Providers() []ProviderInfo {
	var out []ProviderInfo
	for _, p := range internalai.ProviderDetails() {
		if !p.Converses {
			continue
		}
		out = append(out, ProviderInfo{
			Name:         p.Name,
			DisplayName:  p.DisplayName,
			DefaultModel: p.DefaultModel,
			DefaultURL:   p.DefaultURL,
			NeedsKey:     p.NeedsKey,
			NeedsURL:     p.NeedsURL,
		})
	}
	return out
}
