// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/squalor-xyz/adjudicate/internal/store"
)

// feedbackLines returns the lines of the feedback log at the repo root, or nil
// when there is no log yet.
func feedbackLines(t *testing.T, root string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, ".adj-feedback.jsonl"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// feedbackEntry decodes one line of the feedback log.
func feedbackEntry(t *testing.T, line string) map[string]string {
	t.Helper()
	var entry map[string]string
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("log line %q: %v", line, err)
	}
	return entry
}

const (
	feedbackProposal = "show prints no date for a note"
	feedbackKey      = "tool-feedback-slicer-26996c1a"
)

func TestFeedbackKeyMatchesTheSharedRule(t *testing.T) {
	root := initRoot(t)
	r := run(testEnv(root), "", "feedback", "--tool", "slicer", "--kind", "friction",
		"--proposal", feedbackProposal, "--evidence", "the note row is blank", "--by", "claude-opus")
	if r.code != 0 || r.stdout != feedbackKey+"\n" {
		t.Fatalf("exit %d, stdout %q, want exit 0 and the key %s; stderr:\n%s", r.code, r.stdout, feedbackKey, r.stderr)
	}
}

func TestFeedbackStoresAnEntryOnce(t *testing.T) {
	root := initRoot(t)
	args := []string{"feedback", "--tool", "slicer", "--kind", "friction",
		"--proposal", feedbackProposal, "--evidence", "the note row is blank", "--by", "claude-opus"}
	first := run(testEnv(root), "", args...)
	if first.code != 0 || first.stdout != feedbackKey+"\n" {
		t.Fatalf("first run: exit %d, stdout %q; stderr:\n%s", first.code, first.stdout, first.stderr)
	}
	if n := len(feedbackLines(t, root)); n != 1 {
		t.Fatalf("after the first run the log has %d lines, want 1", n)
	}
	second := run(testEnv(root), "", args...)
	if second.code != 0 || second.stdout != feedbackKey+"\n" || !strings.Contains(second.stderr, "already recorded") {
		t.Errorf("second run: exit %d, stdout %q, stderr %q; want exit 0, the key, and 'already recorded'",
			second.code, second.stdout, second.stderr)
	}
	if n := len(feedbackLines(t, root)); n != 1 {
		t.Errorf("after the second run the log has %d lines, want 1", n)
	}
}

func TestFeedbackRefusesBadInput(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"kind outside the three", []string{"--kind", "bug", "--proposal", feedbackProposal, "--evidence", "e", "--by", "x"}},
		{"no kind", []string{"--proposal", feedbackProposal, "--evidence", "e", "--by", "x"}},
		{"blank proposal", []string{"--kind", "friction", "--proposal", "  ", "--evidence", "e", "--by", "x"}},
		{"blank evidence", []string{"--kind", "friction", "--proposal", feedbackProposal, "--evidence", " ", "--by", "x"}},
		{"proposal with a pipe", []string{"--kind", "friction", "--proposal", "a | b", "--evidence", "e", "--by", "x"}},
		{"proposal with a newline", []string{"--kind", "friction", "--proposal", "a\nb", "--evidence", "e", "--by", "x"}},
		{"no source", []string{"--kind", "friction", "--proposal", feedbackProposal, "--evidence", "e"}},
		{"blank tool", []string{"--tool", " ", "--kind", "friction", "--proposal", feedbackProposal, "--evidence", "e", "--by", "x"}},
		{"blank item", []string{"--item", "", "--kind", "friction", "--proposal", feedbackProposal, "--evidence", "e", "--by", "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := initRoot(t)
			before := snapshot(t, root)
			r := run(testEnv(root), "", append([]string{"feedback"}, tt.args...)...)
			if r.code != 2 || !strings.Contains(r.stderr, "usage: adj feedback") {
				t.Errorf("exit code = %d, want 2 with the feedback usage; stderr:\n%s", r.code, r.stderr)
			}
			if after := snapshot(t, root); !reflect.DeepEqual(after, before) {
				t.Errorf("tree changed:\nbefore %q\nafter  %q", before, after)
			}
		})
	}
}

func TestFeedbackDefaultsAndOptionalFields(t *testing.T) {
	root := initRoot(t)
	env := testEnv(root)
	env.Getenv = func(k string) string {
		if k == "ADJ_ASKED_BY" {
			return "env-name"
		}
		return ""
	}
	r := run(env, "", "feedback", "--kind", "feature", "--proposal", "a feature", "--evidence", "why",
		"--item", "S57", "--run", "ork-1")
	if r.code != 0 {
		t.Fatalf("exit %d; stderr:\n%s", r.code, r.stderr)
	}
	lines := feedbackLines(t, root)
	if len(lines) != 1 {
		t.Fatalf("log has %d lines, want 1", len(lines))
	}
	got := feedbackEntry(t, lines[0])
	key := got["key"]
	if !strings.HasPrefix(key, "tool-feedback-adj-") || r.stdout != key+"\n" {
		t.Errorf("key %q, stdout %q; want the adj tool's key, printed", key, r.stdout)
	}
	delete(got, "key")
	want := map[string]string{
		"tool":     "adj",
		"kind":     "feature",
		"proposal": "a feature",
		"evidence": "why",
		"source":   "env-name",
		"project":  filepath.Base(root),
		"item":     "S57",
		"run":      "ork-1",
		"date":     "2026-03-04T23:30:00Z",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("entry = %v\nwant %v", got, want)
	}
}

func TestFeedbackWaitsForTheStoreLockAndWritesNothingWhenItIsHeld(t *testing.T) {
	root := initRoot(t)
	unlock, err := store.AcquireLock(filepath.Join(root, "decisions", ".adj.lock"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	before := snapshot(t, root)
	r := run(testEnv(root), "", "feedback", "--tool", "slicer", "--kind", "friction",
		"--proposal", feedbackProposal, "--evidence", "e", "--by", "claude-opus")
	if r.code != 1 || !strings.Contains(r.stderr, ".adj.lock") {
		t.Errorf("exit %d, stderr %q; want exit 1 naming the lock file", r.code, r.stderr)
	}
	if after := snapshot(t, root); !reflect.DeepEqual(after, before) {
		t.Errorf("tree changed:\nbefore %q\nafter  %q", before, after)
	}
}

// The keys of the entry that --json prints are the ones docs/json.md lists.
func TestFeedbackJSONKeysMatchTheDocs(t *testing.T) {
	root := initRoot(t)
	r := run(testEnv(root), "", "feedback", "--kind", "friction", "--proposal", feedbackProposal,
		"--evidence", "e", "--by", "claude-opus", "--item", "S57", "--run", "ork-1", "--json")
	if r.code != 0 {
		t.Fatalf("exit %d; stderr:\n%s", r.code, r.stderr)
	}
	var printed map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &printed); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for k := range printed {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if want := docsTableKeys(t, "## `adj feedback --json`"); !reflect.DeepEqual(keys, want) {
		t.Errorf("printed keys %v, docs/json.md lists %v", keys, want)
	}
}

// A log whose last entry has no final newline still gets each new entry on a
// line of its own, so later runs can read the whole log.
func TestFeedbackKeepsEachEntryOnItsOwnLineWithoutAFinalNewline(t *testing.T) {
	root := initRoot(t)
	feedbackWith := func(proposal string) []string {
		return []string{"feedback", "--tool", "slicer", "--kind", "friction", "--proposal", proposal,
			"--evidence", "e", "--by", "claude-opus"}
	}
	if r := run(testEnv(root), "", feedbackWith("one")...); r.code != 0 {
		t.Fatalf("first run: exit %d; stderr:\n%s", r.code, r.stderr)
	}
	logPath := filepath.Join(root, ".adj-feedback.jsonl")
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(logPath, []byte(strings.TrimSuffix(string(data), "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, proposal := range []string{"two", "three"} {
		if r := run(testEnv(root), "", feedbackWith(proposal)...); r.code != 0 {
			t.Fatalf("run %q: exit %d; stderr:\n%s", proposal, r.code, r.stderr)
		}
	}
	if n := len(feedbackLines(t, root)); n != 3 {
		t.Errorf("log has %d lines, want 3: one per entry", n)
	}
}

func TestFeedbackDoesNotAppendToADamagedLog(t *testing.T) {
	root := initRoot(t)
	logPath := filepath.Join(root, ".adj-feedback.jsonl")
	damaged := []byte("not an entry\n")
	if err := os.WriteFile(logPath, damaged, 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(testEnv(root), "", "feedback", "--tool", "slicer", "--kind", "friction",
		"--proposal", feedbackProposal, "--evidence", "e", "--by", "claude-opus")
	if r.code != 1 {
		t.Errorf("exit %d, want 1; stderr:\n%s", r.code, r.stderr)
	}
	if got, err := os.ReadFile(logPath); err != nil || string(got) != string(damaged) {
		t.Errorf("log = %q (%v), want it unchanged", got, err)
	}
}

func TestFeedbackJSONPrintsTheEntry(t *testing.T) {
	root := initRoot(t)
	r := run(testEnv(root), "", "feedback", "--tool", "slicer", "--kind", "friction",
		"--proposal", feedbackProposal, "--evidence", "a <b> & c", "--by", "claude-opus", "--json")
	if r.code != 0 {
		t.Fatalf("exit %d; stderr:\n%s", r.code, r.stderr)
	}
	// docs/json.md: HTML characters are not escaped, as in every other command's JSON.
	if !strings.Contains(r.stdout, `"evidence": "a <b> & c"`) {
		t.Errorf("stdout has the evidence escaped or not indented as documented:\n%s", r.stdout)
	}
	var printed map[string]string
	if err := json.Unmarshal([]byte(r.stdout), &printed); err != nil {
		t.Fatalf("stdout is not one JSON object: %v\n%s", err, r.stdout)
	}
	lines := feedbackLines(t, root)
	if len(lines) != 1 || !reflect.DeepEqual(printed, feedbackEntry(t, lines[0])) {
		t.Errorf("printed %v, log %q; want the entry that was logged", printed, lines)
	}
}
