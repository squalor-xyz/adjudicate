---
{
  "id": 23,
  "title": "Spec draft of S60 needs an owner answer",
  "status": "decided",
  "key": "autopilot.s60-draft",
  "asked_by": "ork autopilot",
  "decided_by": "Jon Robbins",
  "recorded_by": "Claude",
  "created": "2026-12-16",
  "decided_at": "2026-12-16",
  "context": "The project rule in `AGENTS.md` says a questionable or repeated test is cut (ork adj 1116). The current S60 text keeps this one as \"Questionable\" and says to cut it only if the reviewer agrees. Its ID of 4 is covered by TestNextID and the \"no sibling gives 0\" case of TestSiblingFloor. Its check that the worktree list runs is covered by TestCreateTakesAnIDPastTheSiblings, which can only get ID 8 if the list ran. The draft leaves the test in place. If you choose Cut, it becomes a thirteenth removal in Implement and Check, and `internal/store/siblings_test.go` is already in Files.\n\nQuestion: Cut TestCreateWithoutSiblingsTakesTheNextLocalID?\nOptions:\n1. Cut: remove it, since other tests cover both of its assertions and the keep rule cuts repeats.\n2. Keep: leave it as a direct check of Create with no sibling worktrees.\nRecommend: 1 - both assertions are covered elsewhere, so the project's keep rule applies.\n\nThe S60 Git section, which this draft does not rewrite, says the work goes on branch S58 in `.worktrees/S58` and is committed with S58. `slicer show S58` reports S58 as done, and its commit 6756a52 changes no file in `internal/store`. That section needs a new destination before the work is implemented.\n\nQuestion: Where does the S60 change land now that S58 is done?\nOptions:\n1. Own branch: a new S60 branch and worktree under `.worktrees/`, committed after the gate passes if you ask for a commit.\n2. Shared branch: one branch for the remaining S58 children, committed together.\nRecommend: 1 - it keeps this test-only change reviewable by itself.",
  "decision": "Question 1 = 1, cut TestCreateWithoutSiblingsTakesTheNextLocalID. Question 2 = 1, own branch: a new S60 branch and worktree under .worktrees/.",
  "rationale": "Taken under Jon's standing delegation of 2026-11-29: \"just go with your best suggestions ... Don't prompt me except for anything major\"; chose the recommendation(s) (2026-12-16).",
  "refs": [
    "S60"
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
