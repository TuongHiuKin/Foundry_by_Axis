# AGENTS.md — Foundry (EXE2)

Single source of truth for every coding agent. `CLAUDE.md` imports this file.

## Language rule
- This file and skill files: concise English.
- ALL user-facing output (replies, reports, questions) MUST be in Vietnamese.
- Code, test names, commit messages, branch names: English.
- UI text shown to end users and API error messages (`{"error": "..."}`): Vietnamese.

## Overview
Foundry: authors post products, the community tries them and leaves feedback per section, users report abuse, authors have a dashboard, admins moderate.
Monorepo, single owner, work tracked with GitHub issues + PRs.

| Folder | Stack | Project skill |
|---|---|---|
| `BE/` | Go 1.26, Gin, pgx v5 (PostgreSQL), JWT HS256, bcrypt | `.agents/skills/foundry-go-api/SKILL.md` |
| `FE/` | React 19, Vite, TypeScript, react-router-dom | `.agents/skills/foundry-react-page/SKILL.md` |
| `Mobile/` | React Native + Expo SDK 58, Expo Router, TS, EAS build | `.agents/skills/foundry-expo-mobile/SKILL.md` |
| root | `Dockerfile`, `render.yaml`, `docker-compose.yml` | `.agents/skills/foundry-deploy/SKILL.md` |

Architecture, data model, auth: `.agents/skills/foundry-project/SKILL.md` (read first).

## Architecture tree
```
BE/            Go server: /api/* JSON + serves built FE from ./web
  main.go      env config + ALL routes (setupRoutes) — hot file
  db.go        pgxpool + runs schema.sql at startup
  schema.sql   idempotent DDL — hot file
  auth.go products.go feedback.go reports.go admin.go helpers.go static.go
  votes.go notifications.go users.go images.go
  versions.go (changelog) leaderboard.go reputation.go (points, badges) missions.go
  badge.go (embeddable SVG badge) aisummary.go (AI feedback summary, OpenAI-compatible)
FE/src/        api.ts (types + fetch helper), auth.ts, AuthProvider.tsx, App.tsx (routes — hot file), pages/, index.css
Mobile/        Expo app: src/app/ (routes), src/lib/ (api.ts, auth.tsx, token.ts), src/components/, __tests__/, eas.json
docs/          product, architecture, adr, api, testing
.agents/       skills/ (portable + foundry-*), routing.md
.claude/skills mirror of .agents/skills for Claude Code
.local/        local-only, gitignored (queue, reports, screenshots)
```

## Commands (run each as a separate step, no chaining)
| Purpose | Command | Dir |
|---|---|---|
| Start PostgreSQL | `docker compose up -d` (host port **5433**) | root |
| Restore FE deps | `npm ci` | FE |
| Build BE | `go build ./...` | BE |
| Vet BE | `go vet ./...` | BE |
| Format check BE | `gofmt -l .` (must print nothing) | BE |
| Unit tests BE | `go test ./...` (needs env `TEST_DATABASE_URL`, else DB tests skip) | BE |
| Build FE (tsc + vite) | `npm run build` | FE |
| Lint FE | `npm run lint` | FE |
| Unit tests FE (Vitest) | `npm test` | FE |
| E2E tests (Playwright) | `npm run test:e2e` | FE |
| Screenshots | `npm run screenshot` (reads `<LOCAL_DIR>/screenshots/request.json`) | FE |
| Run BE | `go run .` (needs env, see `BE/.env.example`) | BE |
| Run FE dev | `npm run dev` → http://localhost:5173, proxies `/api` to :8080 | FE |
| Restore Mobile deps | `npm ci` | Mobile |
| Typecheck Mobile | `npm run typecheck` | Mobile |
| Lint Mobile | `npm run lint` | Mobile |
| Unit tests Mobile (Jest) | `npm test` | Mobile |
| Run Mobile dev | `npx expo start` (scan QR with Expo Go) | Mobile |
| Android build (AAB) | `eas build -p android --profile production` | Mobile |
| Docker image | `docker build -t foundry .` | root |

Env vars for BE: `DATABASE_URL`, `JWT_SECRET`, `ADMIN_EMAIL` (registering with this email → admin), `PORT` (default 8080). Optional AI summary: `AI_BASE_URL` (OpenAI-compatible, e.g. `https://host/v1`; empty → feature off), `AI_API_KEY`, `AI_MODEL` (default `deepseek-chat`). Optional Google sign-in: `GOOGLE_CLIENT_ID` (OAuth web client ID; empty → button hidden). Endpoints `GET /api/auth/google/config`, `POST /api/auth/google` (`google.go`, verifies ID token via Google tokeninfo, links accounts by email).

## Tests
| Level | Framework | Folder | Command (dir) |
|---|---|---|---|
| BE unit/API | `go test` + `net/http/httptest` | `BE/*_test.go` | `go test ./...` (BE) |
| FE unit | Vitest (node env) | `FE/src/**/*.test.ts(x)` | `npm test` (FE) |
| Mobile unit/screen | Jest + jest-expo + React Native Testing Library | `Mobile/__tests__/` | `npm test` (Mobile) |
| E2E | Playwright (`FE/playwright.config.ts`) | `FE/tests/e2e/` | `npm run test:e2e` (FE) |
| Screenshot suite | Playwright, tag `@screenshot` | `FE/tests/e2e/screenshot.spec.ts` | `npm run screenshot` (FE) |

- Test folders (locked during GREEN/REFACTOR): `BE/*_test.go`, `BE/testdata/`, `FE/src/**/*.test.ts(x)`, `FE/tests/e2e/`, `FE/playwright.config.ts`, `Mobile/__tests__/`.
- Databases: `docker compose up -d` creates `foundry`, `foundry_test`, `foundry_e2e` (init script `BE/testdata/init-db.sql`, runs only on a fresh volume).
- BE tests: `newTestServer(t)` in `BE/testhelpers_test.go` truncates all tables and builds the router; skips when `TEST_DATABASE_URL` is unset. Set it to `postgres://foundry:foundry@localhost:5433/foundry_test?sslmode=disable`. Never point it at a real database.
- E2E: Playwright `webServer` starts BE (`go run .` in `BE/`, port 8080, DB `foundry_e2e`, `ADMIN_EMAIL=admin@e2e.test`) and FE dev (port 5173). PostgreSQL must be running. E2E DB is not wiped: use `uniqueEmail()` / unique titles from `FE/tests/e2e/helpers.ts`.
- Env overrides: `E2E_DATABASE_URL`, `E2E_BASE_URL`, `PW_CHANNEL=chrome` (use installed Chrome instead of Playwright browsers).
- Playwright browsers: user installs once with `npx playwright install chromium` (agents never install).
- LOCAL_DIR = <main repo>/.local, resolved via `git rev-parse --path-format=absolute --git-common-dir` (works from worktrees). Playwright results, report and screenshots go there.

## Screens (FE routes)
`/` home + search/tag filter + sort by votes (new authors appear after giving 3 feedbacks; search always finds) · `/products/:id` detail + vote + feedback (replies, status, writer badges) + trial missions + AI feedback summary + changelog + report + embed badge (author) · `/top` weekly product leaderboard + top contributors · `/login` · `/register` · `/products/new` · `/products/:id/edit` · `/dashboard` (login, profile form, feedback-for-feedback progress) · `/notifications` (login) · `/u/:id` public profile (points, badges) · `/admin` (admin)

## Conventions
1. Keep code simple and readable: the owner is learning Go. No ORM, no repository/service layers, no DI, no new frameworks without approval.
2. SQL always parameterized (`$1, $2`). Never build SQL from user input.
3. Schema changes only in `BE/schema.sql`, idempotent (`IF NOT EXISTS`, `ADD COLUMN IF NOT EXISTS`). Never drop tables/columns holding data.
4. JSON fields snake_case. Errors: `{"error": "<Vietnamese>"}` with correct status (400/401/403/404/409/429/500 via `serverError`). Empty lists → `[]`.
5. FE calls the server only through `api()` / `post()` in `FE/src/api.ts`; keep TS types in sync with BE JSON.
6. Comments in code: Vietnamese, only where logic is not obvious.
7. Before handing off for review: `.agents/skills/foundry-before-review/SKILL.md`.

## Git
- Branch per task: `feat/<issue-id>-<slug>` or `fix/<issue-id>-<slug>`; PR into `main`; the owner merges. Never push to `main`, never force push, never merge.
- Commit format: see `.agents/skills/run-tests/SKILL.md`.

## Do not touch
- Secrets: `.env`, Neon connection string, `JWT_SECRET` — never commit or print.
- `render.yaml` service name/region, `Dockerfile` stage layout — only via `foundry-deploy` skill.
- `.local/` — never commit.
