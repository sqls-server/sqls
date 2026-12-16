package database

import "testing"

func TestWorkerStopIsIdempotent(t *testing.T) {
	w := NewWorker()
	w.Start()

	w.Stop()
	w.Stop()
}
