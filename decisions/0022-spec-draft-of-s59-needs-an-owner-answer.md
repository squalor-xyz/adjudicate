---
{
  "id": 22,
  "title": "Spec draft of S59 needs an owner answer",
  "status": "open",
  "key": "autopilot.s59-draft",
  "asked_by": "ork autopilot",
  "created": "2026-12-16",
  "context": "Question: Should S59 also cut the three checks of help wording and layout?\nThese are TestLintHelpAlignsTheCheckDescriptions, the flag-line loop in TestRenumberHelpAndBadArguments and the prose loop in TestImportADRHelp. The current spec leaves them to \"reviewer or owner\", while the AGENTS.md rule says a questionable test is cut. A cut adds the affected files to Files and Implement.\nOptions:\n1. cut-all: cut all three, keeping the usage, bad-argument, flag, environment-variable and check-name assertions\n2. keep-all: keep all three as they are\n3. keep-prose: cut the two layout checks and keep the import-adr prose loop, which pins that the help states the import rules\nRecommend: 1 - they pin wording or layout rather than behaviour, and the keep rule cuts questionable tests\nDecision key: tests.help-wording",
  "refs": [
    "S59"
  ],
  "history": [
    {
      "date": "2026-12-16",
      "event": "ask"
    }
  ]
}
---
