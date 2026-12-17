# Human checks to do

Checks that a person runs by hand. They never block a landing: a slice that passes its gates and checks lands, and its human checks are added here (owner decision 2026-11-11, adj 281). The owner usually tests after a release, and anything found becomes a fix slice.

Tick a box when the check is done, or delete the line. Write `-> SNNN` after a check that found a problem, naming the fix slice.

## S68 (run ork-20261217-062704-265f9014, 2026-12-17)

- [ ] Read the diff of the context test file: only comment lines above TestContextOutputMatchesTheGoldenFiles changed, and they no longer mention render tests building records by hand.
