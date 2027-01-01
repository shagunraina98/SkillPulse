# Project metadata

- **Upstream:** https://github.com/LondheShubham153/SkillPulse (course by TrainWithShubham)
- **Go module:** `github.com/trainwithshubham/skillpulse` (keep this path in imports, even on a fork)
- **Licence:** no licence file in the repo

## API

| Method | Path | Success | Notes |
|---|---|---|---|
| GET | `/api/skills` | 200, array | Each has `total_hours`; newest first |
| POST | `/api/skills` | 201 | `name` required; `category`, `target_hours` optional |
| GET | `/api/skills/:id` | 200, `{skill, logs}` | Logs newest first |
| DELETE | `/api/skills/:id` | 200 | Cascades to logs |
| POST | `/api/skills/:id/log` | 201 | `hours`, `log_date` required; `notes` optional |
| GET | `/api/dashboard` | 200 | `total_skills`, `total_hours`, `total_logs`, `top_skill` |
| GET | `/health` | 200 or 503 | Pings the database |

`log_date` goes in as `2026-08-16` and comes back as `2026-08-16T00:00:00Z`. There are no update endpoints and no pagination.

## Data model

- `skills`: `id`, `name` VARCHAR(100), `category` VARCHAR(50), `target_hours` INT, `created_at`
- `learning_logs`: `id`, `skill_id` -> `skills.id` ON DELETE CASCADE, `hours` DECIMAL(4,1), `notes`, `log_date` DATE, `created_at`

Seed data: 5 skills, 9 logs, 16 hours, top skill Docker.

## Known issues

Found 2027-01-01. None fixed yet. **v1** rows are approved; **v2** rows are not to be touched in v1. Remove a row in the PR that fixes it.

| # | Phase | Issue | Where | Evidence |
|---|---|---|---|---|
| 1 | v1 | A skill name containing `'` (e.g. `O'Reilly`) breaks its Log Session button; a crafted name can run script (stored XSS) | `app.js` `renderSkills` | Syntax error reproduced in Node |
| 2 | v1 | `top_skill`, also a skill name, is put into `innerHTML` unescaped (stored XSS) | `app.js` `renderStats` | Read from code |
| 3 | v1 | Negative `hours` on a log are accepted | `models/skill.go` | Reproduced, 201 |
| 4 | v1 | Invalid `log_date`, or `hours` of 1000, returns 500 with the raw MySQL error instead of 400 | `handlers/logs.go` | Reproduced |
| 5 | v2 | Dashboard query errors are ignored, so a failure shows as zeros with 200 | `handlers/dashboard.go` | Read from code |
| 6 | v2 | The log form's default date is UTC, so it can be a day off locally | `app.js` `openLogModal` | Read from code |
| 7 | v2 | DEPLOYMENT.md section 4 lists a `chapters/` folder that does not exist | `DEPLOYMENT.md` | Checked |
| 8 | v1 | Negative `target_hours` on a skill is accepted | `models/skill.go` | Reproduced, 201 |
