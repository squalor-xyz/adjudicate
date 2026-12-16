---
{
  "id": 26,
  "title": "Spec draft of S65 needs an owner answer",
  "status": "decided",
  "key": "autopilot.s65-draft",
  "asked_by": "ork autopilot",
  "decided_by": "Jon Robbins",
  "recorded_by": "Claude",
  "created": "2026-12-16",
  "decided_at": "2026-12-16",
  "context": "AGENTS.md says a questionable test is cut, but the current spec leaves these three to \"the reviewer or owner\". The earlier decisions (adj 22 and adj 24) name other tests. The key below is new so that two decided records do not share one, which adj lint reports as a key conflict.\n\nQuestion: Should S65 also cut the three tests that pin message and docs wording?\nThe tests are TestJSONFailuresKeepTheirStderrText, TestDocsDescribeThePinAndItsRefusal and TestLintTextFormatIsStatedWithTheIDZeroException.\nOptions:\n1. cut-all: cut all three\n2. keep-all: keep all three as they are\n3. keep-stderr: cut the two docs and usage wording tests and keep the exact stderr test\nRecommend: 1 - they pin message text that AGENTS.md says is not frozen, or wording that guards no behaviour, and the keep rule cuts questionable tests\nDecision key: tests.cli-wording-cuts",
  "decision": "Option 1, cut-all: S65 also cuts TestJSONFailuresKeepTheirStderrText, TestDocsDescribeThePinAndItsRefusal and TestLintTextFormatIsStatedWithTheIDZeroException.",
  "rationale": "Recommended option, taken under Jon's 2026-11-29 delegation of routine questions (session 2026-12-16); follows the AGENTS.md rule that a questionable test is cut.",
  "refs": [
    "S65"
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
