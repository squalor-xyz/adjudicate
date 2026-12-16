---
{
  "id": 27,
  "title": "Spec draft of S66 needs an owner answer",
  "status": "decided",
  "key": "autopilot.s66-draft",
  "asked_by": "ork autopilot",
  "decided_by": "Jon Robbins",
  "recorded_by": "Claude",
  "created": "2026-12-16",
  "decided_at": "2026-12-16",
  "context": "The section text above covers only a change inside this repository. Allowing the command itself is a change to ork. If you choose option 1, those sections are not needed.\n\nS63 is still open, and its Check asks for `go tool cover -func`, so the same denial can happen there.\n\nOne read was blocked. The command `ork ai --help`, which I ran to look for a project-level allowlist setting, was denied with: \"Permission for this tool use was denied. It requires approval, and this session has no approval surface — nobody can answer a permission prompt here — so it was denied automatically.\" I have not checked whether ork has such a setting.\n\nQuestion: Where should the `go tool cover -func` denial be fixed?\nOptions:\n1. fix-in-ork: file the change in ork (allow the command, or have the brief call it ork-only) and retire S66 here\n2. note-here: keep S66 and add the `AGENTS.md` paragraph, so this project's specs stop asking implementers for per-function coverage\n3. both: add the `AGENTS.md` paragraph now and also file the allowed-form change in ork\nRecommend: 1 - ork supplies the allowed forms and the brief, so a fix there can let the check run, while a note here only drops it",
  "decision": "Option 1, fix-in-ork: handle the go tool cover -func denial in ork, where S2025 already tracks it, and retire S66 here. This does not approve the allowlist change itself; that stays with the owner in ork S2025.",
  "rationale": "Recommended option, taken under Jon's 2026-11-29 delegation of routine questions (session 2026-12-16).",
  "refs": [
    "S66"
  ],
  "history": [
    {
      "date": "2026-12-16",
      "event": "ask"
    },
    {
      "date": "2026-12-16",
      "event": "decide"
    }
  ]
}
---
