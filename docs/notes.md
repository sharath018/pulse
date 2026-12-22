# Pulse — Personal Notes & Teach-Backs

- **Current stage:** Stage 1 — Hello, Pulse (branch `feat/check-one-url`, latest commit `f771c41`, latest feature commit `80e4277`, pushed; `Result` struct in progress)
- **Stages completed:** Stage 0
- **Open questions:** struct vs function split for `Result`; `package main`, `nil`/pointers, when `defer` reads its values (reinforcing in `docs/recall.md`)

---

<!-- Entry template:
## YYYY-MM-DD — Topic
- **What I did:**
- **What I learned (in my own words):**
- **Still confusing:**
-->

## 2026-12-19 — Stage 0: Setup, Git Basics & First Go Program
- **What I did:** Set up Git (`git init`, `git status`, `git add`, `git commit`), connected `origin` on GitHub (`sharath018/pulse`) and pushed `main`, initialized `go.mod`, and ran `main.go` (`go run main.go`).
- **What I learned (in my own words):**
  - **Working tree:** The project folder I'm currently working on with my files.
  - **Staging area:** Where I add the files I'm planning to save before committing.
  - **Commit:** Saves the staged files permanently with a timestamp.
  - **`go.mod`:** The project's manifest/identity file for Go (names the module and Go version, and later tracks dependencies).
- **Still confusing:** How `git status` compares staged vs unstaged edits on the same file (keep practicing).

## 2026-12-20 — Stage 1: Branches, Variables, Zero Values & Go Tools
- **What I did:** Created branch `feat/check-one-url` (`git switch -c`), practiced `:=` vs `var`, zero values, unused variable compile error, ran `go fmt ./...`, `go vet ./...`, `go build`, `./pulse`, `git diff`, `git diff --staged`, and committed `3b71b53`.
- **What I learned (in my own words):** `:=` declares and assigns a variable and infers its type. `var` can also assign, but it allows an explicit type and works outside functions; with no value it holds the zero value. The zero values are `""` for `string`, `0` for `int`, and `false` for `bool`. An unused local variable is a compile error: `declared and not used`. `go fmt ./...` reformats Go files to the standard style, and `go vet ./...` reports suspicious code. `git switch -c feat/check-one-url` created a new branch at the current commit and switched to it, so new commits move that branch while `main` stays where it was.
- **Still confusing:** `go.mod`, module vs package, and `package main` (reinforcing through recall `R3`–`R5`).

## 2026-12-21 — Stage 1: `http.Get`, errors, and `defer`
- **What I did:** Replaced the sample variables with a real `http.Get` call. Predicted and ran three URLs (working, 404, non-existent host), broke the code by deleting the error check, then by ignoring `err` with `_`, saw a nil pointer panic, fixed it, added `defer resp.Body.Close()`, printed `resp.Status`, and committed `e43f31c`.
- **What I learned (in my own words):** `http.Get` returns two values: `resp`, a pointer to the response, and `err`, an `error` that is nil when there is no failure. `err` is non-nil only when the request itself fails, like a bad URL or a DNS failure. A 404 or 500 reaches the server and gets a reply, so `err` is nil and the code is in `resp.StatusCode`. We check `err` and return before using `resp`, because on failure `resp` is nil and reading `resp.StatusCode` causes a runtime panic (nil pointer dereference). `defer resp.Body.Close()` goes after the error check, on the success path, so the body is closed when `main` returns.
- **Still confusing:** pointers and `nil` details; why `defer` reads `resp.Body` immediately.

## 2026-12-23 — Stage 1: `Result` struct, `checkURL` helper & read-aloud
- **What I did:** Declared `type Result struct` with `URL`, `StatusCode`, `LatencyMs`; wrote `checkURL(url string) (Result, error)` that performs the request and measures latency; rewired `main` to call it; wrapped the error with `fmt.Errorf("check %s: %w", url, err)`; committed `fcb60dc` and pushed.
- **What I learned (in my own words):** A struct groups named fields into one type, so one function result can carry several values. A function with two outputs must return both, in order: `return Result{}, err` on failure, `return Result{...}, nil` on success. `%w` keeps the original error inside a new one with extra context. `defer` runs at the end of the function it is written in (`checkURL`), not `main`. `Result{}` is an empty struct with zero values (`""`, `0`, `0`) — structs cannot be nil. If the request fails, `checkURL` returns early, so `main`'s print lines only run on success.
- **Still confusing:** `error` as an interface and what nil means for it; `%w` unwrapping with `errors.Is` / `errors.As` (later stages).
