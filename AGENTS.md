# NeedCode — Agent Instructions

Personal Go practice platform ("Phòng tập Go cá nhân"): DSA Golang (87 units) + Build Your Own Database From Scratch in Go (15 overlay milestones), packaged as a single Go 1.27 binary + Linux Docker (`golang:1.27-bookworm`).

## Source of Truth
- **Master Design Spec (v4.1):** `docs/superpowers/specs/2026-12-01-needcode-platform-design.md` (includes Appendix A: exact 81-problem tags, 14-Pattern DAG, 4-level hint rubric, SRS seeds, and UX contract).
- **Plan 1 (Core Platform — 14 Tasks):** `docs/superpowers/plans/2026-12-01-plan-1-core-platform.md`
- **Plan 2 (Track 1: DSA Golang — 17 Tasks):** `docs/superpowers/plans/2026-12-01-plan-2-dsa-track.md`
- **Plan 3 (Track 2: Build Your Own DB — 8 Tasks):** `docs/superpowers/plans/2026-12-01-plan-3-byo-db-track.md`
- **Book Reference (Chapters 00–14, Vietnamese):** `docs/references/Build-Your-Own-Database-From-Scratch-in-Go.vi.epub`

## Cloud Remote VM Toolchain Preflight
Before executing any task on a fresh Linux cloud VM:
1. Check `go version`. This repo standardizes on **Go 1.27** (`go 1.27` in `go.mod` and `content/go.mod`) and `gopls@v0.24.0`. If the VM has an older Go toolchain, install Go 1.27.x and `go install golang.org/x/tools/gopls@v0.24.0` first.
2. Check `node -v` (22+) and `pnpm -v` (install `pnpm` via `corepack enable` or `npm i -g pnpm` if missing).
3. Ensure `gcc` / `libc6-dev` is installed so `go test -race` works.

## Hard Rules
- Strictly **zero emojis** anywhere (UI, code, comments, logs, JSON, commit messages, docs).
- **100% natural Vietnamese** user-facing UI and learning prose (keeping idiomatic Go/CS terms).
- `content/` is a zero-dependency nested Go 1.27 module (`module needcode/content`, stdlib only). Never modify `content/manifest/schema.go` during Plan 2 or Plan 3.
- Never commit `web/dist/` (production builds use `go build -tags embedweb`).
- Plan 2 (`content/tracks/dsa/validate_test.go`) and Plan 3 (`content/tracks/byo-db/validate_test.go`) are isolated and unblock immediately after Plan 1 Task 8.
- **Definition of done:** `make check` must pass with exit code 0 before claiming completion (and `NEEDCODE_CALIBRATE=1 go -C content test ./tracks/dsa` for Plan 2 perf calibration).
