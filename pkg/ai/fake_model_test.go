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

// fakeModel is a provider that speaks the OpenAI chat completions API, and
// OpenAI's Responses API at /responses, and answers from a script, one reply per request. It stands in for a real model
// so that the whole conversation, tool calls included, runs as it would
// against one.
type fakeModel struct {
	server *httptest.Server

	// hold, when set, keeps every request waiting until it is closed, and
	// arrived is told of each request as it starts waiting.
	hold    chan struct{}
	arrived chan struct{}

	mu       sync.Mutex
	replies  []fakeReply
	paths    []string   // the path of each request
	requests []string   // the text of every message of each request
	roles    [][]string // the role of every message of each request
	models   []string   // what GET /models lists
}

// fakeReply is one response: a status and a body.
type fakeReply struct {
	status int
	body   string

	// message is the reply in chat completions' shape, nil for a refusal.
	message map[string]any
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
	if strings.HasSuffix(r.URL.Path, "/models") {
		m.listModels(w)
		return
	}
	body, _ := io.ReadAll(r.Body)
	type message struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	}
	var req struct {
		Messages []message `json:"messages"`
		Input    []message `json:"input"`
	}
	_ = json.Unmarshal(body, &req)
	toResponses := strings.HasSuffix(r.URL.Path, "/responses")
	if toResponses {
		req.Messages = req.Input
	}
	var text strings.Builder
	var roles []string
	for _, msg := range req.Messages {
		roles = append(roles, msg.Role)
		var s string
		if json.Unmarshal(msg.Content, &s) == nil {
			text.WriteString(s)
		} else {
			text.Write(msg.Content)
		}
		text.WriteString("\n")
	}

	m.mu.Lock()
	m.paths = append(m.paths, r.URL.Path)
	m.requests = append(m.requests, text.String())
	m.roles = append(m.roles, roles)
	if len(m.replies) == 0 {
		m.mu.Unlock()
		// 400 rather than 500, which the client would retry.
		http.Error(w, `{"error":{"message":"the script has run out"}}`, http.StatusBadRequest)
		return
	}
	reply := m.replies[0]
	m.replies = m.replies[1:]
	m.mu.Unlock()
	if toResponses && reply.message != nil {
		reply.body = asResponse(reply.message)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(reply.status)
	_, _ = io.WriteString(w, reply.body)
}

// asResponse is a chat completions message as the Responses API sends it,
// after the reasoning its models put first.
func asResponse(message map[string]any) string {
	output := []map[string]any{{"type": "reasoning", "id": "rs-test", "summary": []any{}}}
	if calls, ok := message["tool_calls"].([]map[string]any); ok {
		for _, call := range calls {
			function := call["function"].(map[string]any)
			output = append(output, map[string]any{
				"type": "function_call", "call_id": call["id"],
				"name": function["name"], "arguments": function["arguments"],
			})
		}
	} else {
		output = append(output, map[string]any{
			"type": "message", "role": "assistant",
			"content": []map[string]any{{"type": "output_text", "text": message["content"]}},
		})
	}
	body, _ := json.Marshal(map[string]any{
		"id": "resp-test", "object": "response", "status": "completed", "output": output,
	})
	return string(body)
}

func (m *fakeModel) listModels(w http.ResponseWriter) {
	m.mu.Lock()
	data := make([]map[string]any, 0, len(m.models))
	for _, id := range m.models {
		data = append(data, map[string]any{"id": id, "object": "model", "created": 0, "owned_by": "test"})
	}
	m.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": data})
}

// fails queues a refusal with the status and body given.
func (m *fakeModel) fails(status int, body string) *fakeModel {
	m.mu.Lock()
	m.replies = append(m.replies, fakeReply{status: status, body: body})
	m.mu.Unlock()
	return m
}

// lastRole is the role of the last message of the nth request, from 0.
func (m *fakeModel) lastRole(n int) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if n >= len(m.roles) || len(m.roles[n]) == 0 {
		return ""
	}
	return m.roles[n][len(m.roles[n])-1]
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
	m.replies = append(m.replies, fakeReply{status: http.StatusOK, body: string(body), message: message})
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

// openAIConfig is OpenAI at its own address, with the requests to it carried
// to the fake instead.
func (m *fakeModel) openAIConfig() *config.AIConfig {
	return &config.AIConfig{Provider: "openai", Model: "test-model", APIKey: "openai-key",
		HTTPClient: &http.Client{Transport: divert(strings.TrimPrefix(m.server.URL, "http://"))}}
}

// divert sends every request to the host it names, whatever its URL says.
type divert string

func (host divert) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host = "http", string(host)
	return http.DefaultTransport.RoundTrip(r)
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
