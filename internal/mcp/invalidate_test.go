package mcp

import (
	"testing"

	"github.com/axonops/cqlai/internal/db"
)

// A call that failed on an older session must not drop the one in use now.
func TestInvalidateKeepsANewerSession(t *testing.T) {
	current, stale := &db.Session{}, &db.Session{}
	c := &cluster{session: current, failed: "x"}

	c.invalidate(stale)
	c.invalidate(nil)

	if c.session != current {
		t.Fatal("invalidate dropped a session it was not given")
	}
	if c.failed != "x" {
		t.Fatal("invalidate cleared the throttle for a session it did not drop")
	}
}
