// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/squalor-xyz/adjudicate/internal/commands"
)

const feedbackUsage = `usage: adj feedback --kind KIND --proposal TEXT --evidence TEXT [flags]

Record friction with adj, or a feature it lacks, in the shared tool feedback
format (ork ai feedback). Prints the entry's key. The entry is appended to
.adj-feedback.jsonl at the repo root, a local log: add it to .gitignore.
If the log already has an entry with the same key, nothing is added; the key
is still printed, and stderr says it was already recorded.

  --kind KIND         friction, feature or deterministic-check
  --proposal TEXT     the change proposed: one line, no pipe
  --evidence TEXT     what showed the need
  --tool TOOL         the tool the feedback is about; default: adj
  --by NAME           who reports it; default: $ADJ_ASKED_BY
  --project NAME      default: the name of the repo root's directory
  --item ID           the slice or item it came from, as typed
  --run RUN           the run it came from, as typed
  --json              print the entry object instead of its key
  --root DIR          the repo root; default: found from the working
                      directory upwards (the nearest .adjudicate.json)
`

func (c *invocation) runFeedback(args []string) int {
	fs, root := newFlagSet("feedback")
	kind := fs.String("kind", "", "")
	proposal := fs.String("proposal", "", "")
	evidence := fs.String("evidence", "", "")
	tool := fs.String("tool", "", "")
	by := fs.String("by", "", "")
	project := fs.String("project", "", "")
	item := fs.String("item", "", "")
	run := fs.String("run", "", "")
	asJSON := fs.Bool("json", false, "")

	pos, code, done := c.parse("feedback", feedbackUsage, fs, args)
	if done {
		return code
	}
	if len(pos) > 0 {
		return c.usageError("feedback", feedbackUsage, fmt.Errorf("feedback takes no arguments, got %q", pos[0]))
	}
	for _, f := range []struct{ name, value string }{
		{"tool", *tool}, {"by", *by}, {"project", *project}, {"item", *item}, {"run", *run},
	} {
		if fsSet(fs, f.name) && strings.TrimSpace(f.value) == "" {
			return c.usageError("feedback", feedbackUsage, fmt.Errorf("--%s must not be blank", f.name))
		}
	}
	source := *by
	if source == "" {
		source = c.env.Getenv("ADJ_ASKED_BY")
	}
	in := commands.FeedbackInput{
		Kind:     *kind,
		Proposal: *proposal,
		Evidence: *evidence,
		Tool:     *tool,
		Source:   source,
		Project:  *project,
		Item:     *item,
		Run:      *run,
	}
	if err := in.Check(); err != nil {
		return c.commandError("feedback", feedbackUsage, err)
	}
	dir, err := c.rootFor(*root, false)
	if err != nil {
		return c.rootError("feedback", err)
	}
	entry, added, err := commands.Feedback(dir, in, c.env.Now())
	if err != nil {
		return c.commandError("feedback", feedbackUsage, err)
	}
	if !added {
		fmt.Fprintf(c.stderr, "adj feedback: %s is already recorded; nothing added\n", entry.Key)
	}
	if *asJSON {
		// As every other command's JSON (render.encodeJSON): two-space indent,
		// HTML characters unescaped.
		enc := json.NewEncoder(c.stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(entry); err != nil {
			return c.fail("feedback", err)
		}
		return exitOK
	}
	fmt.Fprintf(c.stdout, "%s\n", entry.Key)
	return exitOK
}
