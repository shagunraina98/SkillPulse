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

Input limits (anything else returns 400): `name` up to 100 characters, `category` up to 50, `target_hours` 0 to 2147483647, `hours` 0.1 to 24, `log_date` a real `YYYY-MM-DD` date.

`log_date` goes in as `2026-08-16` and comes back as `2026-08-16T00:00:00Z`. There are no update endpoints and no pagination.

## Data model

- `skills`: `id`, `name` VARCHAR(100), `category` VARCHAR(50), `target_hours` INT, `created_at`
- `learning_logs`: `id`, `skill_id` -> `skills.id` ON DELETE CASCADE, `hours` DECIMAL(4,1), `notes`, `log_date` DATE, `created_at`

Seed data: 5 skills, 9 logs, 16 hours, top skill Docker.

## Known issues

Found 2027-01-01. These wait for v2. When one is fixed, move it to the list below.

| # | Issue | Where | Evidence |
|---|---|---|---|
| 5 | Dashboard query errors are ignored, so a failure shows as zeros with 200 | `handlers/dashboard.go` | Read from code |
| 6 | The log form's default date is UTC, so it can be a day off locally | `app.js` `openLogModal` | Read from code |
| 7 | DEPLOYMENT.md section 4 lists a `chapters/` folder that does not exist | `DEPLOYMENT.md` | Checked |

## Fixed in v1

| # | Issue | Fix |
|---|---|---|
| 1 | A skill name containing `'` broke its Log Session button or ran script | Button carries only the skill id; `app.js` looks up the name |
| 2 | The Top Skill card ran script from a skill name | `escapeHtml` in `renderStats` |
| 3, 8 | Negative `hours` and `target_hours` were accepted | Minimums in `models/skill.go` |
| 4 | Invalid `log_date`, or too-large `hours` or `target_hours`, returned 500 | Date format and maximums in `models/skill.go` |
| 9 | `name` over 100 or `category` over 50 characters returned 500 | Length limits in `models/skill.go` |
