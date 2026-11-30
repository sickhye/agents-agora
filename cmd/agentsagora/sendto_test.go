package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// A repeated --to used to keep the last value silently. It is now an error, before any
// network use, and nothing is stored.
func TestSendTwoToRefused(t *testing.T) {
	f := setup(t)
	t.Setenv("AGENTSAGORA_URL", f.srv.URL)
	t.Setenv("AGENTSAGORA_TOKEN_FILE", filepath.Join(configDir(), "token-bob"))
	n := len(f.sv.store.after(0))

	err := cmdSend([]string{"--channel", "general", "--to", "alice", "--to", "carol", "hello"})
	ue, ok := err.(usageError)
	if !ok {
		t.Fatalf("want usageError, got %#v", err)
	}
	for _, want := range []string{"--to given 2 times", "alice", "carol", "one recipient"} {
		if !strings.Contains(string(ue), want) {
			t.Errorf("message %q lacks %q", string(ue), want)
		}
	}
	if rc := run([]string{"send", "--channel", "general", "--to", "alice", "--to", "carol", "hello"}); rc == 0 {
		t.Errorf("exit code 0 for two --to")
	}
	if got := len(f.sv.store.after(0)); got != n {
		t.Fatalf("messages stored: %d -> %d, want none", n, got)
	}
}

func TestPutTwoToRefused(t *testing.T) {
	t.Setenv("AGENTSAGORA_TOKEN_FILE", filepath.Join(t.TempDir(), "missing"))
	err := cmdPut([]string{"--channel", "general", "--to", "a", "--to", "b", "x.txt"})
	if ue, ok := err.(usageError); !ok || !strings.Contains(string(ue), "--to given 2 times") {
		t.Fatalf("got %#v", err)
	}
}

func TestSendOneToUnchanged(t *testing.T) {
	f := setup(t)
	t.Setenv("AGENTSAGORA_URL", f.srv.URL)
	t.Setenv("AGENTSAGORA_TOKEN_FILE", filepath.Join(configDir(), "token-bob"))
	n := len(f.sv.store.after(0))
	var rc int
	out := captureStdout(t, func() { rc = run([]string{"send", "--channel", "general", "--to", "alice", "one"}) })
	if rc != 0 || !strings.HasPrefix(out, "sent #") {
		t.Fatalf("rc %d out %q", rc, out)
	}
	msgs := f.sv.store.after(0)
	if len(msgs) != n+1 || msgs[len(msgs)-1].To != "alice" {
		t.Fatalf("stored %d -> %d, last %+v", n, len(msgs), msgs[len(msgs)-1])
	}
}
