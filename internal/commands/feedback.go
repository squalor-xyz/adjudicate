// SPDX-License-Identifier: GPL-3.0-or-later

package commands

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/squalor-xyz/adjudicate/internal/store"
)

// FeedbackFile is the log adj feedback appends to, at the repo root. It is a
// local file that is not tracked, as slicer's log is; adj writes no .gitignore.
const FeedbackFile = ".adj-feedback.jsonl"

// FeedbackTool is the tool a feedback entry names when --tool is not given.
const FeedbackTool = "adj"

// feedbackKinds are the kinds of the shared tool feedback entry (ork ai
// feedback, ork S722).
var feedbackKinds = []string{"friction", "feature", "deterministic-check"}

// feedbackLockTimeout is how long feedback waits for another writer of the
// store lock, as Create does.
const feedbackLockTimeout = 5 * time.Second

// FeedbackInput is the raw input of adj feedback. An empty Tool, Project, Item
// or Run is not given: Tool is FeedbackTool and Project the repo root's
// directory name. Source is the --by value, or ADJ_ASKED_BY when the CLI
// falls back to it.
type FeedbackInput struct {
	Kind     string
	Proposal string
	Evidence string
	Tool     string
	Source   string
	Project  string
	Item     string
	Run      string
}

// FeedbackEntry is one line of the feedback log: the shared tool feedback entry
// (ork ai feedback). Item and Run are left out of the line when empty.
type FeedbackEntry struct {
	Tool     string `json:"tool"`
	Kind     string `json:"kind"`
	Proposal string `json:"proposal"`
	Evidence string `json:"evidence"`
	Source   string `json:"source"`
	Project  string `json:"project"`
	Item     string `json:"item,omitempty"`
	Run      string `json:"run,omitempty"`
	Date     string `json:"date"`
	Key      string `json:"key"`
}

// toolName is the tool the entry names: FeedbackTool when none is given.
func (in FeedbackInput) toolName() string {
	if in.Tool == "" {
		return FeedbackTool
	}
	return in.Tool
}

// Check reports a *UsageError if the input cannot make an entry. Feedback runs
// it too; the CLI runs it first so bad arguments are reported before the repo
// is looked for.
func (in FeedbackInput) Check() error {
	if !slices.Contains(feedbackKinds, in.Kind) {
		return usagef("--kind %q: want one of %s", in.Kind, strings.Join(feedbackKinds, ", "))
	}
	if strings.TrimSpace(in.Proposal) == "" {
		return usagef("--proposal must not be blank")
	}
	if strings.ContainsAny(in.Proposal, "|\r\n") {
		return usagef("--proposal must be one line with no pipe")
	}
	if strings.TrimSpace(in.Evidence) == "" {
		return usagef("--evidence must not be blank")
	}
	if strings.TrimSpace(in.Source) == "" {
		return usagef("no source: give --by NAME or set ADJ_ASKED_BY")
	}
	if feedbackSlug(in.toolName()) == "" {
		return usagef("--tool %q has no letter or digit", in.toolName())
	}
	return nil
}

// feedbackSlug is the lower-case ASCII letters and digits of s, each run of
// other characters as one "-" (the slug of a tool name in its key).
func feedbackSlug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
			continue
		}
		dash = true
	}
	return b.String()
}

// FeedbackKey returns the key of the entry for tool, kind and proposal (ork
// S722): tool-feedback-SLUG-HASH, where SLUG is the slug of the tool and HASH
// the first 8 hex digits of the SHA-256 of the slug, the kind and the
// lower-case proposal, joined by NUL.
func FeedbackKey(tool, kind, proposal string) string {
	slug := feedbackSlug(tool)
	sum := sha256.Sum256([]byte(slug + "\x00" + kind + "\x00" + strings.ToLower(strings.TrimSpace(proposal))))
	return "tool-feedback-" + slug + "-" + hex.EncodeToString(sum[:])[:8]
}

// Feedback appends the entry for in to the feedback log at root, dated now,
// unless an entry with the same key is already there. It returns the entry
// and whether it was added; when it was not, the entry is the stored one. The
// log is read and appended under the store's lock, so two runs cannot both add
// one key. Bad input is a *UsageError and writes nothing.
func Feedback(root string, in FeedbackInput, now time.Time) (FeedbackEntry, bool, error) {
	if err := in.Check(); err != nil {
		return FeedbackEntry{}, false, err
	}
	if in.Project == "" {
		abs, err := filepath.Abs(root)
		if err != nil {
			return FeedbackEntry{}, false, err
		}
		in.Project = filepath.Base(abs)
	}
	st, err := store.Open(root)
	if err != nil {
		return FeedbackEntry{}, false, err
	}
	// The lock is the store's ID lock: it lives in the store directory, which
	// Create makes too. The name is store's lockName.
	if err := os.MkdirAll(st.Dir(), 0o755); err != nil {
		return FeedbackEntry{}, false, err
	}
	unlock, err := store.AcquireLock(filepath.Join(st.Dir(), ".adj.lock"), feedbackLockTimeout)
	if err != nil {
		return FeedbackEntry{}, false, err
	}
	defer unlock()

	path := filepath.Join(root, FeedbackFile)
	entry := FeedbackEntry{
		Tool:     in.toolName(),
		Kind:     in.Kind,
		Proposal: in.Proposal,
		Evidence: in.Evidence,
		Source:   in.Source,
		Project:  in.Project,
		Item:     in.Item,
		Run:      in.Run,
		Date:     now.UTC().Format(time.RFC3339),
		Key:      FeedbackKey(in.toolName(), in.Kind, in.Proposal),
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return FeedbackEntry{}, false, err
	}
	stored, found, err := findFeedback(data, entry.Key)
	if err != nil {
		return FeedbackEntry{}, false, err
	}
	if found {
		return stored, false, nil
	}
	var line bytes.Buffer
	if len(data) > 0 && data[len(data)-1] != '\n' {
		// A last entry with no newline (a hand edit) must not share a line
		// with the new one.
		line.WriteByte('\n')
	}
	enc := json.NewEncoder(&line)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(entry); err != nil {
		return FeedbackEntry{}, false, err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return FeedbackEntry{}, false, err
	}
	if _, err := f.Write(line.Bytes()); err != nil {
		f.Close()
		return FeedbackEntry{}, false, err
	}
	if err := f.Close(); err != nil {
		return FeedbackEntry{}, false, err
	}
	return entry, true, nil
}

// findFeedback returns the entry of the log data with the key, if there is one.
// An empty log holds no entry. A line that is not an entry is an error, so a
// damaged log is not appended to.
func findFeedback(data []byte, key string) (FeedbackEntry, bool, error) {
	for i, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		var entry FeedbackEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return FeedbackEntry{}, false, fmt.Errorf("%s line %d: %w", FeedbackFile, i+1, err)
		}
		if entry.Key == key {
			return entry, true, nil
		}
	}
	return FeedbackEntry{}, false, nil
}
