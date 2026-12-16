package handler

import "testing"

func TestShutdownExitStopIsIdempotent(t *testing.T) {
	tx := newTestContext()
	tx.setup(t)
	defer tx.tearDown()

	if err := tx.conn.Call(tx.ctx, "shutdown", nil, nil); err != nil {
		t.Fatal("conn.Call shutdown:", err)
	}
	if err := tx.conn.Call(tx.ctx, "exit", nil, nil); err != nil {
		t.Fatal("conn.Call exit:", err)
	}

	// Process cleanup calls Server.Stop again after the exit notification.
	if err := tx.server.Stop(); err != nil {
		t.Fatal("server.Stop:", err)
	}
}
