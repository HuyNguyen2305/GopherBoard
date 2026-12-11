---
description: Every-3-steps checkpoint. Run the design review and code review skills, fix findings, log them.
---

Run the GopherBoard review checkpoint (CLAUDE.md, rule 1).

1. Read `progress.md` and find the last logged review. Collect the steps
   finished since then.
2. Get the diff since that review: `git diff` plus `git log --oneline` for
   commits made since then.
3. If any UI (frontend/) or architecture changed, run the **design review**
   skills listed in CLAUDE.md rule 1 (`impeccable`, `ui-ux-pro-max`,
   `emil-design-eng`, `design-taste-frontend`) on it.
4. Run the **code review** skill (`ponytail:ponytail-review`) on the diff, then
   the dead-code / dead-file check (`ponytail:ponytail-audit`). The audit only
   reports; ask before deleting anything it flags.
5. Fix the findings that are real bugs or clear design problems. List any you
   chose not to fix and why.
6. Re-run the checks: `go vet ./... && go test -race ./...` in backend/,
   `npm run lint && npm run build` in frontend/.
7. Add a row to the Reviews table in `progress.md` (date, skill, findings,
   fixed). Add anything a future session should know to `memory.md`.

$ARGUMENTS
