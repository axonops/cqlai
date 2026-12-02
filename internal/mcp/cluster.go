package mcp

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/axonops/cqlai/internal/ai"
	"github.com/axonops/cqlai/internal/db"
	"github.com/axonops/cqlai/internal/policy"
	"github.com/axonops/cqlai/internal/router"
	"github.com/axonops/cqlai/internal/session"
)

// cluster is the server's connection, made when it can be rather than before
// the server starts.
//
// An MCP client starts the server when it starts, which is not when the
// cluster is up: a laptop's local cluster, a VPN not yet connected. A server
// that exits then is one the client shows as broken until it is restarted by
// hand. So the server starts regardless, says it is not connected when asked,
// and tries again when a tool is called.
//
// It is a session of the server's own, with a schema cache of its own, even
// in the terminal app: a model's queries must not change the shell's session
// - its consistency, its tracing - and the shell's must not change theirs.
type cluster struct {
	opts  db.SessionOptions
	where string              // which connection, and where it came from, for messages
	scrub func(string) string // keeps the password out of a driver's error
	mgr   *session.Manager

	// retry is how long after a failed attempt the next one waits. A model
	// calling tools in a loop must not turn into a connection storm.
	retry time.Duration

	mu      sync.Mutex
	session *db.Session
	schema  *ai.AI
	failed  string // why the last attempt failed
	tried   time.Time
}

// start makes the first attempt in the background, so the client's
// initialize is answered at once.
func (c *cluster) start() {
	go func() { _, _, _ = c.connected() }()
}

// connected is the session and its schema cache, connecting first if there
// is none and the last attempt was long enough ago. Without one, it says why.
func (c *cluster) connected() (*db.Session, *ai.AI, string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.session != nil {
		return c.session, c.schema, ""
	}
	if c.failed != "" && time.Since(c.tried) < c.retry {
		return nil, nil, c.failed
	}

	c.tried = time.Now()
	sess, err := db.NewSessionWithOptions(c.opts)
	if err != nil {
		c.failed = fmt.Sprintf("not connected to %s: %s", c.where, c.scrub(err.Error()))
		return nil, nil, c.failed
	}
	schema, err := ai.NewSchemaTools(sess)
	if err != nil {
		sess.Close()
		c.failed = fmt.Sprintf("connected to %s, and could not read the schema: %s", c.where, c.scrub(err.Error()))
		return nil, nil, c.failed
	}
	c.session, c.schema, c.failed = sess, schema, ""
	return sess, schema, ""
}

// env is what a call runs against under pol: the session as it is now, or
// the reason there is none.
func (c *cluster) env(pol policy.Policy) ai.ToolEnv {
	sess, schema, reason := c.connected()
	if sess == nil {
		return ai.ToolEnv{Policy: pol, NotConnected: reason}
	}
	return ai.ToolEnv{
		Policy:   SessionPolicy(pol, sess),
		Session:  sess,
		Schema:   schema,
		Describe: Describer(sess, c.mgr),
	}
}

// SessionPolicy is pol, told what the gate needs from the cluster: a table's
// partition key, to tell a scan from a read of one partition; its columns, to
// tell whether a redaction applies; and what a materialized view is of, so it
// is hidden and redacted as its base table is.
func SessionPolicy(pol policy.Policy, sess *db.Session) policy.Policy {
	return pol.
		WithPartitionKey(func(keyspace, table string) []string {
			key, _ := sess.TableKey(keyspace, table)
			return key
		}).
		WithColumns(func(keyspace, table string) []string {
			_, columns := sess.TableKey(keyspace, table)
			return columns
		}).
		WithViewBase(viewBases(sess))
}

// viewBases is sess.ViewBase, asked once a name for the life of one call: a
// redaction is checked for every value of every row.
func viewBases(sess *db.Session) func(keyspace, name string) string {
	var mu sync.Mutex
	known := map[[2]string]string{}
	return func(keyspace, name string) string {
		key := [2]string{keyspace, name}
		mu.Lock()
		base, ok := known[key]
		mu.Unlock()
		if ok {
			return base
		}
		base = sess.ViewBase(keyspace, name)
		mu.Lock()
		known[key] = base
		mu.Unlock()
		return base
	}
}

// Describer runs DESCRIBE statements with cqlai's own parser, on a session,
// so describe prints what the shell prints.
//
// It does not go through router.ProcessCommand. That builds the router's one
// meta-command handler on the first command it is given, bound to that
// command's session, for the life of the process. Reached first from here, it
// bound the shell's TRACING, CONSISTENCY and the rest to the MCP server's
// session: in the shell, TRACING ON turned on tracing for the model, not for
// the user. A handler of its own keeps the two apart.
func Describer(sess *db.Session, mgr *session.Manager) func(string) interface{} {
	handler := router.NewMetaCommandHandler(sess, mgr)
	return func(statement string) interface{} {
		return router.AsFailure(router.NewCommandParser(sess, handler, mgr).ParseCommand(statement))
	}
}

// version is the cluster's schema version, or "" with no session. It does
// not connect.
func (c *cluster) version() string {
	c.mu.Lock()
	sess := c.session
	c.mu.Unlock()
	if sess == nil {
		return ""
	}
	v, err := sess.SchemaVersion()
	if err != nil {
		return ""
	}
	return v
}

// close closes the session, if there is one.
func (c *cluster) close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.session != nil {
		c.session.Close()
		c.session, c.schema = nil, nil
	}
}

// invalidate drops dead, if it is still the session, so the next connected()
// reconnects at once. A call that failed on an older session must not close
// the one another call has since built. Unlike close, it clears the failure
// throttle too: the session worked a moment ago, so this is a loss to recover
// from, not a failed attempt to back off from.
func (c *cluster) invalidate(dead *db.Session) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if dead == nil || c.session != dead {
		return
	}
	c.session.Close()
	c.session, c.schema = nil, nil
	c.failed, c.tried = "", time.Time{}
}

// waitForFirstAttempt returns once the first attempt has finished.
func (c *cluster) waitForFirstAttempt(ctx context.Context) {
	for {
		c.mu.Lock()
		done := !c.tried.IsZero() && (c.session != nil || c.failed != "")
		c.mu.Unlock()
		if done || ctx.Err() != nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// fixed is a source with one policy and one cluster: the headless server.
type fixed struct {
	pol  policy.Policy
	link *cluster
}

func (f fixed) Policy() policy.Policy       { return f.pol }
func (f fixed) Env() ai.ToolEnv             { return f.link.env(f.pol) }
func (f fixed) SchemaVersion() string       { return f.link.version() }
func (f fixed) Invalidate(dead *db.Session) { f.link.invalidate(dead) }
