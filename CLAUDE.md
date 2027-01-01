# SkillPulse

Skill tracker and learning log: Go + Gin API, MySQL, vanilla-JS frontend behind nginx, run with Docker Compose. Forked from a TrainWithShubham DevOps course project, so the code is deliberately simple.

## Current phase

Testing the existing app from the command line is done; findings are in project-metadata.md.

- **v1 (now): fix the approved bugs, with tests where possible.** No new features.
  - Script injection and broken buttons caused by skill names (issues 1 and 2)
  - Negative `hours` on a log and negative `target_hours` on a skill accepted (issues 3 and 8)
  - Invalid `log_date` or too-large `hours` returning 500 instead of 400 (issue 4)
  - Commit `go.sum` and make the Docker build use it
- **v2 (next): run SkillPulse on a local kind cluster**, reusing `k8s/` from the `gitops` branch. See structure.md. All other known issues wait until v2. Do not start v2 work during v1.
- **No AWS** in either phase: no EC2, no EKS.

v1 ships as two separate PRs: steering files first, then bug fixes plus `go.sum`. Do not mix them.

## Working rules

1. **Plan first.** For any non-trivial change, show a short plan and wait for approval.
2. **Never commit to `main`.** Branch, then open a PR against the user's fork. A push to `main` starts CI, and then an EC2 deploy if CI passes.
3. **Ask before adding any dependency** (Go module, JS library, framework, container, GitHub Action).
4. **New behaviour ships with tests.** None exist yet; see coding standards for how to start.
5. **Do not push to `LondheShubham153/SkillPulse`.** It is the upstream repo. Check `git remote -v` before any push.
6. **No AWS or remote deployment.** Do not run `terraform apply` or `terraform destroy`, or set deploy secrets, unless asked.
7. When a change makes README.md, DEPLOYMENT.md or a steering file wrong, update it in the same PR.

## Everyday commands

Needs only Docker; Go and Terraform are not required on the host.

```bash
# First time: copy .env.example to .env, then set DOCKERHUB_USERNAME=local

# Build and run the local backend code (no compose edits needed)
docker build -t local/skillpulse-backend:latest ./backend
docker compose up -d

curl http://localhost/health      # {"status":"healthy"}   (PowerShell: curl.exe)
docker compose logs -f backend
docker compose down               # add -v to ALSO delete all data and re-seed
```

Vet and test the backend without installing Go or changing the repo:

```bash
docker run --rm -v "${PWD}/backend:/src:ro" -v skillpulse-gomod:/go/pkg/mod -v skillpulse-gobuild:/root/.cache/go-build golang:1.26-alpine sh -c "cp -r /src /app && cd /app && go mod tidy && go vet ./... && go test ./..."
```

In Git Bash, prefix that command with `MSYS_NO_PATHCONV=1`.

## Steering files

- @.claude/steering/structure.md: layout, request flow, where to make each kind of change
- @.claude/steering/tech.md: stack, versions, dependencies
- @.claude/steering/environments.md: local, CI, EC2, config and secrets
- @.claude/steering/coding-standards.md: conventions per language, testing
- @.claude/steering/project-metadata.md: API contract, data model, known issues
