package ai

import (
	"strings"
	"testing"

	"github.com/axonops/cqlai/internal/policy"
	"github.com/axonops/cqlai/pkg/db"
)

func cacheWith(keyspaces ...string) *db.SchemaCache {
	return &db.SchemaCache{
		Keyspaces:   keyspaces,
		Tables:      map[string][]db.CachedTableInfo{},
		Columns:     map[string]map[string][]db.ColumnInfo{},
		SearchIndex: &db.SearchIndex{TableTokens: map[string][]string{}},
	}
}

// TestAConversationAnswersFromItsOwnSchema: a conversation started with a
// schema of its own never reads globalAI's, and one started without falls
// back to globalAI as the CHAT view always has.
func TestAConversationAnswersFromItsOwnSchema(t *testing.T) {
	saved := globalAI
	t.Cleanup(func() { globalAI = saved })

	var err error
	globalAI, err = NewAIFromCache(nil, cacheWith("global_ks"))
	if err != nil {
		t.Fatal(err)
	}
	own, err := NewAIFromCache(nil, cacheWith("own_ks"))
	if err != nil {
		t.Fatal(err)
	}

	cm := NewConversationManager()
	bound, err := cm.StartConversationFor(own, policy.ReadOnly(), nil, "ollama", "m", "", "http://127.0.0.1:1", "q", "")
	if err != nil {
		t.Fatal(err)
	}
	unbound, err := cm.StartConversation("ollama", "m", "", "http://127.0.0.1:1", "q", "")
	if err != nil {
		t.Fatal(err)
	}

	for _, run := range []func(*AIConversation) *CommandResult{
		func(c *AIConversation) *CommandResult { return c.runCommand(ToolListKeyspaces, "") },
		func(c *AIConversation) *CommandResult { return c.executeToolCall("list_keyspaces", map[string]any{}) },
	} {
		if got := run(bound).Data; !strings.Contains(got, "own_ks") || strings.Contains(got, "global_ks") {
			t.Errorf("bound conversation answered %q", got)
		}
		if got := run(unbound).Data; !strings.Contains(got, "global_ks") {
			t.Errorf("unbound conversation answered %q", got)
		}
	}

	if _, err := cm.StartConversationFor(nil, policy.ReadOnly(), nil, "ollama", "m", "", "", "q", ""); err == nil {
		t.Error("a conversation with no schema was started")
	}
	if _, err := GetConversationManager().GetConversation(bound.ID); err == nil {
		t.Error("a conversation on its own manager is in the global one")
	}
}

func TestSchemaContextForLeavesOutWhatIsHidden(t *testing.T) {
	cache := cacheWith("shop", "system_auth")
	cache.Tables["shop"] = []db.CachedTableInfo{{TableInfo: db.TableInfo{TableName: "orders"}}}
	cache.Tables["system_auth"] = []db.CachedTableInfo{{TableInfo: db.TableInfo{TableName: "roles"}}}
	a, err := NewAIFromCache(nil, cache)
	if err != nil {
		t.Fatal(err)
	}

	got := a.SchemaContextFor(policy.ReadOnly(), 20)
	if !strings.Contains(got, "shop.orders") || strings.Contains(got, "system_auth") {
		t.Errorf("schema context: %q", got)
	}
	if all, _ := a.GetSchemaContext(20); !strings.Contains(all, "system_auth.roles") {
		t.Errorf("GetSchemaContext should still show everything: %q", all)
	}
}

// TestTheResolverCanBeReplacedWhileToolsRun is for -race: a refresh swaps the
// resolver while conversations are searching with it.
func TestTheResolverCanBeReplacedWhileToolsRun(t *testing.T) {
	cache := cacheWith("shop")
	cache.Tables["shop"] = []db.CachedTableInfo{{TableInfo: db.TableInfo{TableName: "orders"}}}
	a, err := NewAIFromCache(nil, cache)
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 50; i++ {
			a.setResolver(NewResolver(cache))
		}
	}()
	for i := 0; i < 50; i++ {
		executeCommandFor(policy.ReadOnly(), a, ToolFuzzySearch, "orders")
	}
	<-done
}
