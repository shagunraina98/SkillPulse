# Tech stack

| Layer | Technology | Version on `main` |
|---|---|---|
| API | Go, Gin | Go 1.26, gin v1.9.1 |
| DB driver | go-sql-driver/mysql via `database/sql` | v1.8.1 |
| Database | MySQL | 8.4 |
| Frontend | HTML, CSS, JavaScript | No framework, packages or build |
| Web server | `nginx:alpine` | Floating tag |
| Runtime image | Alpine | 3.23 |
| Infrastructure | Terraform; aws and tls providers | >= 1.6; ~> 6.0 and ~> 4.0 |
| CI/CD | GitHub Actions, Docker Hub | Actions pinned to major version |

## Deliberately absent

ORM, migration tool, authentication, HTTPS, linter, test suite, frontend tooling. Each is a dependency or scope decision: ask, do not add it in passing.

## Dependency facts

- **No `go.sum` is committed**, and `go.mod` lists direct dependencies only. The Dockerfile runs `go mod tidy` to fill the gap, so builds need network access and are not fully reproducible.
- Running `go mod tidy` in `backend/` edits `go.mod` and creates `go.sum`. Do not commit that as a side effect; it is a separate decision.
