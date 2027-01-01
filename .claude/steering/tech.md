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

ORM, migration tool, authentication, HTTPS, linter, database tests, frontend tooling. Each is a dependency or scope decision: ask, do not add it in passing.

## Dependency facts

- `go.mod` and `go.sum` are committed and must stay in step. The Docker build downloads exactly what they list and uses `-mod=readonly`, so it fails if they are missing or out of date.
- Run `go mod tidy` only as part of an approved dependency change, and commit both files together. Upgrades are a separate decision.
