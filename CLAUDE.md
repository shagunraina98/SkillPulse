# SkillPulse

Skill tracker and learning log: Go + Gin API, MySQL, vanilla-JS frontend behind nginx, run with Docker Compose. Forked from a TrainWithShubham DevOps course project, so the code is deliberately simple.

## Current phase

- **v1 (now):** run and verify the existing app from the command line. Fix only what the user approves. No new features.
- **v2:** not planned yet. Scope is the user's decision once v1 is done; do not build ahead for it.

## Working rules

1. **Plan first.** For any non-trivial change, show a short plan and wait for approval.
2. **Never commit to `main`.** Branch, then open a PR against the user's fork. A push to `main` starts CI, and then an EC2 deploy if CI passes.
3. **Ask before adding any dependency** (Go module, JS library, framework, container, GitHub Action).
4. **New behaviour ships with tests.** None exist yet; see coding standards for how to start.
5. **Do not push to `LondheShubham153/SkillPulse`.** It is the upstream repo. Check `git remote -v` before any push.
6. **No deployment for now.** Do not run `terraform apply` or `terraform destroy`, or set deploy secrets, unless asked.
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
