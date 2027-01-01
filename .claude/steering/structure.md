# Project structure

```
backend/
  main.go              Routes and server start
  handlers/            skills.go, logs.go, dashboard.go (also /health)
  models/skill.go      All structs: entities and request bodies
  database/db.go       Global `database.DB`, connect with 30 retries, env config
  Dockerfile           Multi-stage build; dependencies come from go.mod and go.sum
frontend/              index.html, css/style.css, js/app.js (no build step)
nginx/nginx.conf       Static files + proxy of /api/ and /health to backend:8080
mysql/init.sql         Schema and seed data
docker-compose.yml     db, backend, nginx
terraform/             One EC2 box, run by hand from a laptop
.github/workflows/     ci.yml (build + push image), cd.yml (SSH deploy)
README.md              Learner-facing overview
DEPLOYMENT.md          AWS runbook and the rationale for each decision
```

## Request flow

Browser -> nginx :80 -> static files, or `/api/*` -> backend :8080 -> handler -> SQL on `database.DB` -> MySQL.

There is no service or repository layer: handlers contain the SQL. Follow that pattern unless a refactor is approved.

## Where to make a change

| Change | Touch |
|---|---|
| New endpoint | `main.go` route, `handlers/`, `models/`, then `js/app.js` and the README API table |
| New column | `mysql/init.sql`, `models/`, every SELECT/INSERT that uses the table |
| New UI element | `index.html` or a render function in `app.js`, `style.css` |
| New backend setting | `getEnv` in Go, `.env.example`, **and** `environment:` in `docker-compose.yml` |

## The `gitops` branch

Upstream's `gitops` branch is a separate Kubernetes variant (EKS, ArgoCD, Prometheus/Grafana). Its manifests are not on `main`. Do not merge the branch.

**v2 reuses its `k8s/` folder on a local kind cluster.** Leave `terraform-eks/`, `argocd/` and `observability/` behind unless asked. What to know before planning v2 (read from the manifests, not yet run):

- Deployments use `trainwithshubham/skillpulse-*:latest` with `imagePullPolicy: Always`, so unchanged they run **upstream's images, not our fixed code**. Use our own image names, `kind load docker-image`, and `imagePullPolicy: IfNotPresent`.
- The frontend runs from an image that contains the static files and nginx config. Its `frontend/Dockerfile` exists only on `gitops` and builds from the repo root.
- The frontend is a NodePort on 30080. kind needs an `extraPortMappings` entry for it, or use `kubectl port-forward`.
- MySQL uses `emptyDir`: data is lost and re-seeded whenever its pod is replaced.
- `k8s/mysql/configmap-init.yaml` is a copy of `mysql/init.sql`. Schema changes must go in both.
