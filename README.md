<img src="assets/adjudicate-512.png" alt="" width="96">

# adjudicate

adjudicate (CLI `adj`) is a plain-text decision log for owner and agent work.
An agent asks a question with options and a recommendation, the owner decides
in batches, and every later agent reads the decisions instead of asking again.

- One Markdown file per record in a `decisions/` directory, with a JSON
  frontmatter block, so records diff, merge and review in a pull request.
- Sequential IDs; a record is `open`, `decided`, `rejected`, `withdrawn` or
  `superseded`, and keeps its history.
- No server, no database, no network, no LLM calls. Go standard library only.

This is version 1.0.0. [CHANGELOG.md](CHANGELOG.md) lists what each release
changed; [PROJECT.md](PROJECT.md) says what adjudicate is for and what it does.

## Install

From 0.2.0, each release on GitHub
(<https://github.com/squalor-xyz/adjudicate/releases>) has eight archives (six
tar.gz and two zip): linux, darwin (macOS) and freebsd, each on amd64 and
arm64, named `adj_VERSION_OS_ARCH.tar.gz`, and windows on amd64 and arm64,
named `adj_VERSION_windows_ARCH.zip`, and a `SHA256SUMS` file that lists all
of them. Each archive holds `adj` (`adj.exe` on Windows), `LICENSE`, `NOTICE`,
`README.md` and `CHANGELOG.md`. For 1.0.0 on an Apple silicon Mac:

```sh
curl -LO https://github.com/squalor-xyz/adjudicate/releases/download/v1.0.0/adj_1.0.0_darwin_arm64.tar.gz
curl -LO https://github.com/squalor-xyz/adjudicate/releases/download/v1.0.0/SHA256SUMS
shasum -a 256 --check --ignore-missing SHA256SUMS   # Linux: sha256sum --check --ignore-missing SHA256SUMS
tar -xzf adj_1.0.0_darwin_arm64.tar.gz
mkdir -p ~/.local/bin
install -m 0755 adj_1.0.0_darwin_arm64/adj ~/.local/bin/adj   # or any directory on your PATH
adj version                                                   # v1.0.0
```

On Windows (the zips come with the releases after 0.1.0), in PowerShell, for
amd64; the output of `Get-FileHash` must match the line for the zip in
`SHA256SUMS` (compare ignoring case: `Get-FileHash` prints uppercase hex,
`SHA256SUMS` has lowercase):

```powershell
curl.exe -LO https://github.com/squalor-xyz/adjudicate/releases/download/vVERSION/adj_VERSION_windows_amd64.zip
curl.exe -LO https://github.com/squalor-xyz/adjudicate/releases/download/vVERSION/SHA256SUMS
Get-FileHash -Algorithm SHA256 adj_VERSION_windows_amd64.zip
Select-String windows_amd64 SHA256SUMS
Expand-Archive adj_VERSION_windows_amd64.zip -DestinationPath .
# put adj_VERSION_windows_amd64\adj.exe in a directory on your PATH
```

With Go (the version in `go.mod`, 1.27.2, or later) you can install from the
module instead; `adj version` then prints the module version, `v1.0.0`:

```sh
go install github.com/squalor-xyz/adjudicate/cmd/adj@v1.0.0
```

`go install` puts `adj` in `$(go env GOPATH)/bin`. To build from a checkout,
see below.

## Build from source

You need Go (the version in `go.mod`). From the repo root, source the in-repo
cache setup first. It points Go's build, module and test caches, `GOPATH` and
temp files at `.cache/` in the checkout (`GOCACHE`, `GOMODCACHE`, `GOPATH`,
`GOTMPDIR`, `TMPDIR`) and keeps Go off the network; use bash or zsh:

```sh
. scripts/env.sh
go build -o .cache/bin/adj ./cmd/adj
```

Put `.cache/bin` on your `PATH`, or run `.cache/bin/adj`. To run the tests and
checks:

```sh
go test ./...
go vet ./...
gofmt -l cmd internal    # prints nothing
```

`go test ./...` includes a round-trip test that builds the binary and walks
the whole life of a decision (`cmd/adj/roundtrip_test.go`).

`adj version` and `adj --version` print one line. A release build sets the
version with the linker, as the release workflow does:

```sh
go build -ldflags "-X github.com/squalor-xyz/adjudicate/internal/cli.versionOverride=v1.0.0" -o .cache/bin/adj ./cmd/adj
```

Without that, `adj` prints the main module version that Go records in the
binary. With the Go toolchain this repo uses (1.27.2), a plain `go build` inside
a git checkout records a pseudo-version made from the commit time and revision,
such as `v0.0.0-20261017153413-4d1d8a898308+dirty`, and
`go build -buildvcs=false` records none, so `adj` prints `(devel)`. If the
version is `(devel)` or empty, `adj` adds the VCS revision when the build
information has one.

## Quick start

```sh
adj init                                    # in the repo root
adj ask "Which cache?" --option "mem:In memory" --option "redis:Use Redis" \
    --recommend redis --reasoning "Hosts share it" --key storage.cache
adj inbox                                   # the owner reads the open questions
adj decide 1 redis --why "Several hosts share it" --by jon
adj context                                 # agents read the decisions in force
adj check storage.cache                     # has this been decided?
```

Commands find the repo root from the working directory upwards (the nearest
`.adjudicate.json`). `--root DIR` names it instead, either before the command
(`adj --root DIR list`) or after it (`adj list --root DIR`). Giving it both
before and after the command, or twice before it, is a usage error (exit 2);
twice after the command still takes the last. Before the command `adj` takes
`--root DIR`; `--help` and `-h` print the main usage, and `adj --version` as the
first argument prints the version. Any other flag there is a usage error.
`adj COMMAND --help` prints a command's flags.

## Using it in a repo

Set up the store once, in the root of the repo whose decisions it keeps, and
tell its agents about it:

```sh
adj init                  # writes .adjudicate.json and creates decisions/
adj ai >> AGENTS.md       # the agent instructions; or paste them into CLAUDE.md
adj ai skill --install    # optional: the longer agent skill, for Claude Code and others
git add .adjudicate.json decisions AGENTS.md
```

Commit `.adjudicate.json` and `decisions/`: the records are plain Markdown
files that diff, merge and review like code. `adj ask` takes IDs under a lock
file, `decisions/.adj.lock`; add it to `.gitignore` if you do not want it in
git (`adj` writes no `.gitignore`). It also keeps IDs clear of the other git
worktrees of the repository (see `adj ask` below). `adj feedback` appends to
`.adj-feedback.jsonl` at the repo root, a local log that is not meant for git:
add it to `.gitignore` too.

Agents work from the snippet that `adj ai` printed. Before they ask, they run
`adj check QUERY`; they read the decisions in force with `adj context`, and ask
with `adj ask`. Set `ADJ_ASKED_BY` to name the asker. Agents never decide.

The snippet is 1800 bytes at most. The skill is the long form: when to check
and ask, how to word a question, which flags narrow a read, and what is the
owner's alone. Agent tools that read skill folders pick it up from
`.claude/skills/adj/`, `.agents/skills/adj/` or `.grok/skills/adj/`; run
`adj ai skill --install` again after an upgrade (see `adj ai skill`).

The owner clears the inbox in batches:

```sh
export ADJ_DECIDED_BY="Your Name"   # or pass --by on each command
adj inbox                           # the open questions, oldest first
adj decide 3 redis --why "Several hosts share it"
adj decide 4 --text "Neither; use files" --why "No server to run"
adj reject 5 --why "Out of scope"
adj supersede 2 --by 6              # 6 replaces decision 2
adj narrow 3 --by 7 --scope "only for structured questions"   # 7 changes part of 3
adj amend 6 --rationale "Clearer reasons"
```

Run `adj lint` in CI, so a merge that leaves two records with one ID, a broken
record or a dangling link fails the build (`adj renumber` fixes duplicate IDs).
In GitHub Actions:

```yaml
- uses: actions/setup-go@v5
  with:
    go-version: stable
- run: go install github.com/squalor-xyz/adjudicate/cmd/adj@v1.0.0
- run: adj lint
```

## Linking to slicer

Use refs to link a question to a slicer slice, then retrieve its records:

```sh
adj ask "Which cache?" --ref S20 --recommend-text "Use files"
adj list --ref S20 --json
adj context --ref S20
```

`list` includes every status; `context` includes only decisions in force.
Repeat `--ref` to require every reference, for example `--ref S20 --ref C12`.
Matching is exact and case-sensitive: `S20` does not match `S200` or `s20`.
Neither tool depends on the other; refs are opaque strings.

## Exit codes

For every command: 0 success; 1 a failed operation or failed check (no repo,
unknown ID, record in the wrong status); 2 a usage error. Two commands are
special: `adj check` exits 0 for every completed search, including `closed` and
`not found`, so a script reads the result from the output; `adj lint` exits 1
when it finds an error and 0 when it finds none or only warnings.

With `--json` (or `context --format json`) a failure also prints a JSON error
object on stdout; the exit code and the text on stderr do not change. See
"Output for scripts".

## Commands

### `adj init [--root DIR]`

Writes `.adjudicate.json` (`{"store": "decisions"}`) if it is missing and
creates the store directory. It acts on DIR or the working directory, never on
a parent, and DIR must already exist. Running it again changes nothing.

### `adj ask TITLE [flags]`

Records an open question and prints its ID. Flags may come before or after
TITLE.

```
--option LABEL:SUMMARY    an answer on offer; repeat for each option
--tradeoffs LABEL:TEXT    the trade-offs of the option LABEL; once per option
--recommend LABEL         the option you recommend
--recommend-text TEXT     a recommendation that is not one of the options
                          (instead of --recommend)
--reasoning TEXT          why you recommend it (needs --recommend or
                          --recommend-text)
--key KEY                 the decision key, such as storage.engine
--tag TAG                 a tag; repeat for several
--ref REF                 a reference; repeat for several (opaque, kept in order)
--context TEXT            why the question is asked
--stdin                   read the context from standard input instead
--by NAME                 who asks; default: $ADJ_ASKED_BY, else left blank
--root DIR                the repo root
```

The ID is one past the highest ID in the store, and also above the highest ID
in the store of every other worktree of the same git repository (see
`git worktree list`), so branches checked out side by side in one clone do not
take the same ID. `adj` finds them by running `git`; without git on `PATH`, in
a directory that is not the top level of its worktree, or when git fails, only
the store itself counts, as before. A worktree whose store cannot be read is
skipped without a message. This covers worktrees of one repository on one
machine: separate clones and other machines still collide, as do two asks run
at the same moment in two worktrees (`adj lint` reports the collision and
`adj renumber` fixes it).

### `adj decide ID OPTION --why TEXT [flags]`

Answers an open question: OPTION must be one of the record's option labels. To
give a free-text answer instead, use `adj decide ID --text TEXT --why TEXT`.
The record becomes `decided`. Prints its ID. Only the owner decides; this is a
convention, not enforced.

```
--by NAME              who decided; default: $ADJ_DECIDED_BY, else blank
--decided-at DATE      the date the decision took effect, YYYY-MM-DD;
                       default: today
--recorded-by NAME     who entered the answer, when that is not who decided
--via TEXT             how the owner gave it, for example
                       "interactive question, session ID"
```

`--decided-at` records a decision made earlier: `decided_at` is DATE, while
the history entry keeps the day you ran the command and notes
`backdated to DATE`. A date that is not a valid `YYYY-MM-DD` date, or that is
after today, is a usage error (exit 2). A date before the question was created
is allowed.

`--recorded-by` and `--via` keep the record honest when an agent enters an
answer that the owner gave elsewhere, for example an option the owner picked
in an interactive question: `--by` names the owner, `--recorded-by` the agent
that wrote it down, and `--via` how the owner answered. Both are optional free
text, stored as typed in `recorded_by` and `via` beside `decided_by`, and shown
by `adj show` and in the JSON of `show`, `list` and `inbox`. A flag that is
given but blank is a usage error (exit 2). Left out, the record is exactly what
it was before. `adj reject` and `adj withdraw` take both flags too. Like
`decided_by` they are attribution, not authentication, and no environment
variable sets them. `adj amend`, `adj supersede`, `adj narrow`, `adj renumber`
and `adj inbox -i` leave them as they are.

### `adj reject ID --why TEXT` and `adj withdraw ID --why TEXT`

Close an open question without an answer. `reject` records that the question
will not be answered; `withdraw` records that the asker no longer needs an
answer. Both print the ID and take `--by NAME` (default `$ADJ_DECIDED_BY`),
`--recorded-by NAME` and `--via TEXT` (as for `adj decide`).

### `adj supersede OLD --by NEW`

Replaces a decided record with another decided one. OLD becomes `superseded`
and points to NEW; NEW lists OLD in `supersedes`. OLD stays readable with
`adj show` and leaves `adj context`. Prints OLD's ID.

### `adj narrow OLD --by NEW --scope TEXT`

Owner-only. For a decision that another decision changes only in part: `adj
supersede` would take the whole of OLD out of `adj context`, and with it the
parts NEW leaves alone. OLD and NEW must both be `decided`. OLD stays `decided`
and in force; it gets a `narrowed_by` link to NEW with the scope, NEW gets a
`narrows` link to OLD, and each gets one `narrow` history entry (`by NEW: SCOPE`
and `narrows OLD`). `--scope` is one line that is not blank, kept as typed. `adj
show` prints `Narrowed by: NEW (SCOPE)` and `Narrows: OLD`, and `adj context`
prints the same lines under OLD's and NEW's decisions, so a reader sees what
still holds and where NEW applies instead. One record may be narrowed by several
records, and one may narrow several. The same pair can be linked once: a second
`adj narrow` of a pair that links on both sides exits 1. If a failed write left
only OLD linked (`adj lint` reports `narrow-asymmetric`), running the same
command again writes only NEW, keeps OLD's scope and exits 0. A usage error (no
`--by` or `--scope`, a blank scope or one on several lines, OLD equal to NEW)
exits 2; an unknown ID, or a record that is not `decided` (OLD's status is
checked first), exits 1, and nothing is written. Like `adj supersede`, the files
are written OLD first and put back if NEW cannot be written. Prints OLD's ID.
`adj lint` checks the links (`narrow-state`, `narrow-asymmetric`,
`narrow-superseded`), and a full `adj supersede` of a narrowed record still
works.

### `adj amend ID [flags]`

Corrects the text of a record of any status and prints its ID. Give at least
one flag; several may change several fields in one call.

```
--title TEXT              the new title (one line)
--context TEXT            the new context
--stdin                   read the context from standard input instead
--summary LABEL:TEXT      the new summary of the option LABEL; once per option
--tradeoffs LABEL:TEXT    the new trade-offs of the option LABEL; once per option
--rationale TEXT          the new rationale (an open record has none)
--root DIR                the repo root
```

Only text changes: never the status, decision, who decided or asked, dates,
links, key, tags, an option's label or the recommendation. An empty TEXT in
`--summary` or `--tradeoffs` clears that text. Each call appends one `amend`
entry to the history that keeps the old text of every field it changed, and
`adj show` prints it. If nothing would change, it fails and writes nothing.
Changing the title does not rename the record file: the file name keeps the
slug of the title the question was asked with, so it can drift from the title.

Agents amend only the title, context and option texts of an `open` record; only
the owner amends a decided record, its rationale included. This is guidance
(`adj ai` says so), not enforced.

### `adj show ID [--json]`

Prints one record: its fields and history. With `--json` it prints the record
as a JSON object.
If the ID is missing locally but exists in a sibling Git worktree, the error
names that worktree and its branch so it can be merged. Detached worktrees are
identified as such; branches without a checked-out worktree are not searched.

### `adj list [flags]`

Lists records in ID order, one line each (ID, status, title).

```
--status S   only records with status S: open, decided, rejected, withdrawn
             or superseded
--tag T      only records with tag T; repeat to require several tags
--ref REF    only records with this exact ref; repeat to require every ref
--key K      only records whose key is K exactly
--json       print {"records": [...]}
```

Every filter given must match. Refs are case-sensitive and matched as typed,
including surrounding whitespace; a blank `--ref` exits 2 before store access.
No match is not an error.

### `adj inbox`

```text
adj inbox [--ref REF]... [--json] [--root DIR]
adj inbox --all [--ref REF]... [--json]
adj inbox -i [--ref REF]... [--by NAME] [--root DIR]
```

Lists the open questions, oldest first, each with its references, options and
recommendation. An empty inbox prints nothing.

`--ref REF` keeps only the questions that carry that ref; repeat it to require
every ref. Refs are matched as `adj list` matches them: exactly,
case-sensitively and as typed, including surrounding whitespace, so `--ref S11`
does not find a question with `S110`. A blank `--ref` exits 2 before the store
is looked for. So `adj inbox --ref S116` shows the open questions that a slice
linked with `adj ask --ref S116`, with their options and recommendation. With
`--all` the filter applies in each repo and a repo with no match keeps its
header; with `-i` the walk and its summary cover only the matching questions.
Without `--ref`, output is unchanged.

With `--all`, read the user repo list managed by `adj repos` and show each
repo's open questions under its absolute path, in config insertion order.
Records remain oldest first within each repo. Successful empty repos keep their
header; an empty or missing user config prints nothing. A missing repo, missing
`.adjudicate.json`, or unreadable store produces a warning on stderr naming that
repo; the others are still printed, and the command exits 1. `--all --json`
prints `{"repos": [{"root": "...", "records": [...]}], "errors": []}` (see
`docs/json.md`); per-repo errors appear in JSON as well as stderr. The arrays
are always arrays, including when empty. `--all` with `--root` exits 2; no
current repo is needed. Without `--all`, output is unchanged.

With `-i`, the owner walks through this repo's open questions in the same
oldest-first order. Each question shows the usual inbox block, then prompts:

```text
Action [d=option, t=text, r=reject, w=withdraw, s=skip, q=quit, ?=help]:
```

`d` asks for an option label; a blank label returns to the action prompt.
If the record has no options, `d` reports an error pointing to `t` and returns
to the action prompt without asking for a label. `t` asks for free-text decision
text. `r` rejects,
`w` withdraws, `s` skips and `q` quits; `?` prints help. Each write asks for a
non-blank rationale. Unknown labels and blank text or rationale re-prompt the
same field. Decision text and rationale keep their surrounding whitespace;
option labels are trimmed, as with `adj decide`. `--by NAME` sets the owner,
falling back to `$ADJ_DECIDED_BY` when empty or absent. Writes use the same
validation, dates and history as `decide`, `reject` and `withdraw`.

Quit or EOF stops without writing an incomplete answer, including a last line
without a newline. A nonempty walk ends with `N decided, N rejected, N
withdrawn, N skipped, N failed`, counting only completed actions; unvisited
questions stay open. A failed write reports its error on stderr and advances to
the next question; any failed write makes the final exit code 1. An input read
error also exits 1. An empty inbox prints nothing and exits 0. `-i` with
`--json`, `--all` or an argument exits 2, as does `--by` without `-i`. This mode
is owner-only; agents must not run it. It uses ordinary stdin lines, without
terminal raw mode.

### `adj check QUERY [--json]`

Asks whether QUERY has been decided, so an agent checks before it asks. QUERY is
one substring, matched ignoring case against a record's title, key, tags,
references and decision text; quote a query that has spaces. Matching records
show their references in text output. The first line of the output is the
result:

```
decided     a decided record matches
open        no decided record matches, but an open question does
closed      only rejected, withdrawn or superseded records match
not found   nothing matches
```

Then one line per matching record, with the decision and its rationale. A
superseded match leads to the decided record that replaced it.

### `adj context [flags]`

Prints the decided records as compact context for an agent: per decision its
ID, title, key, the decision and the first line of the rationale. Open,
rejected, withdrawn and superseded records are left out. A decision that
another one narrows (`adj narrow`) stays, with a `Narrowed by: ID (scope)` line
for each such decision; one that narrows others has a `Narrows: ID` line.

```
--tag T          only records with tag T; repeat to require several tags
--ref REF        only records with this exact ref; repeat to require every ref
--key-prefix P   only records whose key starts with P
--format F       md (the default) or json
--max-bytes N    keep the newest decisions that fit in N bytes
```

Every filter given must match. Refs are case-sensitive and matched as typed,
including surrounding whitespace; a blank `--ref` exits 2 before store access.
The same store gives the same bytes. With `--max-bytes N` (N at least 1) the
output is at most N bytes, the omitted line included: the newest decisions
(`decided_at`, latest first, then the higher ID) that fit are kept and still
printed in ID order, the filters are applied first, and the Markdown ends with a
blank line and `N decisions omitted` (`1 decision omitted` for one). With
`--format json` the object gains `omitted`, the number left out, `0` included;
without `--max-bytes` that key is never there. If no decision fits, only the
omitted line is printed (JSON: `"decisions": []`); if not even that fits in N
bytes, the exit code is 1 and nothing else is printed (with `--format json`, the
error object under "Output for scripts"). A bad N exits 2.

### `adj lint [--json]`

Checks the store for integrity problems and prints one line per finding
(`FILE: record ID: SEVERITY: CHECK: MESSAGE`), then a count. A clean store
prints nothing. The checks are `parse`, `fields`, `id-mismatch`,
`duplicate-id`, `renumber-leftover`, `dangling-link`, `supersede-state`,
`supersede-cycle`, `narrow-state`, `narrow-asymmetric`, `narrow-superseded`,
`key-conflict`, `decided-by`, `unknown-event`,
`unknown-history-key`, `unknown-record-key`, `unknown-was-key` and
`contract-pin` (`narrow-superseded` and the last five are warnings). A history
entry with an event or a key that this version does not know, a key at the top
level of a record, or a key inside the old text of an `amend` entry, as a newer
version may write, is read and kept when the record is rewritten; lint only
warns. `contract-pin` is about `.adjudicate.json`,
not a record (its line has no `record ID:` part): the repo pins a JSON contract
version other than the one this adj speaks (see `adj contract`). Exit 1 if
there is an error, else 0.

### `adj renumber [--keep-links]`

Owner-only. Resolves record files that share an ID, which merged branches and
clones can produce (`adj lint` reports them as `duplicate-id`). The record
created first keeps the ID; each other one is written to a new file with the
next free ID (above the other git worktrees' IDs too, as for `adj ask`), and
its old file is removed. Links to a shared ID cannot be told
apart, so renumber stops until you check them and pass `--keep-links`. See
`adj renumber --help`.

### `adj import-adr DIR [flags]`

Owner-only. Creates one record for each ADR in the folder DIR, so a team that
keeps ADRs can start with its history. It reads the layout adr-tools writes
(Michael Nygard's template: `# 7. Title`, `Date: 2020-05-01`, then `## Status`,
`## Context`, `## Decision` and `## Consequences`) and MADR (optional YAML front
matter or a `Status:` line, then `## Context and Problem Statement`,
`## Considered Options` and `## Decision Outcome`). Only files directly in DIR
whose names start with a number (`0007-use-postgres.md`,
`adr-0007-use-postgres.md`) are read, and they are never changed. DIR must be
inside the repo.

```sh
adj import-adr docs/adr --by "the team" --tag adr
```

The first word of the status gives the record's status: `accepted` is
`decided`, `proposed` is `open`, `rejected` is `rejected`, `deprecated` is
`withdrawn`, and `superseded` (`Superseded by [4. Title](0004-title.md)` or
`superseded by ADR-0004`) is `superseded` and linked to the record made from
that ADR, if it is in the same run and is accepted or itself superseded and
the links make no loop; if not, the record is `decided` and a warning says
why. The ADR's Decision section (MADR: the chosen option) is the decision. The
rationale is the MADR justification (the text after "because"), else the
Consequences section, else the Context; for a rejected or withdrawn ADR it is
the justification, then the Decision text, then the Consequences, then the
Context. The ADR's date is `created` and `decided_at`; an ADR with no date, a
date that is not `YYYY-MM-DD` or not a real date, or a date after the run date
gets the run date and a warning. `decided_by` is `--by NAME`, else the ADR's
deciders field (MADR), else `$ADJ_DECIDED_BY`, else blank. Each record has the
refs `FILE` (its path from the repo root) and `ADR-0007`, and one `import`
history entry.
Version 0.1.0 cannot read these records: `show`, `list`, `check` and `context`
exit 1 with `invalid record: history: entry 0: unknown event "import"`.
Its `lint` exits 1 and reports a `fields` error with the same unknown-event
message. Upgrade before sharing a store containing imported records.

Every file is checked first: a file with no title, no known status, no decision
(when accepted) or no rationale, or that cannot be read, stops the import with
nothing written, and each problem is named. If a write fails partway, the
records created so far stay in the store and are printed, and the error lists
the supersede links not yet written as `adj supersede OLD --by NEW` commands.
A file is already imported when a record has an `import` history entry for it,
so you can run the import again after adding ADRs; a record you asked by hand
with the file as a ref does not count. A skipped file is read again only for its
"Superseded by" line: if its record is still `decided` and the file now says it
is superseded by an ADR whose record is `decided` (adr-tools' `adr new -s`), a
warning gives the `adj supersede OLD --by NEW` command to run. The import does
not write that link itself. An ADR file that is a symbolic link is not read, and
a warning says so. It prints
`FILE -> ID (STATUS)` per file, or `FILE: already imported as ID`; warnings go
to stderr. `--dry-run` prints `FILE -> would create (STATUS)` and writes
nothing. A folder with no ADR files prints nothing and succeeds. See
`adj import-adr --help`.

### `adj repos add [PATH]`, `adj repos remove PATH`, `adj repos list [--json]`

Manage the per-user list of repos. `add` defaults to the current repo root
(`--root DIR` overrides that default); an explicit PATH is used instead.
Relative paths are resolved against the working directory and stored as cleaned
absolute paths, without resolving symlinks. A repo must hold a regular
`.adjudicate.json` file. Adding a listed path succeeds without rewriting the
file. `remove` needs a PATH and exits 1 without writing if it is not listed;
it can remove a repo that no longer exists. Add and remove print nothing.
`list` prints one stored path per line in insertion order, or
`{"repos": [...]}` with `--json`; it does not check whether repos still exist.
An empty list prints nothing (JSON: `{"repos": []}`). `--root` is accepted but
unused for explicit paths and for list/remove; these need no current repo.

The list lives in `$XDG_CONFIG_HOME/adjudicate/config.json`, falling back to
`$HOME/.config/adjudicate/config.json` when XDG_CONFIG_HOME is unset, empty or
relative, on every OS. If HOME is needed, it must be absolute; an unset, empty
or relative HOME causes exit 1. A missing file is an empty list. Bad JSON,
unknown keys or non-absolute repo paths exit 1 and leave the file unchanged.
Writes create the directory (0755) and replace the config (0644) atomically
using a temp file in the same directory and rename. This user config is
separate from `.adjudicate.json`.

Removing from a missing config fails as unlisted without creating a directory
or lock file.
Add/remove hold `config.json.lock` beside the user config for the complete
read-modify-write operation (flock on Unix, LockFileEx on Windows). They wait
up to 5 seconds, then exit 1 naming the lock file without changing the config.
The empty lock file remains after release; list ignores it. Other platforms
without either locking primitive retain the store lock's no-lock fallback.

### `adj version [--json] [--root DIR]`

Prints the version: the release override set with `-ldflags -X`, else what Go
build information reports (see Build from source). The same value is printed by
`adj --version`. It reads no repo and needs no config, and accepts `--root` but
does not use it. With `--json` it prints `{"version": "...", "contract":
"adj-json v1"}`: the version and the JSON contract this adj speaks.

### `adj contract [--json]`, `adj contract pin M`, `adj contract unpin`

The JSON shapes in [docs/json.md](docs/json.md) have a version, `adj-json v1`,
that moves when a shape changes in a way that is not purely additive (S45).
`adj contract` prints the one this adj speaks; `--json` prints `{"contract":
"adj-json v1", "version": 1, "pinned": null}`, where `pinned` is the version
the repo's `.adjudicate.json` pins, or `null` (also when there is no repo: the
command needs none).

A repo can pin the version it was written for, so a tool that reads adj's JSON
hears about a change as a refusal and not as a decode error:

```sh
adj contract pin 1       # writes "contract": 1 into .adjudicate.json
adj contract unpin       # removes it
```

`pin M` takes a whole number of at least 1 and keeps the other keys of the file
(`store`); pinning the pinned version, or unpinning an unpinned file, leaves the
file as it is. Given a root that has no `.adjudicate.json` (`--root DIR`), `pin`
creates it and the store directory as `adj init` would; without `--root` it
needs a repo found from the working directory. Both print nothing and write
the file through a temporary file and a rename.

adj never serves an older shape. When the pin is not the version this adj
speaks, `show`, `list`, `inbox`, `check` and `context --format json` run with
JSON output exit 1 with the error code `contract_mismatch`, naming both versions
and telling the reader to ask the owner; `inbox --all --json` leaves that repo
out and reports it under `errors`. The same commands without JSON, and every
command that has no JSON, are not refused, and `adj lint` warns (`contract-pin`)
while it goes on checking the store. `.adjudicate.json` stays strict, so an
`adj` released before this one refuses a pinned file as an invalid config
(0.2.0 says `unknown field "contract"`).

### `adj ai`

Prints a short snippet for your own `AGENTS.md` that tells agents how to check,
ask and read decisions, and what they must leave to the owner. It reads no repo
and takes no argument or flag, except the subcommand `skill` below.

### `adj ai skill [--output PATH | --install [--root DIR]] [--force]`

Prints the agent skill, `SKILL.md`: the long form of the snippet. It tells an
agent to check before asking and what the four `adj check` results mean, how to
ask well (options, trade-offs, a recommendation, `--key`, `--ref`,
`--recommend-text`), how to read decisions (`context --key-prefix`, `--ref`,
`--max-bytes`, `--json`), and which commands only the owner runs. The text is
part of the binary, so it matches the version you installed. It reads no repo.

- `--output PATH` writes `SKILL.md` to PATH instead, creating parent
  directories, and prints the path. It reads no repo and takes no `--root`.
- `--install` writes `SKILL.md` and `reference.md` (command, exit-code and JSON
  detail) into `.claude/skills/adj/`, `.agents/skills/adj/` and
  `.grok/skills/adj/` under the repo root, and prints each path it wrote. It
  needs a repo (the nearest `.adjudicate.json`, or `--root DIR`), and it is
  project-only: use `--output` to put the skill anywhere else.
- A file that already holds the text is left alone and not printed, so a second
  run changes nothing. A file that holds different text, for example one you
  edited, exits 1 and nothing is written; `--force` replaces it. A destination
  file that is itself a directory or a symbolic link exits 1 even with
  `--force`; a symbolic link in a parent folder (`.claude`, say) is followed.
  If a write fails part way, the files already written are put back.
- Exit 2: an unknown flag or an argument, `--root` without `--install`,
  `--install` with `--output`, a blank `--output`, or `--force` alone.

Commit the installed folders, or add them to `.gitignore`, as you prefer.

### `adj feedback --kind KIND --proposal TEXT --evidence TEXT [flags]`

Records friction with adj, or a feature it lacks, in the shared tool feedback
format of ork (`ork ai feedback`). `KIND` is `friction`, `feature` or
`deterministic-check`; `--proposal` is one line with no pipe, and `--evidence`
says what showed the need. Flags: `--tool` (default `adj`), `--by NAME` (default
`$ADJ_ASKED_BY`; one of the two is required), `--project` (default: the name of
the repo root's directory), `--item` and `--run` (both stored as typed), `--json`
(print the entry object instead of its key) and `--root DIR`.

The entry is one line of `.adj-feedback.jsonl` at the repo root. The command
prints its key, which is made from the tool, kind and proposal; an entry whose
key is already in the log is not added again, and the command says so on stderr and exits 0. The log
is written under the store's lock, like `adj ask`'s IDs.

## Output for scripts

`show`, `list`, `inbox`, `check`, `lint`, `repos list`, `contract`, `version`
and `feedback` print JSON with `--json`; `context` does it with `--format json`. The shapes are
in [docs/json.md](docs/json.md), and `adj contract` says which version of them
this adj speaks (a repo can pin it). From 1.0 the shapes, the error codes and
the contract number are frozen for every 1.x release: a release may add keys,
codes, lint checks and history events (the CHANGELOG names each) but never
renames, removes or retypes an existing key. The five statuses are closed in
1.x, and a non-additive change needs adj 2.0.0 and `adj-json v2`. Message text
is not frozen; read the exit code and `error.code`. See "Stability" in
[docs/json.md](docs/json.md).

A command run in JSON mode that fails (exit 1 or 2) prints `{"error": {"code",
"message", "command"}}` on stdout, as well as the usual text on stderr, so a
script can branch on `error.code` (`usage`, `no_repo`, `invalid_config`,
`not_found`, `duplicate_id`, `invalid_record`, `user_config`, `budget`,
`contract_mismatch` or `io`) instead of the message. The exit codes stay 0, 1
and 2. A `lint` report with errors, a `check` result of `not found` and the
per-repo errors of `inbox --all` are results, not failures, and print no error
object; see "Errors" in [docs/json.md](docs/json.md). A script that read an
empty stdout as the sign of a failed `--json` command now finds the object
there; read the exit code.

Mixed versions: 0.2.0 refuses a store that holds anything 1.0 adds (a
`contract` pin, `adj narrow` links, `--recorded-by` and `--via`, a top-level
key or a history event it does not know), while 1.0 reads every store 0.2.0
wrote and keeps what a later 1.x release adds. Upgrade every `adj` that reads a
shared store first; the CHANGELOG ("Compatibility with 0.2.0") lists what each
older command does.

## Environment

- `XDG_CONFIG_HOME`, else `$HOME/.config`: base directory for the user repo
  list.
- `ADJ_ASKED_BY`: the default `--by` for `adj ask`.
- `ADJ_DECIDED_BY`: the default `--by` for `decide`, `reject` and `withdraw`.

## Releases

CI (`.github/workflows/ci.yml`) runs `go vet`, `gofmt`, `go test` and `adj
lint` on this repo's own `decisions/` for every push to `main` and every pull
request. `windows.yml` runs `go vet` and `go test` on Windows unless only
`.slicer/` or `decisions/` changed, and `macos.yml` runs `go test` on macOS
weekly, on a release tag and on demand. Pushing a tag `vX.Y.Z` runs `.github/workflows/release.yml`: the same
checks, then a build for each system and architecture above with the version
set from the tag, and a GitHub release with the archives, `SHA256SUMS`, and
the `## X.Y.Z` section of [CHANGELOG.md](CHANGELOG.md) as its notes. The
release fails if that section is missing, so write it before you tag.

## License

GPL-3.0-or-later. See `LICENSE` for the full text and `NOTICE` for the
copyright notice.

The icon, `assets/adjudicate-512.png`, is a Squalor LLC brand asset and is not
covered by the GPL. It is all rights reserved, with a grant to keep it
unmodified in this repository's `assets/` and README.
