<!-- ak-author -->
<p align="center">
  <a href="https://eng-amer-karim.vercel.app"><img src="author.png" width="88" height="88" alt="Eng. Amer Karim"></a><br>
  <a href="https://eng-amer-karim.vercel.app"><b>Eng. Amer Karim</b> — Senior 2027 · One Day or Day One</a>
</p>

---

# Amer Karim Study Session Optimizer

Turns "I have these subjects and this much time" into a day by day plan: every subject gets the
hours it asked for, weighted by importance, and anything with a deadline is finished before it.
Written in Go with no dependencies.

Built by **Amer Karim** for the study team.

- Live page: https://amerkarim114-hab.github.io/Amer-Karim-Study-Session-Optimizer/
- Source: https://github.com/amerkarim114-hab/Amer-Karim-Study-Session-Optimizer

## Use

```bash
go test ./...
go run ./cmd/studyplan --days 7 --hours 3 \
  --subjects "physics:3:10:5;maths:2:8:0;chemistry:1:3:2"
```

```
Amer Karim - study session optimiser
7 days at 3.0 h/day = 21.0 h capacity, 21.0 h planned, 0.0 h short
  day 1: chemistry 3.00h
  day 2: physics 3.00h
  day 3: physics 3.00h
  day 4: physics 3.00h
  day 5: physics 1.00h, maths 2.00h
  day 6: maths 3.00h
  day 7: maths 3.00h
totals
  physics      target  10.0  planned  10.0  short   0.0
  maths        target   8.0  planned   8.0  short   0.0
  chemistry    target   3.0  planned   3.0  short   0.0
```

`--subjects` is `name:weight:target:deadline`, separated by `;`. Deadline `0` means none, otherwise
it is the day number the subject must be finished by. `--json` returns the whole plan.

## The rules it follows

1. **Allocation by weight, capped by target.** Hours are split in proportion to weight and a subject
   never gets more than it asked for; hours freed by a satisfied subject are redistributed.
2. **Earliest deadline first.** Each day is filled in deadline order, which is why the example gives
   chemistry the whole first day: it is due on day 2.
3. **Never after the deadline.** No subject is scheduled past its deadline.
4. **Honest shortfall.** When capacity is smaller than demand the planner fills what it can and
   reports the shortfall per subject instead of compressing hours to pretend everything fits.
5. **Idle time is reported** rather than filled with invented work.
6. **Deterministic.** The same request always produces the same plan, which is what makes it testable.

## Tests

`go test ./...` covers capacity and demand accounting, the daily capacity never exceeded, targets
never exceeded, deadlines respected, a tighter capacity giving the right shortfall and the right sum
of per-subject shortfalls, weighted allocation (3:1 gives 4.5 h and 1.5 h in a 6 h day), determinism,
a single subject, a zero target, and every validation error (no subjects, zero days, zero or negative
hours per day, blank name, zero weight, negative target, a deadline outside the plan).

CI checks `gofmt`, `go vet`, the tests on Go 1.21-1.23, a full plan against its targets and
deadlines, the shortfall case, rejection of bad input, and regeneration of the demo data.

## The live page

`index.html` reads `demo_data.json`, written by `cmd/gendemo` from four real runs: a week before the
exam, the same subjects with too little time, spare capacity, and four subjects with tight deadlines.

## Limits

- One block per subject per day; no minimum session length, no breaks, no spaced repetition.
- Deadlines are day numbers, not dates; the caller maps them.
- The allocation is proportional, not a solver: it does not optimise for retention or interleaving.

## License

MIT, Copyright (c) 2026 Amer Karim. See [LICENSE](LICENSE).
