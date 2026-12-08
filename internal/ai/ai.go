package ai

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/axonops/cqlai/internal/policy"
	"github.com/axonops/cqlai/pkg/db"
)

// AI is the main orchestrator for AI features
type AI struct {
	cache *db.SchemaCache

	// resolver is replaced when the schema is fetched again, while tool calls
	// may be reading it.
	resolverMu sync.RWMutex
	resolver   *Resolver
	session    *db.Session
	config     *Config

	// schemaVersion is the cluster's schema version the cache was built
	// from, so a change made anywhere is noticed.
	versionMu     sync.Mutex
	schemaVersion string
}

// Config holds AI configuration
type Config struct {
	Provider    string // openai, anthropic, local
	Model       string
	APIKey      string
	Temperature float64
	MaxTokens   int
	PrivacyMode string // schema_only, allow_samples, full
	CacheTTL    time.Duration
}

// NewAI creates a new AI orchestrator
func NewAI(session *db.Session, config *Config) (*AI, error) {
	cache := db.NewSchemaCache(session)

	// Initialize schema cache
	if err := cache.Refresh(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema cache: %w", err)
	}

	resolver := NewResolver(cache)

	return &AI{
		cache:    cache,
		resolver: resolver,
		session:  session,
		config:   config,
	}, nil
}

// NewAIFromCache builds an AI that answers from a schema cache the caller
// already has. session may be nil, in which case nothing can refresh it.
func NewAIFromCache(session *db.Session, cache *db.SchemaCache) (*AI, error) {
	if cache == nil {
		return nil, fmt.Errorf("no schema cache")
	}
	a := &AI{
		cache:    cache,
		resolver: NewResolver(cache),
		session:  session,
		config:   &Config{Provider: "local", PrivacyMode: "schema_only"},
	}
	a.recordVersion()
	return a, nil
}

// NewAIWithCache creates a new AI orchestrator using the session's existing cache
func NewAIWithCache(session *db.Session, config *Config) (*AI, error) {
	// Use the cache that was already populated when the session was created
	cache := session.GetSchemaCache()
	if cache == nil {
		// Fallback to creating a new cache if session doesn't have one
		cache = db.NewSchemaCache(session)
		if err := cache.Refresh(); err != nil {
			return nil, fmt.Errorf("failed to initialize schema cache: %w", err)
		}
	}

	resolver := NewResolver(cache)

	return &AI{
		cache:    cache,
		resolver: resolver,
		session:  session,
		config:   config,
	}, nil
}

// GetSchemaContext returns schema information formatted for LLM context
func (ai *AI) GetSchemaContext(limit int) (string, error) {
	return ai.schemaContext(limit, func(string) bool { return true }, func(string, string) bool { return true }), nil
}

// SchemaContextFor is GetSchemaContext with only what p lets be seen.
func (ai *AI) SchemaContextFor(p policy.Policy, limit int) string {
	return ai.schemaContext(limit, p.Visible, p.VisibleTable)
}

func (ai *AI) schemaContext(limit int, keyspaceVisible func(string) bool, tableVisible func(string, string) bool) string {
	ai.cache.Mu.RLock()
	defer ai.cache.Mu.RUnlock()

	var keyspaces []string
	for _, ks := range ai.cache.Keyspaces {
		if keyspaceVisible(ks) {
			keyspaces = append(keyspaces, ks)
		}
	}

	var context strings.Builder
	context.WriteString("Available Cassandra Schema:\n\n")

	// List keyspaces
	fmt.Fprintf(&context, "Keyspaces (%d):\n", len(keyspaces))
	for _, ks := range keyspaces {
		fmt.Fprintf(&context, "  - %s\n", ks)
	}
	context.WriteString("\n")

	type tableRef struct{ keyspace, table string }
	var tables []tableRef
	for keyspace, cached := range ai.cache.Tables {
		for _, table := range cached {
			if tableVisible(keyspace, table.TableName) {
				tables = append(tables, tableRef{keyspace, table.TableName})
			}
		}
	}

	// In order, so the same tables are described every time.
	sort.Slice(tables, func(i, j int) bool {
		if tables[i].keyspace != tables[j].keyspace {
			return tables[i].keyspace < tables[j].keyspace
		}
		return tables[i].table < tables[j].table
	})

	// List tables with columns
	for i, t := range tables {
		if limit > 0 && i >= limit {
			fmt.Fprintf(&context, "\n... and %d more tables\n", len(tables)-i)
			break
		}

		fmt.Fprintf(&context, "Table: %s.%s\n", t.keyspace, t.table)

		// Add columns
		if columns, ok := ai.cache.Columns[t.keyspace][t.table]; ok {
			context.WriteString("  Columns:\n")
			for _, col := range columns {
				kind := ""
				if col.Kind == "partition_key" || col.Kind == "clustering" {
					kind = fmt.Sprintf(" (%s)", col.Kind)
				}
				fmt.Fprintf(&context, "    - %s %s%s\n", col.Name, col.DataType, kind)
			}
		}
		context.WriteString("\n")
	}

	return context.String()
}

// GetSchemaStats returns statistics about the cached schema
func (ai *AI) GetSchemaStats() map[string]any {
	ai.cache.Mu.RLock()
	defer ai.cache.Mu.RUnlock()

	return map[string]any{
		"keyspaces":    ai.cache.Keyspaces,
		"table_count":  ai.cache.CountTotalTables(),
		"last_refresh": ai.cache.LastRefresh,
	}
}

// RefreshSchema manually refreshes the schema cache
func (ai *AI) RefreshSchema() error {
	return ai.cache.Refresh()
}

// Reload refreshes the schema cache, rebuilds the fuzzy search over it and
// records which schema version it now holds.
func (ai *AI) Reload() error {
	if err := ai.cache.Refresh(); err != nil {
		return err
	}
	ai.setResolver(NewResolver(ai.cache))
	ai.recordVersion()
	return nil
}

func (ai *AI) currentResolver() *Resolver {
	ai.resolverMu.RLock()
	defer ai.resolverMu.RUnlock()
	return ai.resolver
}

func (ai *AI) setResolver(r *Resolver) {
	ai.resolverMu.Lock()
	ai.resolver = r
	ai.resolverMu.Unlock()
}

// GetCache returns the schema cache
func (ai *AI) GetCache() *db.SchemaCache {
	return ai.cache
}

// Helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// GetConversationHistory returns the conversation messages for a given conversation ID
func GetConversationHistory(conversationID string) []ConversationMessage {
	return conversationManager.GetConversationMessages(conversationID)
}
