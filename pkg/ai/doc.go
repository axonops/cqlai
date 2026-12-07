// Package ai turns questions in plain language into CQL, using the same
// providers, prompts and schema tools as cqlai's CHAT view.
//
// An Assistant is built for one connection. Its schema cache, its policy and
// its conversations are its own, so several assistants on different sessions
// can run in one process without seeing each other's schema.
//
// An Assistant never runs what it generates. Ask returns the CQL, says whether
// it would change anything, and leaves running it to the caller:
//
//	// session is a *db.Session from github.com/axonops/cqlai/pkg/db.
//	cfg := &config.AIConfig{Provider: "anthropic", APIKey: os.Getenv("ANTHROPIC_API_KEY")}
//	assistant, err := ai.New(session, cfg)
//	if err != nil {
//		return err
//	}
//	answer, err := assistant.Ask(ctx, "the ten most recent orders for customer 42")
//	if err != nil {
//		return err
//	}
//	for answer.Clarification != nil {
//		choice := askTheUser(answer.Clarification) // the caller's own UI
//		answer, err = assistant.Reply(ctx, answer.ConversationID, choice)
//		if err != nil {
//			return err
//		}
//	}
//	if answer.CQL != "" && !answer.Mutating {
//		// Safe to run answer.CQL without asking.
//	}
//
// A provider's refusal is a *ProviderError carrying the HTTP status and the
// provider's own reason. errors.Is sorts it into ErrAuth, ErrModelNotFound,
// ErrRateLimited or ErrUnreachable. Check tries a configuration before it is
// saved, ListModels fills a choice of models, and config.AIConfig.HTTPClient,
// when set, carries every request to the provider, for a proxy or a CA bundle.
//
// The model looks the schema up through tools while it works. Those tools
// answer from the assistant's own cache and see every keyspace but
// system_auth; nothing they do reads rows or changes anything.
package ai
