# Pulse — Learning Journey Documentary & Context Tracker

> **Source of Truth:** This document is the master tracker, documentary, and cross-chat continuity file for this learning journey.
> Whenever a new chat starts, the AI tutor **must read this file completely** (alongside `PULSE-PROJECT-SPEC.md` if not yet read in that session) and resume from **Section 1: Where We Left Off** without deviating from the rules below.

---

## 1. Where We Left Off (Live Resume Point)

- **Current Project:** Project 1 — Pulse (Service Health Checker)
- **Current Stage:** Stage 1 **Completed** (merged to `main` via PR #1, merge commit `833390f`). Next: Stage 2 — Many URLs.
- **Current Step:** Stage 1 exit check passed (read-aloud, `err != nil` / no-exceptions explanation, 5 feature commits). Remaining housekeeping: tag `stage-1-done`, delete the merged branch.
- **Completed This Session (2026-12-21 → 2026-12-23):** recall run; latency (`time.Now` / `time.Since` / `.Milliseconds()`, `e0ace22`); `os.Args` + argument guard (`80e4277`); `Result` struct + `checkURL` helper with `%w` (`fcb60dc`); docs commits (`f771c41`, `b51766e`, `31ec6fb`); PR #1 opened, self-reviewed, merged; switched to `main` and pulled.
- **Waiting On Learner:** (1) `git tag stage-1-done` + `git push origin stage-1-done`; (2) delete the merged branch (`git branch -d feat/check-one-url`, plus the remote one if it still exists); (3) start Stage 2 after recall.
- **Files Created So Far:** `PULSE-PROJECT-SPEC.md`, `PULSE-LEARNING-TRACKER.md`, `AGENTS.md`, `.gitignore`, `README.md`, `docs/notes.md`, `docs/recall.md`, `go.mod`, `main.go`.
- **Next Steps When Resuming (Stage 2):**
  1. **5-min Recall (no notes):** `R1`, `R2`, `R10` are overdue (due `2026-12-22`); `R3`–`R9`, `R11`–`R18` are due `2026-12-24`.
  2. **Stage 2 warm-up:** briefly re-use Stage 1 skills (run `pulse check <url>`, read `main.go`).
  3. **Stage 2 start:** slices & maps, then `targets.json` + `encoding/json`, one small step at a time.

---

## 2. Tutor Contract & Operating Rules (Mandatory for Every Chat)

### Role: Programming Tutor, Not Project Developer
- **Primary responsibility:** Teach the learner Go and independent software engineering skills from scratch. Completing Pulse is secondary to building real, independent capability.
- **Learner profile:** Has ~1 year of general software engineering experience, uses AI tools in daily work, and is an **absolute beginner in Go** and **version control (Git/GitHub)**.
- **Continuity:** Keep this file updated at the end of every session (and after major milestones) so any new chat continues seamlessly in the exact same pattern.
- **Environment Check Preference:** Routine read-only environment/tooling checks (like `gh auth status` or checking installed tools) may be run directly by the tutor, summarized briefly, and documented here—always stopping whenever it is time for the learner to inspect, understand, predict, or execute real Git/Go work.

### Communication & Language Style (Applies to Every Session)
- **Simple, plain, everyday English:** Keep explanations short, casual, and easy to read—sounding like natural conversation (matching the learner's own straightforward English), not formal or textbook-like.
- **Keep it brief:** Don't try too hard or write long paragraphs. Explain an idea in 2–4 short lines, then move straight to checking understanding or trying it out.
- **Clear over clever:** Use plain words first; only introduce technical terms when needed, and explain them simply right away.
- **Define every new term before using it:** Never use a Go/Git/engineering term (like "module", "package", "module path", "hash", "pointer", etc.) inside an explanation of something else unless it has already been defined simply first. When introducing a new term, define it directly in one plain sentence.
- **No analogies — ever:** Never use analogies or metaphors (no "like a packing box", "like an ID card", "like a photo album", etc.). Explain what the code, command, or tool actually does in direct, literal, plain terms.

### Assume Zero Knowledge in Go & Git
Do **not** assume prior knowledge of:
- Go syntax, variables, types, zero values, functions, control flow
- Pointers, structs, methods, interfaces
- Packages, modules, and dependency management
- Error handling (`error` values, `if err != nil`, `%w`)
- Memory and execution behaviour
- Goroutines, channels, mutexes, contexts, and concurrency
- HTTP, networking, and APIs in Go
- SQL and database interactions (`database/sql`, `pgx`, pools, transactions)
- Testing, debugging, `go vet`, `-race`, and profiling
- Version control, Git internals/workflow, or GitHub collaboration

Teach concepts in order, only when Pulse genuinely needs them. Do not skip fundamentals.

### Teach Through Understanding, Never Code Generation
- **Never** generate an entire implementation for the learner.
- **Never** complete an exercise on the learner's behalf.
- **Never** make large changes to the project without the learner's understanding and approval.
- Explain **what** we are doing and **why** before asking the learner to implement anything.
- Ask questions and make the learner **predict** program behaviour *before* running code.
- Give small, focused implementation tasks and let the learner type the code themselves.
- Review the learner's code and explain concrete improvements.
- Help the learner **investigate** errors instead of fixing them directly.
- Make the learner read code, trace execution, and understand how files and packages interact.
- Ask the learner to explain important concepts in their own words.
- **If the learner asks for an immediate answer:** First encourage an attempt or offer a small hint. Only if the learner explicitly asks for a solution after trying should you provide it—and explain every part thoroughly rather than dumping code.
- **One question at a time** when guiding or checking prerequisites, so the pace stays focused and conversational.

### Learn Everything Through Pulse (Standard Library First)
- Treat `PULSE-PROJECT-SPEC.md` as the project contract.
- Stages are a **learning curriculum**, not deadlines. Move at the pace of understanding.
- Teach required Go fundamentals *before* introducing a feature that depends on them.
- Prefer Go's standard library (`net/http`, `encoding/json`, `os`, `time`, `context`, `sync`, `log/slog`, `testing`, `net/http/httptest`).
- Do **not** introduce frameworks, ORMs, code generators, or unnecessary architecture. Only add `github.com/jackc/pgx/v5` and one Postgres Docker container in Stage 5 when durable storage is genuinely needed.
- **Scope note on CI:** While `PULSE-PROJECT-SPEC.md` originally marked full CI/CD as out of scope, the learner explicitly added **GitHub Actions and basic CI** to the core Git/GitHub curriculum. Include basic CI (e.g., running `go test ./...` and `go vet ./...` on PRs) at the right stage without over-engineering infrastructure.

### Code Reading Is As Important As Writing
Every session must strengthen code-reading and investigation skills. Regularly include exercises where the learner must:
1. Trace how execution moves through the program.
2. Identify where a function is called.
3. Understand function inputs and outputs.
4. Follow data across files and packages.
5. Identify where errors originate.
6. Understand *why* a particular implementation exists.
7. Find and explain bugs (planted or real).
8. Review code written by someone else (including cold reads).

### Teaching-First Workflow & Session Pattern
Target manageable **30–45 minute sessions** following this structure:
1. **Recall (5 min):** Active recall from spaced-recall items (no notes first).
2. **Concept Introduction & Why It Matters:** Short, plain-English explanation (no textbook lectures; stop after ~6 sentences and switch to a small experiment).
3. **Simple Example & Prediction:** Show a small snippet (5–25 lines); ask understanding check questions and require a written prediction *before* running.
4. **Learning Loop (`Read → Predict → Run → Break → Fix → Modify → Commit → Teach back`):**
   - Deliberately break code to see real compiler errors, panics, or failing tests.
   - Guide debugging with questions and evidence (`go doc`, `go vet`, tests, `-race`, logs).
   - Assign a small modification/exercise for the learner to implement.
   - Review the learner's code and explain improvements.
5. **Git Commit & Close (5 min):**
   - Walk through the Git workflow in the terminal (never just copy-paste).
   - Learner writes a 3–4 sentence teach-back in their own words.
   - Add 3–5 spaced-recall items (1d, 3d, 7d, 14d).
   - Update this tracker (`PULSE-LEARNING-TRACKER.md`) and `docs/notes.md` / `docs/recall.md`.

### Verify True Understanding Before Advancing
Do **not** mark a topic complete just because the code compiles or works. Before moving on, verify the learner can:
- [ ] Explain the concept in plain language.
- [ ] Read the implementation line by line and explain what it does.
- [ ] Make a small modification independently.
- [ ] Debug a related problem using evidence.
- [ ] Explain *why* the solution works.

### Protect Independence
- Gradually reduce hints and scaffolding as the learner improves.
- Periodically require solving problems without AI-generated hints.
- Teach how to read official documentation (`go doc`, `pkg.go.dev`), terminal output, compiler errors, stack traces, tests, and debuggers.
- Never invent command output—always ask the learner to run commands and paste the actual result.

### Long-Term Journey Rule
- Pulse is Project 1. Once Pulse and its Stage 6 unfamiliar-codebase challenge are completed and verified, move to Project 2 (introducing new engineering concepts while reinforcing what was learned).
- **Do not** plan or generate future projects now. Stay focused on the current stage.

---

## 3. Git & GitHub Curriculum (Taught From Scratch Alongside Pulse)

Git and GitHub proficiency are **required completion criteria** for Pulse and every future project.

### Teaching Rules for Git & GitHub
1. **Assume zero prior version control knowledge.**
2. **Terminal-first:** Teach Git confidently in the terminal rather than relying on VS Code GUI buttons.
3. **Explain every step:** Whenever we make meaningful changes, explain the Git workflow, let the learner run the commands themselves, and explain:
   - **What** each command does
   - **Why** we are using it right now
   - **How to inspect** its result (e.g., `git status`, `git diff`, `git log`, `git show`)
4. **Never dump commands to blind-copy.**
5. **Gradually introduce real open-source practices:** branch-per-change, descriptive commits (Conventional Commits), self-reviewed PRs, issues, tags/releases, and basic CI.

### Git & GitHub Topic Checklist (Merged with Learner's Field Guide)

> Source absorbed: `/home/Sharu/Documents/MY-OWN-WORK/GIT-GITHUB-FIELD-GUIDE/` — all practical Git/GitHub habits are integrated directly into Pulse below. Topics that need a deployed server or multi-person team are flagged separately for a future project.

#### A. Covered Directly Inside Pulse
| Topic | Target Stage | Status | Notes / Verified By |
|---|---|---|---|
| What version control is & why it exists | Stage 0 | Practiced | Covered snapshots & why VCS exists |
| Git repositories, `.git`, `HEAD`, and the working tree | Stage 0 | Practiced | `git init`, `.git`, working tree vs clean state |
| Staging (`git add`, `git add -p`), commits, and inspecting history (`git status`, `git diff`, `git diff --staged`, `git log --oneline --graph`, `git show`) | Stage 0–2 | In Progress | Commits `71f91a6`, `f20aa25`, `3b71b53`, `94b2f05`, `e43f31c`, `d7f4d32`, `ed9a91c`, `4184322`, `e0ace22`, `80e4277`; practiced `git diff`, `git diff --staged`, `git show --stat HEAD`, `git diff HEAD~1`, `git log --oneline --graph --all` (tutor demo); `git add -p` still pending |
| Remote repositories, `origin`, `git push`, `git fetch`, `git pull`, `git clone` | Stage 0–6 | In Progress | `sharath018/pulse` pushed; `git push -u origin feat/check-one-url` practiced; `git fetch origin`, `git ls-remote origin`, `git branch -vv` used to inspect the remote; `git switch main` + `git pull` practiced 2026-12-23; `clone` pending |
| Branches (`git switch -c`, `git branch`, `git branch -d`), branch naming (`feat/`, `fix/`, `docs/`, `test/`), never working directly on `main` | Stage 1–2 | In Progress | `feat/check-one-url` created, merged via PR #1; `git branch -d` of the merged branch pending |
| Merging (`git merge`, fast-forward vs merge commit) & keeping branches up to date (`git merge` vs `git rebase` essentials) | Stage 1–4 | In Progress | PR #1 merged on GitHub → merge commit `833390f` on `main`; local `git merge` and rebase still pending |
| Pull requests & review workflow (PR description What/Why/How to test/Risk, self-reviewing diff before push, responding to review comments, merge vs squash vs rebase merge on GitHub, deleting merged branches) | Stage 1–4 | In Progress | PR #1 (`Stage 1: pulse check <url>`) opened and merged 2026-12-23; squash vs merge choice and deleting the merged branch next |
| Undoing & recovering safely (`git restore`, `git restore --staged`, `git commit --amend`, `git stash`, `git reset --soft/--mixed/--hard` unpushed, `git revert`, `git cherry-pick`, `git reflog`, detached `HEAD`) | Stage 2–5 | Pending | Practiced through real mistakes & guided drills |
| Merge conflicts & manual resolution (`<<<<<<<` / `=======` / `>>>>>>>`, `git merge --abort`) | Stage 2–3 | Pending | Deliberate conflict drill between two branches |
| Secrets hygiene (`.gitignore`, `.env`, never committing DB credentials, unpushed secret cleanup vs pushed-secret warning) | Stage 0 & 5 | In Progress | `.gitignore` in Stage 0; Postgres env config in Stage 5 |
| Tags, semantic versioning (`v0.1.0`, `stage-1-done`), and GitHub Releases + build artifacts (`go build`) | Stage 1–5 | Pending | Stage-end tags & release notes |
| GitHub Issues and linking PRs to issues | Stage 3–4 | Pending | Track Pulse bugs/tasks as real issues |
| GitHub Actions and basic CI (`.github/workflows/ci.yml` running `go vet` and `go test -race ./...`) | Stage 4–5 | Pending | Runs automatically on PRs |
| History forensics (`git blame`, `git bisect`) | Stage 6 | Pending | Used in the Stage 6 unfamiliar-codebase challenge |

#### B. Deferred to a Future Project (Cannot Be Practiced Authentically in Pulse)
Pulse is a solo local CLI/API project with no multi-person team or production server deployment, so these topics from the Field Guide will be covered in a dedicated later project:
1. **Multi-developer PR reviews & strict branch protection rules:** Enforcing real required teammate approvals and resolving multi-author review threads (in Pulse, we do solo PRs + AI-simulated review comments).
2. **Full CD & production deployment pipelines (`.github/workflows/deploy.yml`):** Automated staging/production deploys, manual deployment approval gates, tracking which commit SHA is live in production, and production rollback drills.
3. **Real team push collisions & pushed-secret incident response:** Frequent `"fetch first"` remote push rejections from concurrent teammates, and team-wide secret rotation + history-scrubbing procedures.

---

## 4. Environment & Tooling Snapshot

*(To be verified and filled in during Stage 0)*

- **OS:** Linux (`/home/Sharu/Golang-Project-Based-Learning/1. Pulse`)
- **Go Version:** `go1.24.4 linux/amd64` (Verified 2026-12-18)
- **Git Version:** `git version 2.47.3` (Verified 2026-12-19)
- **Git Config (`user.name` / `user.email`):** `Sharath Kumar` / `sharathkumar03218@gmail.com` (`init.defaultbranch=main`, `gh auth git-credential` helper)
- **GitHub Account / Remote URL:** `sharath018` (`origin` → `https://github.com/sharath018/pulse.git`, public)
- **Editor & Go Extension (`gopls`):** VS Code (`/usr/bin/code`) with `golang.go` extension and `/home/Sharu/go/bin/gopls` installed

---

## 5. Pulse Stage Roadmap & Exit Check Tracker

| Stage | Focus | Status | Exit Check Criteria | Date Completed |
|---|---|---|---|---|
| **Stage 0** | Setup, Tools, Git Init, First Push | **Completed** | Runs trivial Go program, commits via terminal, pushes to GitHub | 2026-12-19 |
| **Stage 1** | Hello, Pulse (`pulse check <url>`) | **Completed** | Explains `err != nil` & why no exceptions; reads whole program aloud; ≥4 meaningful commits (5 feature commits, PR #1 merged) | 2026-12-23 |
| **Stage 2** | Many URLs (config, JSON, `internal/`, tests) | Not Started | Draws config-to-report data flow by hand; writes table-driven test unaided; `go test ./...` passes | — |
| **Stage 3** | Make It Fast & Safe (goroutines, channels, `context`, `-race`) | Not Started | Explains goroutine vs thread & data races; `go test -race ./...` clean; clean Ctrl+C shutdown | — |
| **Stage 4** | Make It a Service (`net/http` JSON API, middleware, `slog`, store interface) | Not Started | Traces any request through files from memory; explains middleware & store interface; `httptest` tests pass | — |
| **Stage 5** | Make It Remember (PostgreSQL, `pgx`, SQL, pools, migrations, Docker) | Not Started | Traces handler → SQL → back; explains connection pool & parameterised queries; data survives restart | — |
| **Stage 6** | Unfamiliar-Codebase Debugging Challenge + Polish | Not Started | Maps unseen repo, traces request, diagnoses & fixes ≥3 bugs with tests on branches/PRs, clean teach-back | — |

---

## 6. Competency & Understanding Ledger

### A. Concepts Covered
- Version control purpose, `.git` database vs working tree, staging area (`git add`), commits (`git commit`), `git status` two comparisons, `.gitignore`, remotes (`origin`), `git push -u origin main`.
- Go basics: `go version`, `go mod init` / `go.mod`, package vs module vs module path, `gopls` in VS Code, `package main`, `import "fmt"`, `func main()`, `go run`, `go fmt ./...`, `go vet ./...`, `go build`, `./pulse`.
- Git branching basics: `git branch`, `git switch -c` (vs older `git checkout -b`), branch naming (`feat/`), `git diff`, `git diff --staged`, `git log --oneline -n 3`.
- Go variables & types: `:=` vs `var`, basic types (`string`, `int`, `bool`), zero values (`""`, `0`, `false`), unused local variable compile error (`declared and not used`).
- `net/http` client basics: `http.Get`, its two return values (`resp *http.Response`, `err error`), redirects, and `resp.Body.Close()`.
- HTTP status codes vs Go `error` values: 404/500 are completed replies with `err == nil`; `resp.StatusCode` / `resp.Status` hold the result.
- Multiple return values and the blank identifier `_`.
- `nil` and nil pointer dereference; reading a runtime panic and its stack trace (`main.go:10`, `exit status 2`).
- `defer`: the call is delayed until the surrounding function returns, but its arguments are read at the `defer` line.
- `time` package: `time.Now()` returns a `time.Time` clock reading; `time.Since(t)` returns a `time.Duration` (nanoseconds internally); `Duration.Milliseconds()` returns `int64` whole milliseconds.
- `os` package & `os.Args`: a `[]string` slice of command-line arguments (`[0]` = program name); indexing, `len()`, and the `index out of range` runtime panic.
- Slice: an ordered, index-numbered list of values of one type.
- Comparison operators `!=` and the logical "or" `||` in an `if` condition; `return` to stop `main` early.
- Source file (`main.go`) vs built binary (`./pulse`) vs `go run` (always compiles the current source).
- Struct: `type Result struct { ... }` groups named fields of different types into one new type (introduced, not yet exercised).

### B. Concepts Verified as Understood
*(Only add after passing: explain + read + modify + debug + why it works)*
- Working tree vs staging area vs commit (recalled cleanly on 2026-12-19, `R1` → 3d).
- `git status` two-way comparison / staged + unstaged on same file (recalled cleanly on 2026-12-19, `R2` → 3d).
- `.gitignore` purpose (correctly predicted compiled `pulse` binary won't appear in `git status`).
- Basic Go entry file (`import "fmt"`, `func main()`, `fmt.Println` — predicted, typed, and ran cleanly).
- Package vs module count (correctly answered 1 module, 2 packages after `internal/checker` example).
- `http.Get` two return values and the error/status split (predicted working URL → `200` and missing host → error line; needed explanation for 404 before running `status: 404`; ran all three).
- Why `resp` must not be used after ignoring `err` (explained the `_` nil pointer panic).
- `defer` placement after the error check (spotted the misplaced `defer` in `git diff` and fixed it).
- Latency measurement: read `go doc` for `time.Now` / `time.Since` / `Milliseconds`, converted a worked example (`12:00:05.500` → `12:00:05.720`) correctly to `220 ms` / `220,000,000` ns / `220`, and explained why `start` must come before `http.Get` (break test printed `0 ms` when moved after).
- `os.Args` indexing: predicted the program name at `[0]` and the URL at `[1]` for `go run`, then `[2]` for `check <url>`; explained the `index out of range [2] with length 2` panic and fixed it with `len(os.Args) < 3`.
- Argument validation with `||` and `!=` (verified `status https://example.com` prints usage and `check https://example.com` performs the check).
- `Result` struct: predicted `{ 0 0}` / `"" 0 0` for `var r Result`, then used it as the function's output.
- `checkURL(url string) (Result, error)` written by the learner, reviewed, and consumed by `main` (`result.StatusCode`, `result.LatencyMs`).
- `%w` error wrapping (explained by the learner; `errors.Is` / `errors.As` unwrapping comes later).

### C. Concepts Struggled With / Needs Revision
- `go.mod` / module / package / module path exact definitions (needed plain-English breakdown without undefined terms) — verify via `R3` & `R5`.
- `package main` meaning (re-explained) — verify via `R4`.
- Zero value initially assumed to be `0` for `string` — verify via `R6`.
- `nil` and pointer meaning needed plain-English re-explanation — verify via `R13`.
- Why `defer` reads `resp.Body` at the `defer` line — re-explained; verify via `R12`.
- Initially placed `defer resp.Body.Close()` inside `if err != nil` — caught via `git diff` review.
- `R10` (404): answered that the 404 is stored "at server side" instead of in `resp.StatusCode` / `resp.Status` on the client — reset to 1d.
- Ran the stale `./pulse` binary and expected it to reflect the edited `main.go` — needed an explanation of source vs built binary vs `go run`.
- "Result struct + helper function" needed a step-back explanation (what a struct is, why the check moves into its own function) before any code.

### D. Exercises Completed
- Initialized Git repo (`git init`), tested partial staging (`git add PULSE-PROJECT-SPEC.md` + `git status`), and created first commit (`71f91a6`).
- Created public GitHub repo `sharath018/pulse` (`gh repo create`) and pushed `main` (`git push -u origin main`).
- Initialized Go module (`go.mod`), wrote `main.go` (`Pulse is alive`), and ran it (`go run main.go`).
- Created branch `feat/check-one-url` (`git switch -c`), keeping `main` clean at `f20aa25`.
- Predicted, ran, broke (unused `latencyMs`), fixed, and modified sample result variables in `main.go`.
- Ran `go fmt ./...`, `go vet ./...`, `go build`, `./pulse`, `git diff`, `git diff --staged`, and committed `3b71b53` (`feat: add sample check result variables`).
- Predicted and ran `http.Get` for `https://example.com`, `https://httpbin.org/status/404`, and `https://pulse-missing-host.invalid`.
- Broke the code: removed the error check → `declared and not used: err`; ignored `err` with `_` → `panic: runtime error: invalid memory address or nil pointer dereference` at `main.go:10`; tried `http://` → `http: no Host in request URL`.
- Fixed the error check, added `defer resp.Body.Close()` after the `if` block, printed `resp.Status`, ran `go fmt ./...`, `go vet ./...`, `git diff`, `git diff --staged`, and committed `e43f31c` (`feat: check one URL with http.Get`).
- Added latency with `time.Now()` / `time.Since(start).Milliseconds()`; broke it by moving `start` after `http.Get` (printed `0 ms`); fixed and committed `e0ace22` (`feat: measure request latency in milliseconds.`).
- Added `os.Args` debug print in the wrong place → compiler error `non-declaration statement outside function body` (`main.go:10`); moved it inside `main`.
- Switched `http.Get("https://example.com")` to `http.Get(os.Args[2])`; ran `go run main.go check` → `panic: index out of range [2] with length 2`; fixed with a `len(os.Args) < 3` guard; then found `status https://example.com` still ran, and tightened it to `len(os.Args) < 3 || os.Args[1] != "check"`.
- Ran `go fmt ./...`, committed `80e4277` (`feat: read URL from command-line arguments`), and pushed with `git push` (branch tracks `origin/feat/check-one-url`).
- Declared `type Result struct { URL string; StatusCode int; LatencyMs int64 }` in `main.go` (uncommitted at time of writing).

### E. Spaced Recall Queue
*(Active recall schedule: 1 day → 3 days → 7 days → 14 days → Graduated. Reset to 1 day if answered incorrectly.)*

| ID | Question | Type | Added | Next Review | Interval | Status |
|---|---|---|---|---|---|---|
| R1 | In Git, what is the difference between your working tree, staging area, and a commit? | Explain | 2026-12-19 | 2026-12-22 | 3d | Overdue (not asked yet) |
| R2 | Why can `git status` show the exact same file under both "Changes to be committed" and "Changes not staged for commit"? | Predict / Explain | 2026-12-19 | 2026-12-22 | 3d | Overdue (not asked yet) |
| R3 | What is `go.mod` for, and why do we create it at the project root? | Explain | 2026-12-19 | 2026-12-24 | 3d | Scheduled |
| R4 | What does `package main` tell Go when running a program? | Explain | 2026-12-19 | 2026-12-24 | 3d | Answered correctly 2026-12-21 |
| R5 | What is the difference between a Go package, a Go module, and the module path? | Compare / Explain | 2026-12-20 | 2026-12-24 | 3d | Scheduled |
| R6 | What is the zero value of `int`, `bool`, and `string` in Go? | Predict | 2026-12-20 | 2026-12-24 | 3d | Scheduled |
| R7 | What happens in Go when you declare a local variable and never use it? | Explain | 2026-12-20 | 2026-12-24 | 3d | Scheduled |
| R8 | What does `git switch -c feat/check-one-url` do, and does it change the commit `main` points to? | Explain | 2026-12-20 | 2026-12-24 | 3d | Answered correctly 2026-12-21 |
| R9 | What two values does `http.Get` return, and what does `err != nil` mean? | Explain | 2026-12-21 | 2026-12-24 | 3d | Answered correctly 2026-12-21 |
| R10 | A URL returns 404. Is `err` nil or non-nil, and where is the 404 stored? | Predict / Explain | 2026-12-21 | 2026-12-22 | 1d | Reset (partly wrong: said "server side") |
| R11 | Why does reading `resp.StatusCode` after ignoring `err` with `_` cause a panic? | Explain | 2026-12-21 | 2026-12-24 | 3d | Answered correctly 2026-12-21 |
| R12 | What does `defer resp.Body.Close()` do, and where should it go? | Explain | 2026-12-21 | 2026-12-24 | 3d | Answered correctly 2026-12-21 |
| R13 | What is `nil`, and what does a nil pointer mean? | Explain | 2026-12-21 | 2026-12-24 | 3d | Answered correctly 2026-12-21 |
| R14 | What is a struct in Go, and why did `checkURL` return a `Result` struct instead of three separate values? | Explain | 2026-12-23 | 2026-12-24 | 1d | New |
| R15 | Compare `time.Now()`, `time.Since(t)` and `.Milliseconds()`: what does each return? | Compare | 2026-12-23 | 2026-12-24 | 1d | New |
| R16 | What is `os.Args`, what is at index 0, and why check `len(os.Args)` first? | Explain | 2026-12-23 | 2026-12-24 | 1d | New |
| R17 | What does `%w` do in `fmt.Errorf("check %s: %w", url, err)`? | Explain | 2026-12-23 | 2026-12-24 | 1d | New |
| R18 | Why is `Result{}` not the same as `nil`? | Explain | 2026-12-23 | 2026-12-24 | 1d | New |

---

## 7. Chronological Session Documentary

### Session 0 — Kickoff & Tracker Setup (2026-12-18)
- **What happened:**
  - Read `PULSE-PROJECT-SPEC.md` in full and established the tutoring rules, learning priorities, and session workflow.
  - Learner expanded the curriculum to formally include **Git and GitHub from scratch** (working tree, staging, commits, branches, merge conflicts, remotes, PRs, issues, tags/releases, and basic GitHub Actions CI) taught terminal-first alongside Pulse.
  - Created `PULSE-LEARNING-TRACKER.md` as the single source of truth and cross-chat handover document.
- **Current open question to learner:**
  - Run `go version` in the terminal and paste the output (or confirm if Go needs to be installed).
- **Next session focus:**
  - Complete Stage 0 setup checklist, introduce version control concepts from scratch, initialize Git, make the first terminal commit, and push to GitHub.

### Session 1 — Stage 0 Setup, First Git Workflow & First Go Program (2026-12-19)
- **What happened:**
  - Verified tooling: Go `1.24.4 linux/amd64`, Git `2.47.3`, GitHub CLI (`sharath018` active), VS Code + `golang.go` + `gopls`.
  - Learned Git from scratch: working tree vs staging area vs commit, `git init`, `git add`, `git status` (including the tricky dual staged+unstaged behavior), `.gitignore`, and `.git/`.
  - Created Stage 0 starter files (`.gitignore`, `README.md`, `docs/notes.md`, `docs/recall.md`), made initial commit `71f91a6`, created GitHub repo `https://github.com/sharath018/pulse.git`, and pushed `main`.
  - Initialized Go module (`go mod init github.com/sharath018/pulse`), wrote `main.go` (`Pulse is alive`), and ran `go run main.go`.
  - Learner gave own-words teach-back for working tree, staging area, and commit; recorded 4 spaced-recall items (`R1`–`R4`) for Stage 1 opener.
- **Stage 0 Exit Check:** Ran trivial Go program + committed + pushed to GitHub. Ready for Stage 1 (`pulse check <url>`).

### Session 2 — Stage 1 Start: Branching, Variables, Zero Values & Go Tools (2026-12-19 / 2026-12-20)
- **What happened:**
  - Ran Stage 0 recall (`R1` and `R2` answered accurately → moved to 3d; `R3` and `R4` re-explained cleanly → kept at 1d).
  - Added permanent rule to Section 2: **always define every new term in plain English before using it inside another explanation.**
  - Verified `git switch --help` on Git `2.47.3` (`git switch` is newer than `git checkout`, still marked experimental in man page) and created branch `feat/check-one-url` (`main` stayed at `f20aa25`).
  - Practiced Read → Predict → Run → Break → Fix → Modify with variables (`:=`, `var`), types (`string`, `int`, `bool`), zero values (predicted `0` for `string`, saw `""`), and unused variable compile error (`./main.go:7:2: declared and not used: latencyMs`).
  - Refactored `var statusCode int = 200` / `var up bool = true` to `:=`, ran `go fmt ./...` (fixed trailing newline), `go vet ./...`, `go build`, `./pulse` (confirmed `.gitignore` hid `pulse`), `git diff`, `git diff --staged`, and committed `3b71b53` (`feat: add sample check result variables`).
  - Stopped right before Step 3 (`http.Get` + `if err != nil` prediction) to resume tomorrow.
- **Recall items added:** `R5`–`R8` (1d, due `2026-12-21`).
- **Teach-back:** Pending learner's own 3–4 sentence entry in `docs/notes.md`.

### Session 3 — Stage 1: `http.Get`, Errors & `defer` (2026-12-20 / 2026-12-21)
- **What happened:**
  - Ran due recall `R3`–`R8` from memory. Correct: `R3`, `R5`, `R6`, `R7` → moved to 3d (`2026-12-24`). `R4` (`package main`) could not be recalled and `R8` missed the second part → both reset to 1d (`2026-12-22`) after explanation.
  - Read `go doc net/http.Get` together and broke down the signature, `Response`, `error`, `nil`, redirects, and why 404 is not a Go error.
  - Ran Step 3 loop: predicted and ran `https://example.com` (`status: 200`), `https://httpbin.org/status/404` (`status: 404`), and `https://pulse-missing-host.invalid` (`error: ... no such host`).
  - Break steps: removed error check → `declared and not used: err`; ignored `err` with `_` → runtime panic `nil pointer dereference` at `main.go:10`; tried `http://` → `http: no Host in request URL`.
  - Fix: restored `err` and the `if err != nil` check. Modify: printed `resp.Status` and added `defer resp.Body.Close()` after the error check (caught initially placed inside the error branch via `git diff`).
  - Committed `e43f31c` (`feat: check one URL with http.Get`).
  - Learner completed teach-backs for Session 2 and Session 3 in `docs/notes.md`; added recall items `R9`–`R13`.
  - Committed docs updates: `d7f4d32` (`docs: record stage 1 http.Get session and recall items`) and `ed9a91c` (`docs: add agent tutoring rules`).
- **Next session focus:** recall `R4`, `R8`, `R9`–`R13`, then measuring latency with the `time` package.
- **Open item:** None. After this wrap-up tracker update is committed, the working tree is clean.

### Session 4 — Stage 1: Latency, `os.Args` & Argument Guards (2026-12-21 → 2026-12-23)
- **What happened:**
  - Opened with recall `R4`, `R8`, `R9`–`R13` from memory (a day early for the 1d items, run anyway). Correct: `R4`, `R8`, `R9`, `R11`, `R12`, `R13` → 3d (`2026-12-24`). `R10` was partly wrong (said the 404 lives "at server side") → reset to 1d. `R1`, `R2` were due `2026-12-22` but not asked yet.
  - **Latency (`time`):** read `go doc time.Now`, `time.Since`, `Duration.Milliseconds`; worked a numeric example (`12:00:05.500` → `12:00:05.720` = 220 ms = 220,000,000 ns → `.Milliseconds()` = `220`); added `start := time.Now()` before `http.Get` and a latency print. Break: moved `start` after the request → `0 ms` (explained: the request is no longer inside the measured window, and sub-millisecond time is dropped by `Milliseconds()`).
  - Committed `e0ace22` (`feat: measure request latency in milliseconds.`) and pushed the branch (`git push -u origin feat/check-one-url`).
  - **`os.Args`:** read `go doc os.Args` (`var Args []string`), explained slices and indexes. Debug print placed outside `main` → `syntax error: non-declaration statement outside function body` (`main.go:10`); moved inside. Ran `go run main.go https://example.com`: `args: [/tmp/go-build.../exe/main https://example.com]`.
  - Ran the stale `./pulse` binary (built 2026-12-20) and got old output (`https://example.com 200 true  42`). Explained: source file vs built binary vs `go run` (always compiles current source).
  - Replaced the hardcoded URL with `os.Args[2]`; `go run main.go check` → `panic: index out of range [2] with length 2` (`main.go:11`); fixed with `if len(os.Args) < 3 { usage; return }`; then discovered `status <url>` still ran, and tightened to `len(os.Args) < 3 || os.Args[1] != "check"` (verified both branches).
  - Committed `80e4277` (`feat: read URL from command-line arguments`) and pushed. That is the 4th feature commit (Stage 1 exit-check minimum).
  - **Step 6 started:** explained struct vs function split, declared `type Result struct { URL string; StatusCode int; LatencyMs int64 }` in `main.go` (uncommitted). The `checkURL` helper function is not written yet.
- **Teach-back:** Written in `docs/notes.md` (2026-12-23 entry) for the struct + `checkURL` work.
- **Stage 1 exit:** read-aloud done (guard, `os.Args`, `||`, `return`, `checkURL` call, struct fields, `defer` scope corrected), `err != nil` explained, exceptions-vs-error-values discussed. PR #1 opened, self-reviewed and merged (`833390f`) on 2026-12-23; learner switched to `main` and pulled.
- **Open items:** tag `stage-1-done` and delete the merged branch; `R1`, `R2`, `R10` overdue; `%w` unwrapping and `error` as an interface are later-stage topics.

---

## 8. Cross-Chat Transition Protocol (End of Every Stage / Chat Switch)

Pulse consists of **Stage 0 (Setup)** followed by **6 learning stages (Stages 1–6)**. At the end of each stage—or whenever moving to a fresh chat—follow this exact handover routine so the new chat continues in the same pattern with zero drift:

### A. Before Ending the Current Chat (AI Tutor Checklist)
Update every relevant section of `PULSE-LEARNING-TRACKER.md`:
1. **Section 1 (Where We Left Off):** Exact stage, exact sub-step, any pending question, and immediate next action for the new chat.
2. **Section 3 (Git & GitHub Checklist)** and **Section 5 (Stage Roadmap):** Update statuses and completion dates only after exit checks are genuinely verified.
3. **Section 6 (Competency & Understanding Ledger):** Record covered concepts, verified concepts, struggles/revisions, exercises completed, and updated spaced-recall items (`1d → 3d → 7d → 14d`).
4. **Section 7 (Chronological Session Documentary):** Add a concise dated entry with what was practiced, predictions made, bugs debugged, commits created, and the learner's own-words teach-back summary.
5. **Give the One-Line Resume Prompt:** Always end the final message before switching chats by giving the learner the short one-line prompt below so they can paste it into the new chat.

### B. One-Line Prompt for Starting a Fresh Chat
Copy and paste this exact single line into any new chat:

> `Read PULSE-LEARNING-TRACKER.md and PULSE-PROJECT-SPEC.md completely, follow every tutor rule inside, and continue seamlessly from Section 1 (Where We Left Off) in the exact same teaching pattern.`

*(If you want to specify a quick focus right after a stage ends, keep that line first and let the new chat check Section 1 and start with recall.)*
