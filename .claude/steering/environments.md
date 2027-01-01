# Environments

| Environment | Runs on | Backend image comes from | Status |
|---|---|---|---|
| Local | Docker Compose, http://localhost | Built locally as `local/skillpulse-backend` | In use |
| Local Kubernetes | kind cluster | Our own images, loaded with `kind load` | Planned for v2 |
| CI | GitHub Actions, push to `main` | Builds and pushes `:latest` and `:<sha>` | Needs Docker Hub secrets |
| Production | One EC2 t3.medium, us-west-2 | Pulled from Docker Hub | Out of scope: no AWS |

There is no staging environment.

## Configuration

`.env` (gitignored) is read by Compose. `.env.example` holds demo credentials on purpose; never put real ones there.

| Variable | Used by |
|---|---|
| `MYSQL_ROOT_PASSWORD` | db |
| `DB_USER`, `DB_PASSWORD`, `DB_NAME` | db and backend |
| `DB_HOST`, `DB_PORT` | In `.env.example`, but Compose hardcodes `db` and `3306` for the backend |
| `DOCKERHUB_USERNAME` | Image name of the backend service |
| `PORT` | Backend listen port; Compose sets 8080 |

`init.sql` hardcodes the database name `skillpulse`, so changing `DB_NAME` alone breaks the app.

## Local gotchas

- Compose **does not build** the backend. After a Go change, run `docker build` again and then `docker compose up -d`.
- `docker compose pull` fails for the `local/` image. That is expected; it is a deploy step.
- Ports 80 and 3306 must be free.
- `init.sql` runs only on an empty volume. Schema edits need `docker compose down -v`, which **deletes all data**: confirm with the user first.
- Frontend edits are live on refresh. `nginx.conf` edits need `docker compose restart nginx`.

## Windows

- The repo stores LF, but `core.autocrlf=true` checks files out as CRLF. `gofmt -l` then lists every Go file; that is line endings, not bad formatting. Do not reformat the repo to fix it.
- Before any `terraform apply` from Windows, make sure `terraform/user_data.sh.tpl` has LF endings. A CRLF `#!/bin/bash` line is likely to break server bootstrap (not tested here).

## CI/CD on a fork

- CI needs `DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN`. Without them it fails at login, and CD does not deploy because it requires a successful CI run.
- CD also needs `EC2_HOST`, `EC2_USER`, `EC2_SSH_KEY`.
- CI runs no tests, and there is no workflow for pull requests. Run the checks in CLAUDE.md locally.
- When deployed, Go code ships in the image; `frontend/`, `nginx/` and `docker-compose.yml` ship through `git pull` on the server; `terraform/` ships only by hand.
