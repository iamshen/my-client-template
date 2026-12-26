package core

import "testing"

func TestLifecycle(t *testing.T) {
	e := New()
	ch, cancel := e.Events.Subscribe()
	defer cancel()
	e.Reset()
	e.Reset()
	select {
	case v := <-ch:
		if v.Reason != "reset" || v.Revision != 2 {
			t.Fatal(v)
		}
	default:
		t.Fatal("missing event")
	}
	e.Close()
	e.Reset()
	e.Close()
	cancel()
	cancel()
	if v := <-ch; v.Status != Stopped || v.Revision != 3 || v.Snapshot != e.Snapshot() {
		t.Fatal(v)
	}
	if _, ok := <-ch; ok {
		t.Fatal("open")
	}
}
