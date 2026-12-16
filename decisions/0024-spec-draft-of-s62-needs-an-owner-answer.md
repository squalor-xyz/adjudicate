---
{
  "id": 24,
  "title": "Spec draft of S62 needs an owner answer",
  "status": "decided",
  "key": "autopilot.s62-draft",
  "asked_by": "ork autopilot",
  "decided_by": "Jon Robbins",
  "recorded_by": "Claude",
  "created": "2026-12-16",
  "decided_at": "2026-12-16",
  "context": "Question: What happens to the two commands tests listed as Questionable?\nThe project's AGENTS.md says a test that is questionable or repeats another level's check is cut (ork adj 1116), but the slice leaves both of these uncut. TestFitContextMeasuresLogarithmically guards only a cost. TestCheckInputAcceptsAQuery is the test named here for padded and one-character queries.\nOptions:\n1. keep-both: leave both tests as they are; the Files list and the cuts stand as drafted.\n2. cut-cost-only: also cut TestFitContextMeasuresLogarithmically and keep the query test.\n3. cut-both: also cut both tests, accepting that the padded and one-character query cases lose their named test.\nRecommend: 2 - a cost check guards no wrong result, while the query test guards against refusing a valid query.\nDecision key: tests.questionable-cuts",
  "decision": "tests.questionable-cuts = 2, cut-cost-only: also cut TestFitContextMeasuresLogarithmically and keep TestCheckInputAcceptsAQuery.",
  "rationale": "Taken under Jon's standing delegation of 2026-11-29: \"just go with your best suggestions ... Don't prompt me except for anything major\"; chose the recommendation(s) (2026-12-16).",
  "refs": [
    "S62"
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
