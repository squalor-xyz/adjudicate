---
{
  "id": 22,
  "title": "Spec draft of S59 needs an owner answer",
  "status": "decided",
  "key": "autopilot.s59-draft",
  "asked_by": "ork autopilot",
  "decided_by": "Jon Robbins",
  "recorded_by": "Claude",
  "created": "2026-12-16",
  "decided_at": "2026-12-16",
  "context": "Question: Should S59 also cut the three checks of help wording and layout?\nThese are TestLintHelpAlignsTheCheckDescriptions, the flag-line loop in TestRenumberHelpAndBadArguments and the prose loop in TestImportADRHelp. The current spec leaves them to \"reviewer or owner\", while the AGENTS.md rule says a questionable test is cut. A cut adds the affected files to Files and Implement.\nOptions:\n1. cut-all: cut all three, keeping the usage, bad-argument, flag, environment-variable and check-name assertions\n2. keep-all: keep all three as they are\n3. keep-prose: cut the two layout checks and keep the import-adr prose loop, which pins that the help states the import rules\nRecommend: 1 - they pin wording or layout rather than behaviour, and the keep rule cuts questionable tests\nDecision key: tests.help-wording",
  "decision": "tests.help-wording = 1, cut-all: cut all three, keeping the usage, bad-argument, flag, environment-variable and check-name assertions.",
  "rationale": "Taken under Jon's standing delegation of 2026-11-29: \"just go with your best suggestions ... Don't prompt me except for anything major\"; chose the recommendation(s) (2026-12-16).",
  "refs": [
    "S59"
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
