---
{
  "id": 25,
  "title": "Spec draft of S63 needs an owner answer",
  "status": "decided",
  "key": "autopilot.s63-draft",
  "asked_by": "ork autopilot",
  "decided_by": "Jon Robbins",
  "recorded_by": "Claude",
  "created": "2026-12-16",
  "decided_at": "2026-12-16",
  "context": "Cutting the render golden tests for `adj context` removes a check that the CLI cover does not make. The render fixture sets context, consequences, body and refs to show they are not printed (internal/render/context_test.go:16-34). The CLI fixture sets none of them (internal/cli/context_test.go:33-48). I found no other CLI test that would fail if the output printed them; I checked this by reading, not by changing the code. The slice's own condition is that a cut stays only where the cover checks the same thing. If both golden tests are cut, the comment at internal/cli/context_test.go:144-145 also goes stale, and this slice may not edit that file.\n\nQuestion: How should S63 keep the check that adj context leaves out other record fields?\nOptions:\n1. Move the check: cut both golden tests and helpers, and set context, consequences, body and refs on a record in TestContextTextShape and TestContextJSONShape so they check none is printed\n2. Keep both: drop the context cut and leave the two golden tests and helpers as they are\n3. Cut as listed: remove both golden tests and helpers and accept that no test checks these fields are left out\nRecommend: 1 - it keeps the check in small tests and still removes the duplicated golden comparison\nDecision key: tests.context-omitted-fields",
  "decision": "tests.context-omitted-fields = 1, move the check: cut both golden tests and helpers, and have TestContextTextShape and TestContextJSONShape set context, consequences, body and refs and check none is printed.",
  "rationale": "Taken under Jon's standing delegation of 2026-11-29: \"just go with your best suggestions ... Don't prompt me except for anything major\"; chose the recommendation(s) (2026-12-16).",
  "refs": [
    "S63"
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
