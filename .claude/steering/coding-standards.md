# Coding standards

Taken from the existing code. Match it; do not restyle files you are not changing.

## Go

- `gofmt` formatting. Imports: standard library first, blank line, then the rest.
- Handlers are exported functions `VerbNoun(c *gin.Context)`, grouped by resource in `handlers/`.
- Request bodies get their own `...Request` struct in `models/` with `binding` tags. JSON keys are `snake_case`. Limits must match the column in `mysql/init.sql`, so bad input returns 400 rather than a MySQL error.
- Parse with `c.ShouldBindJSON`; check every error and return straight after writing the response.
- SQL is raw, with `?` placeholders. **Never** build SQL from input with string formatting.
- `defer rows.Close()` after every query. Start lists as `[]T{}` so empty results encode as `[]`, not `null`.
- Responses: lists and the dashboard are bare JSON; creates return 201 with `id` and `message`; errors return `{"error": "..."}` with 400, 404 or 500.

Existing shortcuts not to copy into new code: ignored `Scan` errors in `GetDashboard`, every query error reported as 404 in `GetSkill` and `CreateLog`, and raw database errors returned to the client.

## JavaScript

- Plain script, no modules. 4 spaces, single quotes, semicolons, `camelCase`.
- Pattern: API function (throws on `!res.ok`) -> event handler with `try/catch` -> `showToast` -> reload data -> render function.
- Pass all user-supplied text through `escapeHtml` before `innerHTML`.
- `escapeHtml` does **not** escape quotes, so it is unsafe inside attributes. Use `data-*` ids with `addEventListener`, not inline `onclick` with text.

## HTML and CSS

- `kebab-case` ids and classes. Use the variables in `:root` rather than raw colours.
- Check every visual change in both themes (`[data-theme="dark"]`).

## SQL, YAML, Terraform

- SQL: uppercase keywords, `snake_case` names, plural tables.
- YAML: 2 spaces. Actions pinned to major version. Secrets only through `${{ secrets.* }}`.
- Terraform: every variable has `description` and `type`; format with `terraform fmt`.

## Testing

- Use the standard `testing` and `net/http/httptest` packages, in `*_test.go` beside the code.
- Test validation rules with `checkBinding` in `models/skill_test.go`; it needs no database. Cover the value at each limit and just past it.
- `CreateSkill` rejects bad input before touching the database, so its 400 responses are tested in `handlers/skills_test.go`.
- Everything else uses the global `database.DB` and needs a real MySQL. A mock library such as sqlmock is a new dependency: ask first.
- There is no frontend test tooling. Check UI changes in a browser and say what was checked.

## Git

- Branches: `feat/`, `fix/`, `docs/` or `chore/` plus a short name.
- Commit subjects: short, imperative, capitalised, matching the history ("Add learner-facing README").
