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
| Local Kubernetes (v2) | kind, kubectl | Both installed on the user's machine; not used on `main` yet |

## Deliberately absent

ORM, migration tool, authentication, HTTPS, linter, test suite, frontend tooling. Each is a dependency or scope decision: ask, do not add it in passing.

## Dependency facts

- **No `go.sum` is committed**, and `go.mod` lists direct dependencies only. The Dockerfile runs `go mod tidy` to fill the gap, so builds need network access and are not fully reproducible.
- **Approved for v1:** commit `go.sum` (with the matching tidied `go.mod`) in the bug-fix PR, and make the Docker build use it. The Dockerfile must stop running `go mod tidy`, which can rewrite both files; copy them in, run `go mod download`, and build with `-mod=readonly`.
- Keep the current dependency versions when generating `go.sum`. Upgrades are a separate decision.
- That PR must also update this section and the `go mod tidy` mentions in CLAUDE.md, structure.md and README.md.
