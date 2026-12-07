package ai

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	internalai "github.com/axonops/cqlai/internal/ai"
	"github.com/axonops/cqlai/pkg/config"
	"github.com/axonops/cqlai/pkg/db"
)

// fakeModel is a provider that speaks the OpenAI chat completions API and
// answers from a script, one reply per request. It stands in for a real model
// so that the whole conversation, tool calls included, runs as it would
// against one.
type fakeModel struct {
	server *httptest.Server

	// hold, when set, keeps every request waiting until it is closed, and
	// arrived is told of each request as it starts waiting.
	hold    chan struct{}
	arrived chan struct{}

	mu       sync.Mutex
	replies  []string // response bodies, in order
	requests []string // the text of every message of each request
}

func newFakeModel(t *testing.T) *fakeModel {
	t.Helper()
	return startFakeModel(t, &fakeModel{})
}

// newHeldFakeModel is a fake whose requests wait until release is called.
func newHeldFakeModel(t *testing.T) (m *fakeModel, release func()) {
	t.Helper()
	m = &fakeModel{hold: make(chan struct{}), arrived: make(chan struct{}, 16)}
	var once sync.Once
	release = func() { once.Do(func() { close(m.hold) }) }
	t.Cleanup(release)
	return startFakeModel(t, m), release
}

func startFakeModel(t *testing.T, m *fakeModel) *fakeModel {
	m.server = httptest.NewServer(http.HandlerFunc(m.serve))
	t.Cleanup(m.server.Close)
	return m
}

func (m *fakeModel) serve(w http.ResponseWriter, r *http.Request) {
	if m.hold != nil {
		m.arrived <- struct{}{}
		select {
		case <-m.hold:
		case <-r.Context().Done():
			return
		}
	}
	body, _ := io.ReadAll(r.Body)
	var req struct {
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	_ = json.Unmarshal(body, &req)
	var text strings.Builder
	for _, msg := range req.Messages {
		var s string
		if json.Unmarshal(msg.Content, &s) == nil {
			text.WriteString(s)
		} else {
			text.Write(msg.Content)
		}
		text.WriteString("\n")
	}

	m.mu.Lock()
	m.requests = append(m.requests, text.String())
	if len(m.replies) == 0 {
		m.mu.Unlock()
		// 400 rather than 500, which the client would retry.
		http.Error(w, `{"error":{"message":"the script has run out"}}`, http.StatusBadRequest)
		return
	}
	reply := m.replies[0]
	m.replies = m.replies[1:]
	m.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, reply)
}

// callsTool queues a reply that calls a tool.
func (m *fakeModel) callsTool(name string, args map[string]any) *fakeModel {
	encoded, _ := json.Marshal(args)
	m.queue(map[string]any{
		"role": "assistant",
		"tool_calls": []map[string]any{{
			"id":   fmt.Sprintf("call-%d", len(m.replies)),
			"type": "function",
			"function": map[string]any{
				"name":      name,
				"arguments": string(encoded),
			},
		}},
	}, "tool_calls")
	return m
}

// says queues a reply in plain text.
func (m *fakeModel) says(text string) *fakeModel {
	m.queue(map[string]any{"role": "assistant", "content": text}, "stop")
	return m
}

func (m *fakeModel) queue(message map[string]any, finish string) {
	body, _ := json.Marshal(map[string]any{
		"id":      "chatcmpl-test",
		"object":  "chat.completion",
		"created": 0,
		"model":   "test-model",
		"choices": []map[string]any{{
			"index":         0,
			"message":       message,
			"finish_reason": finish,
		}},
	})
	m.mu.Lock()
	m.replies = append(m.replies, string(body))
	m.mu.Unlock()
}

// request is the text of the nth request the model received, from 0.
func (m *fakeModel) request(n int) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if n >= len(m.requests) {
		return ""
	}
	return m.requests[n]
}

func (m *fakeModel) requestCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.requests)
}

// config points a provider that takes no key at the fake.
func (m *fakeModel) config() *config.AIConfig {
	return &config.AIConfig{Provider: "ollama", Model: "test-model", URL: m.server.URL}
}

// schemaOf is a schema cache holding one table per keyspace, each keyed on id.
func schemaOf(tables map[string]string) *db.SchemaCache {
	cache := &db.SchemaCache{
		Tables:      map[string][]db.CachedTableInfo{},
		Columns:     map[string]map[string][]db.ColumnInfo{},
		SearchIndex: &db.SearchIndex{TableTokens: map[string][]string{}},
	}
	for keyspace, table := range tables {
		cache.Keyspaces = append(cache.Keyspaces, keyspace)
		columns := []db.ColumnInfo{
			{Name: "id", DataType: "int", Kind: "partition_key"},
			{Name: "total", DataType: "decimal", Kind: "regular"},
		}
		cache.Tables[keyspace] = []db.CachedTableInfo{{TableInfo: db.TableInfo{
			KeyspaceName:  keyspace,
			TableName:     table,
			Columns:       columns,
			PartitionKeys: []string{"id"},
		}}}
		cache.Columns[keyspace] = map[string][]db.ColumnInfo{table: columns}
	}
	return cache
}

// newTestAssistant is an Assistant on a schema cache rather than a session.
func newTestAssistant(t *testing.T, cache *db.SchemaCache, cfg *config.AIConfig) (*Assistant, error) {
	t.Helper()
	schema, err := internalai.NewAIFromCache(nil, cache)
	if err != nil {
		return nil, err
	}
	return newAssistant(schema, cfg)
}
