# JSON output

`adj show ID --json`, `adj list --json`, `adj inbox --json`,
`adj check QUERY --json`, `adj context --format json`, `adj lint --json`,
`adj repos list --json`, `adj contract --json`, `adj version --json` and
`adj feedback --json` print JSON for agents, and any of them that fails prints
an error object (see "Errors"). The shapes on this page are the contract: a key keeps its name and
its type, within the limits under "Stability" below. The contract has a version
number, `adj-json v1`, that `adj contract` prints and a repo can pin (see
"Contract version"). Readers should ignore keys they do not know, because a
later release may add keys. That includes the history: an entry may have an
event or keys a reader does not know (see "Keys of a history entry").

Every one of these commands except `adj feedback` prints the JSON with
two-space indentation and HTML characters unescaped, ends it with one newline,
and prints the same bytes for the same store. `adj feedback --json` has the
same layout, but it also writes to the feedback log (see its section).

## Stability

From adjudicate 1.0 (`adj version`) the shapes on this page are frozen. Every
1.x release keeps these:

- Every key on this page keeps its name and its JSON type, and a key that is
  present when it has a value stays so. A 1.x release never renames, removes or
  retypes a key, and never gives a documented value a new meaning (a status, an
  event, a lint check or an error code).
- The error codes under "Errors", with their exit codes.
- The contract number, `adj-json v1`, and the rule that moves it (see
  "Contract version"). A change that is not additive does not ship in a 1.x
  release: it would need adj 2.0.0 and `adj-json v2`.
- The five statuses (`open`, `decided`, `rejected`, `withdrawn`, `superseded`).
  They are closed in 1.x: an older 1.x refuses a record with another status, so
  adding a status would need a breaking release too.

A 1.x release may add, without moving the contract number:

- keys in an object that this page documents, in the JSON the commands print
  and in the record file;
- error codes, lint checks and history events;
- commands and flags, with their own shapes.

A reader therefore ignores keys it does not know, treats a code it does not
know as a generic failure (see "Errors"), and skips an event or a lint check it
does not know.

These are not frozen, and a reader must not match on them:

- Message text: the `message` of the error object, the `message` of a lint
  finding and the `error` text of an `inbox --all` error are for people. They
  can change in any release and can vary by OS.
- The order of the `errors` array of `adj inbox --all --json` (it is the order
  of the user repo list today).
- The text output of the commands and the text on stderr. Only the exit codes
  and the JSON are the contract.

The [CHANGELOG](../CHANGELOG.md) names every addition to a shape.

Record files and nested objects: a 1.x release adds a new field of a record as
a new top-level key, never as a key inside an object a record already has
(inside `options`, `recommendation` or a `narrowed_by` entry). An `adj` that
reads a record file keeps top-level keys it does not know and writes them back
unchanged (`unknown-record-key` is a lint warning), so a store written by a
later 1.x release still works with 1.0. Inside `options`, `recommendation` and
`narrowed_by` entries an unknown key is an error (`parse` in `adj lint`), so
those objects do not grow. History entries and the `was` of an `amend` entry
keep keys and events they do not know (see "Keys of a history entry").
A release before 1.0 refuses a record file with a top-level key or a history
event it does not know; the [CHANGELOG](../CHANGELOG.md) tells under 1.0.0 what
0.2.0 does with each addition since.

Two things a reader must not assume:

- `recommendation.label` is optional. A recommendation has exactly one of
  `label`, one of the option labels, or `text`, a free-text recommendation set
  with `adj ask --recommend-text`: never both and never neither (C172).
- The record file keeps the slug it got when the question was asked, in
  `<ID>-<slug>.md`, made from the title at that time (`adj renumber` can change
  the ID part). `adj amend --title` changes `title` but does not rename the file
  (C180, C182), so the slug in the file name can drift from the title. Read
  `title` from the record, not from the file name.

## Contract version

The shapes on this page have a version, `adj-json vN`, starting at 1. It is
adj's own number and has nothing to do with the release version (`adj version`)
or with any other tool's contract. `adj contract` prints the one this adj
speaks, `adj-json v1`, and `adj version --json` carries it too.

The number moves on any change to a shape on this page that is not purely
additive: a key removed, renamed or retyped, or a value that now means something
else. Adding a key, a code, a check or an event never moves it. A test ties the number to
a recorded list of every key path and type the JSON commands print
(`internal/cli/testdata/contract/shapes.json`), so a change that is not
additive fails until the number is raised.

A repo may pin the version it was written for, with
`adj contract pin M` (it writes `"contract": M` into `.adjudicate.json`) and
`adj contract unpin`. adj never serves an older shape. When the pin is not the
version this adj speaks, `adj show`, `list`, `inbox`, `check` and `context
--format json` with JSON output exit 1 and print the error object with code
`contract_mismatch` (see "Errors"), and `adj inbox --all --json` leaves that
repo out of `repos` and names it in `errors`. The same commands without JSON,
and every command that has no JSON, work as before. `adj lint` stays usable on
such a repo: it reports a `contract-pin` warning (see "Keys of a lint
finding"). Both the refusal and the warning tell the reader to ask the owner
to pin the version this adj speaks or to install an adj that speaks the pinned
one, since a pin is repo config.

One line per version, saying what it changed:

- `adj-json v1`: the shapes of this page, frozen at adjudicate 1.0. The number
  starts here; no shape changed when it was introduced.

## Errors

When a command run in JSON mode fails, it prints one error object on stdout
instead of a result. The text it prints on stderr and its exit code are the
same as without `--json`: 1 for a failed operation, 2 for a usage error.

```json
{
  "error": {
    "code": "no_repo",
    "message": "no repo root found: no .adjudicate.json in /work/app; run `adj init` first",
    "command": "list"
  }
}
```

The object has one key, `error`, with three keys in this order:

- `code` (string): the kind of failure, one of the codes below.
- `message` (string): the error text from stderr, without the `adj NAME: `
  prefix and without the usage text. It is for people; do not match on it.
- `command` (string or null): the command that failed (`show`, `repos`), or
  `null` for a usage error found before a command was known
  (`adj --bogus --json`).

A run is in JSON mode when its arguments, read before any are parsed, hold
`--json` (also `-json` and `--json=VALUE`; the last one given wins, so
`--json=false` or `--json=0` turns it off) outside a `--` and not as the value
of another flag (`adj list --key --json` filters on the key `--json`), or, for
`adj context`, `--format json` or `--format=json`. A `--json=VALUE` that Go
cannot read as a bool (`--json=maybe`, `--json=`) turns JSON mode on, and the
run fails with code `usage`. A bad flag does not hide it:
`adj show --bogus --json` prints the object with code `usage`. A command that
has no `--json` flag (`ask`, `decide`, `amend` and the others) never prints the
object. The object is written with two-space indentation, HTML characters
unescaped and one final newline, and it is all that is on stdout.

| Code | Exit | When |
|---|---|---|
| `usage` | 2 | a bad flag, a missing or extra argument, a bad value, an unknown command |
| `no_repo` | 1 | no `.adjudicate.json` was found: run `adj init` |
| `invalid_config` | 1 | `.adjudicate.json` is not valid, or the root is not a directory |
| `not_found` | 1 | no record has the ID |
| `duplicate_id` | 1 | more than one record file has the ID (`adj lint` finds them) |
| `invalid_record` | 1 | a record file cannot be read as a record |
| `user_config` | 1 | the user repo list (`adj repos`, `adj inbox --all`) is not valid, or HOME cannot be found |
| `budget` | 1 | `adj context --max-bytes N` is smaller than the shortest output |
| `contract_mismatch` | 1 | `.adjudicate.json` pins a JSON contract version other than the one this adj speaks (see "Contract version") |
| `io` | 1 | any other failure: an unreadable file or directory, a write error |

These are not failures and do not print the object: `adj lint --json` when it
finds an error (exit 1, its report is the JSON), `adj check --json` with the
result `not found` (exit 0), and `adj inbox --all --json` when some repos
cannot be read (exit 1, they are in its `errors` array). Only a failure to read
the user config itself, which has no result to report, prints the object.

A 1.x release may add codes. A reader treats a code it does not know as a
generic failure with the exit code the process returned, and branches on the
exit code and `error.code`, never on `message`.

## `adj show ID --json`

One JSON object: the record. Its keys are the record file's frontmatter keys,
plus `body`.

```json
{
  "id": 2,
  "title": "Cache layer",
  "status": "decided",
  "key": "storage.cache",
  "tags": [
    "infra"
  ],
  "decided_by": "owner",
  "created": "2026-10-15",
  "decided_at": "2026-10-15",
  "options": [
    {
      "label": "redis",
      "summary": "Use Redis"
    }
  ],
  "recommendation": {
    "text": "Use Redis, with a short TTL",
    "reasoning": "Hosts share it"
  },
  "decision": "redis",
  "rationale": "fast",
  "history": [
    {
      "date": "2026-10-15",
      "event": "ask"
    },
    {
      "date": "2026-10-15",
      "event": "decide"
    }
  ]
}
```

## `adj list --json`

One JSON object with one key, `records`: an array of record objects, each in
the shape above, in ID order.

```json
{
  "records": [
    {
      "id": 1,
      "title": "Pick a store",
      "status": "open",
      "key": "storage.engine",
      "created": "2026-10-15",
      "history": [
        {
          "date": "2026-10-15",
          "event": "ask"
        }
      ]
    },
    {
      "id": 2,
      "title": "Cache layer",
      "status": "decided",
      "key": "storage.cache",
      "tags": [
        "infra"
      ],
      "decided_by": "owner",
      "created": "2026-10-15",
      "decided_at": "2026-10-15",
      "options": [
        {
          "label": "redis",
          "summary": "Use Redis"
        }
      ],
      "recommendation": {
        "text": "Use Redis, with a short TTL",
        "reasoning": "Hosts share it"
      },
      "decision": "redis",
      "rationale": "fast",
      "history": [
        {
          "date": "2026-10-15",
          "event": "ask"
        },
        {
          "date": "2026-10-15",
          "event": "decide"
        }
      ]
    }
  ]
}
```

When no record matches, the array is empty: `{"records": []}` (formatted as
`{`, `  "records": []`, `}`).

## `adj inbox --json`

The open questions, oldest first (by `created`, then by `id`), in the same
shape as `adj list --json`: one object with one key, `records`, an array of
record objects. Only records with status `open` appear, each with every key it
has, so its `options` (with `tradeoffs` when set) and `recommendation` are
there for the owner to read. `--ref REF` (repeatable) keeps only the open
records that have every ref given, matched exactly as in `adj list --ref`; the
shape does not change, and no match is `{"records": []}`.

```json
{
  "records": [
    {
      "id": 1,
      "title": "Pick a store",
      "status": "open",
      "key": "storage.engine",
      "asked_by": "claude-opus",
      "created": "2026-03-04",
      "options": [
        {
          "label": "a",
          "summary": "Use A",
          "tradeoffs": "Younger project"
        },
        {
          "label": "b",
          "summary": "Use B"
        }
      ],
      "recommendation": {
        "label": "a",
        "reasoning": "A is proven"
      },
      "history": [
        {
          "date": "2026-03-04",
          "event": "ask"
        }
      ]
    },
    {
      "id": 2,
      "title": "Logging",
      "status": "open",
      "created": "2026-03-04",
      "recommendation": {
        "text": "Log to stderr as JSON lines",
        "reasoning": "Agents parse it"
      },
      "history": [
        {
          "date": "2026-03-04",
          "event": "ask"
        }
      ]
    }
  ]
}
```

When the inbox is empty, the array is empty: `{"records": []}` (formatted as
`{`, `  "records": []`, `}`).

## `adj inbox --all --json`

Successful repos are in user config insertion order, including empty repos.
Records use the same shape as `adj inbox --json`, oldest first per repo. With
`--ref REF` the filter applies in each repo; a repo with no match is still
listed, with `"records": []`.
Errors are in config order (the order of `errors` is not part of the contract,
see "Stability") and also produce warnings on stderr. A per-repo error gives
exit 1 after all repos are attempted. A user config error gives exit 1 and the
error object (code `user_config`), not this report. `--root` with `--all` is a
usage error (exit 2).

```json
{
  "repos": [
    {
      "root": "/work/project",
      "records": []
    }
  ],
  "errors": [
    {
      "root": "/work/missing",
      "error": "cannot read repo"
    }
  ]
}
```

| Key | Type | Meaning |
|---|---|---|
| `repos` | array | Successful repos, each with absolute `root` and `records` array. |
| `errors` | array | Failed repos, each with absolute `root` and nonempty `error` text. |

A repo whose `.adjudicate.json` pins another JSON contract version than this
adj speaks (see "Contract version") is not read in JSON mode: it is in `errors`,
with the `contract mismatch` message, and not in `repos`; the text form lists it.

Both arrays are always present, never null. Empty or missing user config gives
`{"repos": [], "errors": []}`. Error messages are diagnostic text, may
vary by OS and are not frozen. Repo order, empty-repo display and this shape are owner-delegated
implementer decisions (S18).

## `adj check QUERY --json`

One JSON object with five keys:

| Key | Type | Meaning |
|---|---|---|
| `query` | string | the query, without surrounding space |
| `result` | string | `decided`, `open`, `closed` or `not found` |
| `decided` | array of objects | the matching records with status `decided`, and the decided record a matching superseded record was replaced by |
| `open` | array of objects | the matching records with status `open` |
| `closed` | array of objects | the matching records with status `rejected`, `withdrawn` or `superseded` |

Each array is in ID order, always present, and empty when it has no record.
Each record is an object in the shape above, so the decision (`decision`,
`rationale`) is in it, and a superseded record has `superseded_by`.

`result` is `decided` if `decided` is not empty, else `open` if `open` is not
empty, else `closed` if `closed` is not empty, else `not found`. So when records
of several kinds match, the result is the first kind that has one, and the
other arrays still list theirs.

A query matches a record when its title, key, one of its tags or refs, or its
`decision` contains the query, ignoring case. The whole query is one substring:
it is not split into words. Options, context, rationale and body are not searched.

A matching superseded record is listed in `closed`. Its `superseded_by` is
followed to the end of the chain, through superseded records. If the last
record is decided, it is also listed in `decided` (once, even if it matched
too), so a replaced decision leads to the decision in force. A chain that ends
at a missing ID, at a record that is not decided, or in a loop adds nothing.

Exit code 0 for every completed check, whatever `result` is. Exit 1 means the
check failed (no repo, an unreadable store) and exit 2 a usage error; each
prints the error object (see "Errors") instead of a result.

```json
{
  "query": "storage",
  "result": "decided",
  "decided": [
    {
      "id": 2,
      "title": "Cache layer",
      "status": "decided",
      "key": "storage.cache",
      "tags": [
        "infra"
      ],
      "decided_by": "owner",
      "created": "2026-03-04",
      "decided_at": "2026-03-04",
      "options": [
        {
          "label": "redis",
          "summary": "Use Redis"
        }
      ],
      "decision": "redis",
      "rationale": "fast",
      "history": [
        {
          "date": "2026-03-04",
          "event": "ask"
        },
        {
          "date": "2026-03-04",
          "event": "decide"
        }
      ]
    }
  ],
  "open": [
    {
      "id": 1,
      "title": "Pick a store",
      "status": "open",
      "key": "storage.engine",
      "asked_by": "claude-opus",
      "created": "2026-03-04",
      "options": [
        {
          "label": "a",
          "summary": "Use A"
        }
      ],
      "history": [
        {
          "date": "2026-03-04",
          "event": "ask"
        }
      ]
    }
  ],
  "closed": [
    {
      "id": 3,
      "title": "Storage engine v0",
      "status": "rejected",
      "key": "storage.v0",
      "decided_by": "owner",
      "created": "2026-03-04",
      "decided_at": "2026-03-04",
      "rationale": "too slow",
      "history": [
        {
          "date": "2026-03-04",
          "event": "ask"
        },
        {
          "date": "2026-03-04",
          "event": "reject"
        }
      ]
    }
  ]
}
```

With no match: `{"query": "...", "result": "not found", "decided": [], "open": [],
"closed": []}` (formatted as `{`, one key per line, empty arrays as `[]`).

## `adj context --format json`

The decided records as compact context for an agent. One JSON object with one
key, `decisions`: an array of objects in ID order, one per record with status
`decided` (open, rejected, withdrawn and superseded records are not listed, so
a replaced decision gives way to the one that replaced it). `--tag`, `--ref`
and `--key-prefix` narrow the list; every filter given must match. Unlike the
record objects above, an entry has only these keys:

| Key | Type | Meaning |
|---|---|---|
| `id` | integer | the record's ID |
| `title` | string | the title, one line |
| `key` | string | the decision key; left out when the record has none |
| `decision` | string | the answer: an option label, or free text; trailing line breaks are dropped |
| `rationale` | string | the first non-blank line of the record's rationale, without surrounding space; left out when empty |
| `narrowed_by` | array of objects | the decisions that narrow this one: each has `id` and `scope`, a line saying which part of this decision the other changes; left out when the record has none. The decision still holds, outside that scope |
| `narrows` | array of integers | the IDs of the decisions this one narrows; left out when the record has none |

Use `adj show ID --json` for the whole record. When no record matches, the
array is empty: `{"decisions": []}` (formatted as `{`, `  "decisions": []`,
`}`).

```json
{
  "decisions": [
    {
      "id": 2,
      "title": "Cache layer",
      "key": "storage.cache",
      "decision": "redis",
      "rationale": "fast"
    },
    {
      "id": 3,
      "title": "Logging format",
      "decision": "Use JSON lines.",
      "rationale": "easy to grep"
    }
  ]
}
```

`adj context` without `--format json` prints the same entries as Markdown
(`--format md`, the default): per record `- ID title [key]: decision`, then
`  Narrowed by: ID (scope)` for each decision that narrows it and
`  Narrows: ID, ID` when it narrows others (both left out when there is none),
then `  Rationale: first line`. It is not JSON and has no shape here.

## `adj context --format json --max-bytes N`

With `--max-bytes N` the output is at most N bytes, the whole document
included. The records are the same entries as above and are still in ID order,
but only the newest decisions that fit are listed: newest means `decided_at`,
latest first, then the higher ID first, and the listed ones are the newest k for
the largest k that fits. The object gains one more key, which is there on every
budgeted run, `0` included, and never without `--max-bytes`:

| Key | Type | Meaning |
|---|---|---|
| `omitted` | integer | how many decided records matched the filters but did not fit |

If no record fits, `decisions` is `[]` and `omitted` is the number of matches
(`{"decisions": [], "omitted": 2}`, formatted as above). If not even that fits
in N bytes, the exit code is 1 and stdout has the error object with code
`budget` (see "Errors") instead of the context.

`adj context --format json --max-bytes 200` for the records of the example
above, where record 3 was decided after record 2, so record 2 is the one that does not fit:

```json
{
  "decisions": [
    {
      "id": 3,
      "title": "Logging format",
      "decision": "Use JSON lines.",
      "rationale": "easy to grep"
    }
  ],
  "omitted": 1
}
```

Without `--format json` the Markdown output ends with a blank line and
`1 decision omitted` (`N decisions omitted` for other counts), or has that line
alone when no record fits.

## `adj lint --json`

The integrity problems of the store. One JSON object with three keys:

| Key | Type | Meaning |
|---|---|---|
| `errors` | integer | how many findings have severity `error` |
| `warnings` | integer | how many findings have severity `warning` |
| `findings` | array of objects | the findings, sorted by record `id`, then `check`, then `file`; empty when the store is clean |

Each finding is an object in the shape under "Keys of a lint finding". Exit
code 1 if `errors` is above 0, else 0: warnings alone exit 0. Exit 1 also means
lint could not run (no repo, an unreadable store directory), when stdout has the
error object (see "Errors") instead of the report; exit 2 is a usage error and
prints the object too.

```json
{
  "errors": 2,
  "warnings": 1,
  "findings": [
    {
      "id": 1,
      "file": "decisions/0001-pick-a-store.md",
      "severity": "warning",
      "check": "decided-by",
      "message": "decided_by is missing"
    },
    {
      "id": 2,
      "file": "decisions/0002-cache-layer.md",
      "severity": "error",
      "check": "fields",
      "message": "rationale: is required once decided"
    },
    {
      "id": 3,
      "file": "decisions/0003-old-queue.md",
      "severity": "error",
      "check": "dangling-link",
      "message": "superseded_by 9 names no record"
    }
  ]
}
```

A clean store is `{"errors": 0, "warnings": 0, "findings": []}` (formatted as
`{`, one key per line, `[]` for the empty array). `adj lint` without `--json`
prints one line per finding, `FILE: record ID: SEVERITY: CHECK: MESSAGE`
(no `record ID:` for a finding about the config file), then a count such as
`2 errors, 1 warning`; a clean store prints nothing.

## Keys of a lint finding

| Key | Type | Meaning |
|---|---|---|
| `id` | integer | the record's ID, taken from its file name, so a file that cannot be decoded has one too; `0` for a finding about the config file, which is no record (`contract-pin`) |
| `file` | string | the record file, relative to the repo root with `/` separators; `.adjudicate.json` for `contract-pin` |
| `severity` | string | `error` or `warning` |
| `check` | string | the check that found it, one of the names below |
| `message` | string | what is wrong, in one line |

The checks:

- `parse` (error): the file cannot be read or decoded, for example it has no
  opening `---` line, its JSON is bad or it has an unknown key inside an option,
  the recommendation or a `narrowed_by` entry (an unknown top-level key is
  `unknown-record-key`). Nothing else is checked for that file; its ID still
  counts as taken.
- `fields` (error): the record breaks a rule of the model, one finding per
  rule: a missing required field (`id`, `title`, `status`, `created`; `rationale`
  and `decided_at` once answered; `decision` once decided or superseded;
  `superseded_by` once superseded), a bad date, an unknown status, a blank
  history event (an event that is only unknown is `unknown-event`), a bad
  option, a bad recommendation (a `label` that is not an option, both `label`
  and `text`, or neither; free `text` alone is fine), a history entry with
  `was` whose event is known and is not `amend`, or an `amend` entry with no
  old text, a link to the record itself, a `narrowed_by` entry with a blank or
  multi-line `scope`, or an ID listed twice in `narrowed_by` or in `narrows`.
- `id-mismatch` (error): the record's `id` is not the ID in its file name,
  which the other commands refuse to load. The `id` of a finding is the file
  name's. A record whose `id` is missing or not positive gets a `fields`
  finding instead.
- `duplicate-id` (error): more than one record file has this ID in its name,
  as two branches or clones can produce (concurrent `adj ask` calls on one
  checkout are serialised by a lock, where the system has file locks). Every
  file with the ID gets the finding, and the message lists them all.
  `adj renumber` gives all but one of them a new ID. A link to such an ID is
  not dangling.
- `renumber-leftover` (error): the file is the stale copy that an interrupted
  `adj renumber` left behind: another file has the same record under a new ID
  (same file name text, a `renumber` history entry with the note `from N` for
  this file's ID, wherever it sits in the history, and the same content: the
  moved record without that entry equals this one, or, if it was edited since,
  its history before the entry is this record's history and the fields `adj
  ask` sets are equal, and so are the top-level keys this version does not know;
  an `adj amend` after the entry is first taken back to the
  old text its `amend` entry keeps). A live record that only shares the ID and
  the name text with a moved one is not reported; the body of an edited moved
  record is not compared. A moved file changed by hand without a `renumber`
  entry or any other history entry is not recognised: before `adj renumber`,
  check whether one of the files that `duplicate-id` reports holds a `renumber`
  entry. Check both files, then delete the stale one. It is reported whether or
  not the file still shares its ID with another.
- `dangling-link` (error): `supersedes`, `superseded_by`, `narrowed_by` or
  `narrows` names an ID that no record file has. A link listed twice in one
  record is reported once.
- `supersede-state` (error): `superseded_by` is set on a record whose status is
  not `superseded`.
- `supersede-cycle` (error): the record is in a loop of supersede links; every
  record in the loop gets the finding, and the message lists them. A loop that
  runs through an ID with no file names only the records that have one.
- `narrow-state` (error): `narrowed_by` or `narrows` is set on a record whose
  status is not `decided` or `superseded`, or names a record that is `open`,
  `rejected` or `withdrawn` (`narrowed_by 2 names a record that is rejected`,
  `narrows is set but the status is open`). A link to a `superseded` record is
  `narrow-superseded`. When several files share the named ID, it is faulted only
  if every file with it is.
- `narrow-asymmetric` (error): a narrow link is listed on one record only:
  `narrowed_by N` on a record that the record N does not list in `narrows`
  (`narrowed_by 2, but record 2 does not narrow 1`), or `narrows N` on a record
  that record N does not list in `narrowed_by` (`narrows 3, but record 3 is not
  narrowed by 4`). A link to an ID with no file, or to a file that cannot be
  read, is left to `dangling-link` and `parse`.
- `narrow-superseded` (warning): the record is narrowed by a record that has
  since been `superseded`, so the scope may no longer hold: `narrowed_by 2,
  which is superseded by 3: check that the scope still holds`.
- `key-conflict` (error): another `decided` record has the same `key` (compared
  without surrounding space, case-sensitive; records without a key never
  conflict). Superseded, open, rejected and withdrawn records do not count.
- `decided-by` (warning): a `decided` record has no `decided_by`.
- `unknown-event` (warning): a history entry has an `event` that this version
  does not know, as a newer version may write. One finding per entry; the
  message is `history entry N: unknown event "X"`, N counting from 0. The
  record is read, listed and changed as usual and the entry is kept, with its
  `was` if it has one (that is no finding of its own).
- `unknown-history-key` (warning): a history entry has keys that this version
  does not know. One finding per entry, naming its unknown keys in sorted
  order: `history entry N: unknown key "k"`, or `unknown keys "a", "b"`. The
  keys are kept when the record is rewritten and appear in `--json` output.
- `unknown-was-key` (warning): the `was` of an `amend` entry has keys that this
  version does not know, at its top or inside one of its `options` entries. One
  finding per entry, naming the keys in sorted order, those inside an option as
  `options.LABEL.KEY`: `history entry N: unknown was key "k"`, or `unknown was
  keys "a", "options.x.b"`. The keys are kept when the record is rewritten and
  appear in `--json` output.
- `contract-pin` (warning): `.adjudicate.json` pins a JSON contract version
  other than the one this adj speaks (see "Contract version"), so the JSON
  commands refuse the repo with code `contract_mismatch`. One finding, with
  `id` 0 and `file` `.adjudicate.json`; the message names both versions:
  `this repo pins adj-json v2 but this adj speaks adj-json v1, so its JSON
  commands refuse this repo; ask the owner to run `adj contract pin 1` or to
  install an adj that speaks adj-json v2`. It comes first in the report, being
  the lowest `id`, and lint goes on to check the store as usual. Text output
  leaves out `record ID:` for it.
- `unknown-record-key` (warning): the record has top-level keys that this
  version does not know. One finding per record, naming the keys in sorted
  order: `unknown key "k"`, or `unknown keys "a", "b"`. The keys are kept when
  the record is rewritten and appear in `--json` output.

## Keys of a record

Empty fields are left out, as in the record file, so a key is present only
when it has a value. `id`, `title`, `status` and `created` are always present.

| Key | Type | Meaning |
|---|---|---|
| `id` | integer | the record's ID |
| `title` | string | the title, one line |
| `status` | string | `open`, `decided`, `rejected`, `withdrawn` or `superseded` |
| `key` | string | the decision key, such as `storage.engine` |
| `tags` | array of strings | the tags |
| `asked_by` | string | who asked the question |
| `decided_by` | string | who decided, rejected or withdrew the record |
| `recorded_by` | string | who entered the answer, when that is not `decided_by`: set with `--recorded-by NAME` on `adj decide`, `adj reject` and `adj withdraw`; free text, kept as typed |
| `via` | string | how the owner gave the answer, such as `interactive question, session ID`: set with `--via TEXT` on the same commands; free text, kept as typed |
| `created` | string | the date the question was asked, `YYYY-MM-DD` |
| `decided_at` | string | the effective date of the answer, `YYYY-MM-DD`; `adj decide --decided-at` may set an earlier date |
| `context` | string | why the question is asked; may contain line breaks |
| `options` | array of objects | the options; each has `label`, and `summary` and `tradeoffs` when set |
| `recommendation` | object | either `label`, one of the option labels, or `text`, a free-text recommendation that is not an option (never both), and `reasoning` when set |
| `decision` | string | the answer: an option label, or free text |
| `rationale` | string | the reason given with the answer, rejection or withdrawal |
| `consequences` | string | the consequences of the decision |
| `supersedes` | array of integers | the IDs of the records this one replaces |
| `superseded_by` | integer | the ID of the record that replaces this one |
| `narrowed_by` | array of objects | the decisions that narrow this one, set by `adj narrow`: each has `id`, the narrowing record, and `scope`, one line saying which part of this decision it changes. This record stays `decided` and in force |
| `narrows` | array of integers | the IDs of the decisions this one narrows, set by `adj narrow` on the narrowing record |
| `refs` | array of strings | opaque references set with repeatable `adj ask --ref REF`, kept in order |
| `history` | array of objects | the history, oldest first; each entry is an object with the keys under "Keys of a history entry" |
| `body` | string | the Markdown after the record's frontmatter, kept verbatim; present only when the record has a body |

`narrowed_by` and `narrows` (S51) are optional keys added within `adj-json v1`:
adding a key is additive (see "Contract version"), so the version did not move.
A reader that predates them ignores them as it ignores any key it does not
know.

A record may also have top-level keys that this version does not know, written
by a later version. Readers must ignore them: `adj` keeps them and writes them
back unchanged after the known keys, in sorted order, whenever it rewrites the
record, and `adj show --json`, `adj list --json`, `adj inbox --json` and
`adj check --json` print them beside the known keys (before `body`). A
frontmatter key named `body` is kept in the file but never printed there:
`body` in this JSON is always the text after the frontmatter. A key that differs from a known key only in letter case (`Title` beside
`title`) is an unknown key; keys with the wrong type for a known name are still
refused, and so are unknown keys inside an option or the recommendation. `adj
show` (text) and `adj context` print only the known fields. `adj lint` warns
(`unknown-record-key`).

A history entry's `event` is one of `ask`, `decide`, `reject`, `withdraw`,
`supersede`, `narrow`, `renumber`, `amend` or `import`, or an event of a later
version (see below). `adj supersede` writes one `supersede`
entry on each of the two records: the note is `by N` on the record that is
replaced and `supersedes N` on the one that replaces it. `adj narrow` writes one
`narrow` entry on each of its two records: the note is `by N: SCOPE` on the
record that is narrowed and `narrows N` on the one that narrows it; both stay
`decided`. `adj renumber` writes
one `renumber` entry on each record it gives a new ID; the note is `from N`, the
old ID. `adj import-adr` writes one `import` entry on each record it makes
from an ADR file, in place of the `ask` and `decide` entries; the note is
`from FILE`, the file's path from the repo root, and the date is the run date
(the record's `created` and `decided_at` are the ADR's date). Notes that name
an ID are history: nothing rewrites them. Dates are
`YYYY-MM-DD` strings, not timestamps. A decide entry's date is the run date. If
`adj decide --decided-at DATE` sets an earlier effective date, the decide
entry's note is `backdated to DATE`, so the history still shows when the command
ran. A date after the run date is refused.

## Keys of a history entry

| Key | Type | Meaning |
|---|---|---|
| `date` | string | the day the command ran, `YYYY-MM-DD` |
| `event` | string | `ask`, `decide`, `reject`, `withdraw`, `supersede`, `narrow`, `renumber`, `amend` or `import` |
| `note` | string | a short note, present only when set: for `amend`, the fields that changed (see below) |
| `was` | object | `amend` entries only: the old text of every field the amend changed |

An entry may also have an `event` or keys that this version does not know,
written by a later version. Readers must ignore them: an unknown `event` is
read as it is, and unknown keys sit in the entry beside the keys above and are
neither renamed nor dropped when `adj` rewrites the record (they are written
after the known keys, in sorted order). A key that differs from a known key
only in letter case (`Note` beside `note`) is an unknown key. For an unknown
`event` the `was` key, if present, is kept exactly as written and may have any
shape (an object with other keys, or a string): this version does not read it.
The `was` of an `amend` entry is read the same way: keys it does not know, at
its top and inside each of its `options` entries, are kept and written back
after the known keys in sorted order (a later version may amend a field this one
lacks, such as `key` or `tags`); the known keys keep their types, and a `was`
or an option in it that has only unknown keys still counts as old text. `adj
show` (text) prints only the known fields. `adj lint` warns about unknown
events and keys (`unknown-event`, `unknown-history-key`, `unknown-was-key`).

`adj amend` appends one `amend` entry per call, whatever the number of fields
changed. Its `note` lists the fields in a fixed order, separated by commas:
`title`, `context`, then for each option in the record's order `summary LABEL`
and `tradeoffs LABEL`, then `rationale`. Its `was` object has only the keys of
the fields that changed:

- `title`, `context` and `rationale`: the old text, which may contain line
  breaks. An old text that was empty is the empty string, so a field that
  changed from nothing is told apart from a field that did not change.
- `options`: an array with one object per option that changed, in the record's
  order: its `label` (which `adj amend` never changes), and `summary` and/or
  `tradeoffs` with the old text.

An amend never changes the status, decision, `decided_by`, `asked_by`, dates,
links, `key`, `tags`, `refs`, an option's `label` or the recommendation, and the
record file is not renamed when the title changes.

```json
{
  "date": "2026-10-17",
  "event": "amend",
  "note": "title, tradeoffs a",
  "was": {
    "title": "Pick a store",
    "options": [
      {
        "label": "a",
        "tradeoffs": "slower"
      }
    ]
  }
}
```

## `adj contract --json`

The contract this adj speaks and the repo's pin. One JSON object with three keys,
in this order:

| Key | Type | Meaning |
|---|---|---|
| `contract` | string | the contract and its version, `adj-json v1`, as `adj contract` prints it |
| `version` | integer | the version number alone |
| `pinned` | integer or null | the version `.adjudicate.json` pins, or `null` when it pins none or there is no repo |

```json
{
  "contract": "adj-json v1",
  "version": 1,
  "pinned": null
}
```

`pinned` is not compared with `version` here: a repo pinned to another version
still gets this answer, which is how a tool finds out. Without `--json` the
command prints `adj-json v1` and nothing else.

## `adj version --json`

The build's version text and the contract. One JSON object with two keys, in
this order:

| Key | Type | Meaning |
|---|---|---|
| `version` | string | what `adj version` prints |
| `contract` | string | the contract this adj speaks, `adj-json v1` |

```json
{
  "version": "v1.0.0",
  "contract": "adj-json v1"
}
```

## `adj feedback --json`

The entry that `adj feedback` records, as it prints it with `--json`. The
feedback log, `.adj-feedback.jsonl` at the repo root, holds one such object per
line. One JSON object with these keys, in this order:

| Key | Type | Meaning |
|---|---|---|
| `tool` | string | the tool the feedback is about: `adj`, or what `--tool` gives |
| `kind` | string | `friction`, `feature` or `deterministic-check` |
| `proposal` | string | the change proposed, on one line |
| `evidence` | string | what showed the need |
| `source` | string | who reported it: `--by`, else `ADJ_ASKED_BY` |
| `project` | string | `--project`, else the name of the repo root's directory |
| `item` | string | `--item` as typed; left out when not given |
| `run` | string | `--run` as typed; left out when not given |
| `date` | string | when the entry was recorded, RFC 3339 in UTC |
| `key` | string | `tool-feedback-SLUG-HASH`; one entry is stored per key |

```json
{
  "tool": "slicer",
  "kind": "friction",
  "proposal": "show prints no date for a note",
  "evidence": "the note row is blank",
  "source": "claude-opus",
  "project": "adjudicate",
  "date": "2026-12-16T10:00:00Z",
  "key": "tool-feedback-slicer-26996c1a"
}
```

The key is the tool's slug, the kind and the proposal, trimmed and in lower
case, hashed: the first 8 hex digits of the SHA-256 of the slug, the kind and
the folded proposal, joined by NUL bytes (the shared rule of ork's `ork ai feedback`). A
run whose key is already in the log adds nothing. It prints the stored key, or
with `--json` the stored entry object, not the values the run was given.

## `adj repos list --json`

One JSON object with exactly one key, `repos`: an array of absolute repo path
strings, in insertion order. Paths are printed as stored, without checking
whether the repos still exist. A missing config file gives `{"repos": []}`.

```json
{
  "repos": [
    "/home/owner/project"
  ]
}
```
