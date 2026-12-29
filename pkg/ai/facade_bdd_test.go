package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/cucumber/godog"

	"github.com/axonops/cqlai/pkg/config"
)

// facadeWorld is the state of one ai-facade.feature scenario.
type facadeWorld struct {
	t *testing.T

	first, second       *connectionUnderTest
	assistant           *Assistant // the one asked, kept for replies to it
	answer              *Answer
	err                 error
	requestsAtStatement int
}

// connectionUnderTest is one connection's schema, fake model and assistant.
type connectionUnderTest struct {
	keyspace string
	tables   map[string]string
	model    *fakeModel
	openAI   bool // the model is reached as OpenAI rather than by a URL
}

func (w *facadeWorld) connection(qualified string) (*connectionUnderTest, error) {
	keyspace, table, ok := strings.Cut(qualified, ".")
	if !ok {
		return nil, fmt.Errorf("%q is not keyspace.table", qualified)
	}
	return &connectionUnderTest{
		keyspace: keyspace,
		tables:   map[string]string{keyspace: table},
		model:    newFakeModel(w.t),
	}, nil
}

func (c *connectionUnderTest) assistant(t *testing.T) (*Assistant, error) {
	cfg := c.model.config()
	if c.openAI {
		cfg = c.model.openAIConfig()
	}
	return newTestAssistant(t, schemaOf(c.tables), cfg)
}

func (w *facadeWorld) theProviderIsOpenAI() error {
	w.first.openAI = true
	return nil
}

func (w *facadeWorld) everyRequestWentTo(path string) error {
	if len(w.first.model.paths) == 0 {
		return errors.New("nothing was sent to the model")
	}
	for _, got := range w.first.model.paths {
		if got != path {
			return fmt.Errorf("a request went to %s, want %s", got, path)
		}
	}
	return nil
}

func (w *facadeWorld) aConnectionWithTable(qualified string) (err error) {
	w.first, err = w.connection(qualified)
	return err
}

func (w *facadeWorld) aSecondConnectionWithTable(qualified string) (err error) {
	w.second, err = w.connection(qualified)
	return err
}

func (w *facadeWorld) theModelWillWrite(operation, qualified string) error {
	keyspace, table, _ := strings.Cut(qualified, ".")
	w.first.model.callsTool("submit_query_plan", plan(map[string]any{
		"operation": operation, "keyspace": keyspace, "table": table,
		"where": []map[string]any{{"column": "id", "operator": "=", "value": 42}},
	}))
	return nil
}

func (w *facadeWorld) theSchemaAlsoHasTheTable(qualified string) error {
	keyspace, table, ok := strings.Cut(qualified, ".")
	if !ok {
		return fmt.Errorf("%q is not keyspace.table", qualified)
	}
	w.first.tables[keyspace] = table
	return nil
}

func (w *facadeWorld) theModelWillInsertRows(n int, qualified string) error {
	keyspace, table, _ := strings.Cut(qualified, ".")
	rows := make([]map[string]any, n)
	for i := range rows {
		rows[i] = map[string]any{"id": i + 1, "total": (i + 1) * 10}
	}
	w.first.model.callsTool("submit_query_plan", plan(map[string]any{
		"operation": "INSERT", "keyspace": keyspace, "table": table, "rows": rows,
	}))
	return nil
}

func (w *facadeWorld) theAnswerIsTheCQLBelow(cql *godog.DocString) error {
	return w.theAnswerIsTheCQL(strings.TrimSpace(cql.Content))
}

func (w *facadeWorld) theModelWillAskWhich(kind, options string) error {
	w.first.model.callsTool("user_selection", map[string]any{"type": kind, "options": splitList(options)})
	return nil
}

func (w *facadeWorld) iAsk(question string) error {
	a, err := w.first.assistant(w.t)
	if err != nil {
		return err
	}
	w.answer, w.err = a.Ask(context.Background(), question)
	if w.err == nil && w.answer.CQL != "" {
		w.requestsAtStatement = w.first.model.requestCount()
	}
	w.assistant = a
	return nil
}

func (w *facadeWorld) currentAssistant() (*Assistant, error) {
	if w.assistant != nil {
		return w.assistant, nil
	}
	return w.first.assistant(w.t)
}

func (w *facadeWorld) iReply(reply string) error {
	if w.answer == nil {
		return errors.New("nothing was asked")
	}
	return w.iReplyTo(reply, w.answer.ConversationID)
}

func (w *facadeWorld) iReplyTo(reply, conversation string) error {
	a, err := w.currentAssistant()
	if err != nil {
		return err
	}
	w.answer, w.err = a.Reply(context.Background(), conversation, reply)
	return nil
}

func (w *facadeWorld) theAnswerIsTheCQL(cql string) error {
	if w.err != nil {
		return w.err
	}
	if w.answer.CQL != cql {
		return fmt.Errorf("CQL: got %q, want %q", w.answer.CQL, cql)
	}
	return nil
}

func (w *facadeWorld) theAnswerDoesNotChangeData() error {
	if w.answer.Mutating {
		return errors.New("the answer is marked as changing data")
	}
	return nil
}

func (w *facadeWorld) theAnswerChangesData() error {
	if !w.answer.Mutating {
		return errors.New("the answer is not marked as changing data")
	}
	return nil
}

func (w *facadeWorld) nothingSentAfterTheStatement() error {
	if got := w.first.model.requestCount(); got != w.requestsAtStatement {
		return fmt.Errorf("%d requests reached the model after the statement was written", got-w.requestsAtStatement)
	}
	return nil
}

func (w *facadeWorld) theAssistantAsksWhich(kind, options string) error {
	if w.err != nil {
		return w.err
	}
	c := w.answer.Clarification
	if c == nil {
		return fmt.Errorf("no clarification; the answer was %+v", w.answer)
	}
	if c.Kind != kind || strings.Join(c.Options, ", ") != strings.Join(splitList(options), ", ") {
		return fmt.Errorf("clarification: got %s of %v", c.Kind, c.Options)
	}
	if w.answer.CQL != "" {
		return errors.New("a clarification came with CQL")
	}
	return nil
}

func (w *facadeWorld) bothAskedAtOnce() error {
	connections := []*connectionUnderTest{w.first, w.second}
	assistants := make([]*Assistant, len(connections))
	for i, c := range connections {
		c.model.callsTool("list_keyspaces", map[string]any{}).
			callsTool("submit_query_plan", plan(map[string]any{
				"operation": "SELECT", "keyspace": c.keyspace, "table": c.tables[c.keyspace],
			}))
		var err error
		if assistants[i], err = c.assistant(w.t); err != nil {
			return err
		}
	}

	errs := make([]error, len(connections))
	var wg sync.WaitGroup
	for i := range connections {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = assistants[i].Ask(context.Background(), "list the keyspaces")
		}(i)
	}
	wg.Wait()
	return errors.Join(errs...)
}

func toldOnlyOf(c *connectionUnderTest, keyspace string) error {
	want := "result: Keyspaces: " + keyspace + "\n"
	if got := c.model.request(1); !strings.Contains(got, want) {
		return fmt.Errorf("the model was not told %q; it was sent:\n%s", strings.TrimSpace(want), got)
	}
	return nil
}

func (w *facadeWorld) firstToldOnlyOf(keyspace string) error  { return toldOnlyOf(w.first, keyspace) }
func (w *facadeWorld) secondToldOnlyOf(keyspace string) error { return toldOnlyOf(w.second, keyspace) }

func (w *facadeWorld) iBuildForProvider(provider string) error {
	_, w.err = newTestAssistant(w.t, schemaOf(w.first.tables), &config.AIConfig{Provider: provider})
	return nil
}

func (w *facadeWorld) buildingFailsNotConfigured() error {
	if !errors.Is(w.err, ErrNotConfigured) {
		return fmt.Errorf("got %v, want ErrNotConfigured", w.err)
	}
	return nil
}

func (w *facadeWorld) theReplyFails() error {
	if w.err == nil {
		return errors.New("the reply succeeded")
	}
	return nil
}

func (w *facadeWorld) theProviderWillRefuse(status int, reason string) error {
	w.first.model.fails(status, geminiError(status, "REFUSED", reason))
	return nil
}

func (w *facadeWorld) theQuestionFailsWith(status int, reason string) error {
	var failure *ProviderError
	if !errors.As(w.err, &failure) {
		return fmt.Errorf("got %v, want a *ProviderError", w.err)
	}
	if failure.Status != status || failure.Message != reason {
		return fmt.Errorf("got %d %q, want %d %q", failure.Status, failure.Message, status, reason)
	}
	return nil
}

var failureKinds = map[string]error{
	"the key is refused":   ErrAuth,
	"the model is unknown": ErrModelNotFound,
	"too many requests":    ErrRateLimited,
}

func (w *facadeWorld) theFailureIsOfTheKind(kind string) error {
	want, ok := failureKinds[kind]
	if !ok {
		return fmt.Errorf("no kind %q", kind)
	}
	for name, other := range failureKinds {
		if is := errors.Is(w.err, other); is != (other == want) {
			return fmt.Errorf("errors.Is(err, %s) is %v for %v", name, is, w.err)
		}
	}
	return nil
}

func (w *facadeWorld) theModelWillLookUpTheKeyspaces() error {
	w.first.model.callsTool("list_keyspaces", map[string]any{})
	return nil
}

func (w *facadeWorld) theRequestAfterTheLookupEndsOnTheUsersTurn() error {
	if w.err != nil {
		return w.err
	}
	if got := w.first.model.lastRole(1); got != "user" {
		return fmt.Errorf("it ends on a %q message", got)
	}
	return nil
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func initFacadeScenario(t *testing.T) func(*godog.ScenarioContext) {
	return func(ctx *godog.ScenarioContext) {
		w := &facadeWorld{}
		ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
			*w = facadeWorld{t: t}
			return ctx, nil
		})

		ctx.Step(`^a connection whose schema has the table "([^"]*)"$`, w.aConnectionWithTable)
		ctx.Step(`^a second connection whose schema has the table "([^"]*)"$`, w.aSecondConnectionWithTable)
		ctx.Step(`^the model will (?:then )?write a "([^"]*)" on "([^"]*)"$`, w.theModelWillWrite)
		ctx.Step(`^the model will ask which "([^"]*)" of "([^"]*)"$`, w.theModelWillAskWhich)
		ctx.Step(`^I ask "([^"]*)"$`, w.iAsk)
		ctx.Step(`^I reply "([^"]*)"$`, w.iReply)
		ctx.Step(`^I reply "([^"]*)" to the conversation "([^"]*)"$`, w.iReplyTo)
		ctx.Step(`^the answer is the CQL "([^"]*)"$`, w.theAnswerIsTheCQL)
	ctx.Step(`^the answer is the CQL:$`, w.theAnswerIsTheCQLBelow)
	ctx.Step(`^the connection's schema also has the table "([^"]*)"$`, w.theSchemaAlsoHasTheTable)
	ctx.Step(`^the model will write an INSERT of (\d+) rows into "([^"]*)"$`, w.theModelWillInsertRows)
		ctx.Step(`^the answer does not change data$`, w.theAnswerDoesNotChangeData)
		ctx.Step(`^the answer changes data$`, w.theAnswerChangesData)
		ctx.Step(`^nothing was sent to the model after it wrote the statement$`, w.nothingSentAfterTheStatement)
		ctx.Step(`^the assistant asks which "([^"]*)" with the options "([^"]*)"$`, w.theAssistantAsksWhich)
		ctx.Step(`^both connections are asked to list their keyspaces at the same time$`, w.bothAskedAtOnce)
		ctx.Step(`^the first connection's model is told only of keyspace "([^"]*)"$`, w.firstToldOnlyOf)
		ctx.Step(`^the second connection's model is told only of keyspace "([^"]*)"$`, w.secondToldOnlyOf)
		ctx.Step(`^I build an assistant for the provider "([^"]*)" with no key or URL$`, w.iBuildForProvider)
		ctx.Step(`^building fails because no provider is configured$`, w.buildingFailsNotConfigured)
		ctx.Step(`^the provider is OpenAI$`, w.theProviderIsOpenAI)
		ctx.Step(`^every request went to "([^"]*)"$`, w.everyRequestWentTo)
		ctx.Step(`^the reply fails$`, w.theReplyFails)
		ctx.Step(`^the provider will refuse with status (\d+) and the reason "([^"]*)"$`, w.theProviderWillRefuse)
		ctx.Step(`^the question fails with status (\d+) and the reason "([^"]*)"$`, w.theQuestionFailsWith)
		ctx.Step(`^the failure is of the kind "([^"]*)"$`, w.theFailureIsOfTheKind)
		ctx.Step(`^the model will look up the keyspaces first$`, w.theModelWillLookUpTheKeyspaces)
		ctx.Step(`^the request after the lookup ends on the user's turn$`, w.theRequestAfterTheLookupEndsOnTheUsersTurn)
	}
}

func TestAIFacade_BDD(t *testing.T) {
	suite := godog.TestSuite{
		Name:                "ai-facade",
		ScenarioInitializer: initFacadeScenario(t),
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../../test/bdd/features/ai-facade.feature"},
			Strict:   true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("BDD scenarios failed — see output above for details")
	}
}
