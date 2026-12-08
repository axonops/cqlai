package ai

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/axonops/cqlai/pkg/config"
)

func plan(fields map[string]any) map[string]any {
	if _, ok := fields["confidence"]; !ok {
		fields["confidence"] = 0.9
	}
	return fields
}

func TestAskReturnsAReadWithoutRunningIt(t *testing.T) {
	model := newFakeModel(t)
	model.callsTool("get_schema", map[string]any{"keyspace": "shop", "table": "orders"}).
		callsTool("submit_query_plan", plan(map[string]any{
			"operation": "SELECT", "keyspace": "shop", "table": "orders",
			"where": []map[string]any{{"column": "id", "operator": "=", "value": 42}},
		}))

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	answer, err := a.Ask(context.Background(), "order 42")
	require.NoError(t, err)

	assert.Equal(t, "SELECT * FROM shop.orders WHERE id = 42;", answer.CQL)
	assert.False(t, answer.Mutating)
	assert.Nil(t, answer.Clarification)
	assert.NotEmpty(t, answer.ConversationID)
	assert.Contains(t, model.request(1), "Partition Keys: [id]", "the schema tool answered from the assistant's cache")
}

func TestAskReturnsAChangeWithoutRunningIt(t *testing.T) {
	model := newFakeModel(t)
	// The model calls its own delete read-only; that is not believed.
	model.callsTool("submit_query_plan", plan(map[string]any{
		"operation": "DELETE", "keyspace": "shop", "table": "orders", "read_only": true,
		"where": []map[string]any{{"column": "id", "operator": "=", "value": 42}},
	}))

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	answer, err := a.Ask(context.Background(), "delete order 42")
	require.NoError(t, err)

	assert.Equal(t, "DELETE FROM shop.orders WHERE id = 42;", answer.CQL)
	assert.True(t, answer.Mutating)
	assert.Equal(t, 1, model.requestCount(), "nothing went back to the model after the plan")
}

func TestASchemaChangeIsMutatingAndWarned(t *testing.T) {
	model := newFakeModel(t)
	model.callsTool("submit_query_plan", plan(map[string]any{
		"operation": "DROP", "keyspace": "shop", "table": "orders",
	}))

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	answer, err := a.Ask(context.Background(), "drop the orders table")
	require.NoError(t, err)

	assert.True(t, answer.Mutating)
	assert.NotEmpty(t, answer.Warnings)
}

func TestAClarificationIsAskedAndAnswered(t *testing.T) {
	model := newFakeModel(t)
	model.callsTool("user_selection", map[string]any{"type": "table", "options": []string{"orders", "order_items"}}).
		callsTool("submit_query_plan", plan(map[string]any{
			"operation": "SELECT", "keyspace": "shop", "table": "orders", "limit": 10,
		}))

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	answer, err := a.Ask(context.Background(), "show me some orders")
	require.NoError(t, err)
	require.NotNil(t, answer.Clarification)
	assert.Empty(t, answer.CQL)
	assert.Equal(t, "table", answer.Clarification.Kind)
	assert.Equal(t, []string{"orders", "order_items"}, answer.Clarification.Options)

	answer, err = a.Reply(context.Background(), answer.ConversationID, "order_items")
	require.NoError(t, err)
	assert.Nil(t, answer.Clarification)
	assert.Equal(t, "SELECT * FROM shop.orders LIMIT 10;", answer.CQL)
	assert.Contains(t, model.request(1), "order_items", "the reply reached the model")
}

func TestAQuestionForMoreIsAClarification(t *testing.T) {
	model := newFakeModel(t)
	model.callsTool("not_enough_info", map[string]any{"message": "Which customer?"})

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	answer, err := a.Ask(context.Background(), "their orders")
	require.NoError(t, err)
	require.NotNil(t, answer.Clarification)
	assert.Equal(t, "Which customer?", answer.Clarification.Question)
	assert.Empty(t, answer.Clarification.Options)
}

func TestAnAnswerInWordsHasNoCQL(t *testing.T) {
	model := newFakeModel(t)
	model.callsTool("info", map[string]any{"content": "orders is keyed on id", "title": "orders"})

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	answer, err := a.Ask(context.Background(), "what is orders keyed on?")
	require.NoError(t, err)
	assert.Empty(t, answer.CQL)
	assert.False(t, answer.Mutating)
	assert.Contains(t, answer.Explanation, "orders is keyed on id")
}

func TestAnIrrelevantQuestionIsSaidToBe(t *testing.T) {
	model := newFakeModel(t)
	model.callsTool("not_relevant", map[string]any{"message": "That is not about Cassandra."})

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	answer, err := a.Ask(context.Background(), "what is the weather?")
	require.NoError(t, err)
	assert.True(t, answer.NotRelevant)
	assert.Equal(t, "That is not about Cassandra.", answer.Explanation)
	assert.Nil(t, answer.Clarification)
}

// TestTwoAssistantsDoNotShareSchema: each assistant's tools answer from its
// own session's schema, even with both asking at once.
func TestTwoAssistantsDoNotShareSchema(t *testing.T) {
	type side struct {
		keyspace, other string
		model           *fakeModel
		assistant       *Assistant
	}
	sides := []*side{{keyspace: "alpha", other: "beta"}, {keyspace: "beta", other: "alpha"}}
	for _, s := range sides {
		s.model = newFakeModel(t)
		s.model.callsTool("list_keyspaces", map[string]any{}).
			callsTool("list_tables", map[string]any{"keyspace": s.other}).
			callsTool("submit_query_plan", plan(map[string]any{
				"operation": "SELECT", "keyspace": s.keyspace, "table": "things",
			}))
		var err error
		s.assistant, err = newTestAssistant(t, schemaOf(map[string]string{s.keyspace: "things"}), s.model.config())
		require.NoError(t, err)
	}

	var wg sync.WaitGroup
	answers := make([]*Answer, len(sides))
	errs := make([]error, len(sides))
	for i, s := range sides {
		wg.Add(1)
		go func(i int, s *side) {
			defer wg.Done()
			answers[i], errs[i] = s.assistant.Ask(context.Background(), "everything")
		}(i, s)
	}
	wg.Wait()

	for i, s := range sides {
		require.NoError(t, errs[i])
		assert.Equal(t, "SELECT * FROM "+s.keyspace+".things;", answers[i].CQL)

		prompt := s.model.request(0)
		assert.Contains(t, prompt, s.keyspace+".things")
		assert.NotContains(t, prompt, s.other+".things", "the prompt describes the other session's schema")

		keyspaces := s.model.request(1)
		assert.Contains(t, keyspaces, "Keyspaces: "+s.keyspace)
		assert.NotContains(t, keyspaces, "Keyspaces: "+s.other)

		tables := s.model.request(2)
		assert.Contains(t, tables, "Tables in "+s.other+":")
		assert.NotContains(t, tables, "- things", "the other session's tables were listed")
	}
}

func TestSystemAuthIsNotShown(t *testing.T) {
	model := newFakeModel(t)
	model.callsTool("list_keyspaces", map[string]any{}).
		callsTool("submit_query_plan", plan(map[string]any{"operation": "SELECT", "keyspace": "shop", "table": "orders"}))

	cache := schemaOf(map[string]string{"shop": "orders", "system_auth": "roles"})
	a, err := newTestAssistant(t, cache, model.config())
	require.NoError(t, err)

	_, err = a.Ask(context.Background(), "list keyspaces")
	require.NoError(t, err)
	assert.NotContains(t, model.request(0), "Table: system_auth.roles")
	assert.NotContains(t, model.request(0), "  - system_auth\n")
	assert.Contains(t, model.request(1), "result: Keyspaces: shop\n", "system_auth was listed")
}

func TestReplyIsOnlyToThisAssistantsConversations(t *testing.T) {
	model := newFakeModel(t)
	model.callsTool("not_enough_info", map[string]any{"message": "Which customer?"})

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)
	b, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	answer, err := a.Ask(context.Background(), "their orders")
	require.NoError(t, err)

	_, err = b.Reply(context.Background(), answer.ConversationID, "42")
	assert.Error(t, err)
	_, err = a.Reply(context.Background(), "no-such-conversation", "42")
	assert.Error(t, err)
	_, err = a.Reply(context.Background(), answer.ConversationID, "  ")
	assert.Error(t, err)
}

func TestAnEmptyQuestionIsRefused(t *testing.T) {
	model := newFakeModel(t)
	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	_, err = a.Ask(context.Background(), " \n")
	assert.Error(t, err)
	assert.Zero(t, model.requestCount())
}

func TestAModelErrorIsReturned(t *testing.T) {
	model := newFakeModel(t) // an empty script fails every request
	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	_, err = a.Ask(context.Background(), "order 42")
	assert.Error(t, err)
}

func TestNewNeedsAProviderThatAnswers(t *testing.T) {
	cache := schemaOf(map[string]string{"shop": "orders"})
	for name, cfg := range map[string]*config.AIConfig{
		"no configuration":   nil,
		"no provider":        {},
		"an unknown one":     {Provider: "nonesuch"},
		"one without a key":  {Provider: "openai"},
		"ollama without url": {Provider: "ollama"},
		"mock":               {Provider: "mock"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.False(t, IsConfigured(cfg))
			_, err := newTestAssistant(t, cache, cfg)
			assert.ErrorIs(t, err, ErrNotConfigured)
		})
	}

	assert.True(t, IsConfigured(&config.AIConfig{Provider: "anthropic", APIKey: "k"}))
	assert.True(t, IsConfigured(&config.AIConfig{Provider: "openai", OpenAI: &config.AIProviderConfig{APIKey: "k"}}))
}

func TestNewNeedsASession(t *testing.T) {
	_, err := New(nil, &config.AIConfig{Provider: "anthropic", APIKey: "k"})
	assert.Error(t, err)
}

func TestProvidersComeFromTheTable(t *testing.T) {
	byName := map[string]ProviderInfo{}
	for _, p := range Providers() {
		byName[p.Name] = p
		assert.NotEmpty(t, p.DisplayName, p.Name)
		assert.NotEmpty(t, p.DefaultModel, p.Name)
	}

	assert.NotContains(t, byName, "mock", "mock answers nothing")
	for _, name := range []string{"openai", "anthropic", "gemini", "ollama", "openrouter"} {
		assert.Contains(t, byName, name)
	}
	assert.True(t, byName["anthropic"].NeedsKey)
	assert.False(t, byName["ollama"].NeedsKey)
	assert.True(t, byName["ollama"].NeedsURL)
	assert.NotEmpty(t, byName["ollama"].DefaultURL)
}

// TestAToolAskedForInTextUsesTheAssistantsSchema: a model that writes its
// tool call as JSON in its reply, rather than as a function call, is answered
// from the same schema.
func TestAToolAskedForInTextUsesTheAssistantsSchema(t *testing.T) {
	model := newFakeModel(t)
	model.says(`{"tool": "list_keyspaces", "params": {}}`).
		callsTool("submit_query_plan", plan(map[string]any{"operation": "SELECT", "keyspace": "shop", "table": "orders"}))

	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	answer, err := a.Ask(context.Background(), "list keyspaces")
	require.NoError(t, err)
	assert.Equal(t, "SELECT * FROM shop.orders;", answer.CQL)
	assert.Contains(t, model.request(1), "Keyspaces: shop\n")
}

// TestQuestionsInParallelOnOneAssistant: several conversations at once, one
// of them still waiting on the model while the others start and refresh the
// schema, are race-free.
func TestQuestionsInParallelOnOneAssistant(t *testing.T) {
	model, release := newHeldFakeModel(t)
	const questions = 4
	for i := 0; i < questions; i++ {
		model.callsTool("submit_query_plan", plan(map[string]any{"operation": "SELECT", "keyspace": "shop", "table": "orders"}))
	}
	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)

	var wg sync.WaitGroup
	errs := make([]error, questions)
	for i := 0; i < questions; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = a.Ask(context.Background(), "orders")
		}(i)
	}
	for i := 0; i < questions; i++ {
		<-model.arrived
	}
	// No session to fetch from, so it fails; it must not wait or race.
	assert.Error(t, a.RefreshSchema())
	release()
	wg.Wait()
	for _, err := range errs {
		assert.NoError(t, err)
	}
}

// TestAReplyWaitingBehindATurnHonoursItsContext: a second turn of one
// conversation waits for the first, and gives up when its context does.
func TestAReplyWaitingBehindATurnHonoursItsContext(t *testing.T) {
	model := newFakeModel(t)
	model.callsTool("not_enough_info", map[string]any{"message": "Which customer?"})
	a, err := newTestAssistant(t, schemaOf(map[string]string{"shop": "orders"}), model.config())
	require.NoError(t, err)
	answer, err := a.Ask(context.Background(), "their orders")
	require.NoError(t, err)

	// The next request waits until released.
	model.hold = make(chan struct{})
	model.arrived = make(chan struct{}, 1)
	defer close(model.hold)
	model.callsTool("submit_query_plan", plan(map[string]any{"operation": "SELECT", "keyspace": "shop", "table": "orders"}))

	go func() { _, _ = a.Reply(context.Background(), answer.ConversationID, "42") }()
	<-model.arrived

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err = a.Reply(ctx, answer.ConversationID, "43")
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}
