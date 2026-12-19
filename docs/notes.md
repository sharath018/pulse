# Pulse — Personal Notes & Teach-Backs

- **Current stage:** Stage 1 — Hello, Pulse (on branch `feat/check-one-url`, commit `3b71b53`)
- **Stages completed:** Stage 0
- **Open questions:** `go.mod`, module vs package, `package main` (reinforcing in `docs/recall.md`)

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
- **What I learned (in my own words):** *(write 3–4 sentences before committing)*
- **Still confusing:** *(note anything still fuzzy)*
