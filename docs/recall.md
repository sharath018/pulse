# Pulse — Spaced Recall Sheet

Review schedule: **1 day → 3 days → 7 days → 14 days** (reset to 1 day if answered wrong).
Answer from memory first before checking notes.

| Question | My Answer | Added | Next Review | Interval | Status |
|---|---|---|---|---|---|
| In Git, what is the difference between your working tree, staging area, and a commit? | Working tree is current folder; staging area holds files ready for commit; commit saves staged files with timestamp, message, and author (plus ID). | 2026-12-19 | 2026-12-22 | 3d | Due |
| Why can `git status` show the exact same file under both "Changes to be committed" and "Changes not staged for commit"? | Editing a file after staging it leaves staged changes vs last commit AND new unstaged edits vs staging area. | 2026-12-19 | 2026-12-22 | 3d | Due |
| What is `go.mod` for, and why do we create it at the project root? | It records the module path, the Go version, and later the external dependencies. At the root it covers the whole project tree. | 2026-12-19 | 2026-12-24 | 3d | Scheduled |
| What does `package main` tell Go when running a program? | It marks the package as the runnable program. Go compiles it into an executable and starts at `func main`. | 2026-12-19 | 2026-12-24 | 3d | Correct 2026-12-21 |
| What is the difference between a Go package, a Go module, and the module path? | A package is a group of `.go` files in the same folder compiled together. A module is a set of packages versioned together, defined by `go.mod`. The module path is the module's name and the prefix for all import paths inside it. | 2026-12-20 | 2026-12-24 | 3d | Scheduled |
| What is the zero value of `int`, `bool`, and `string` in Go? | `0`, `false`, `""`. | 2026-12-20 | 2026-12-24 | 3d | Scheduled |
| What happens in Go when you declare a local variable and never use it? | Compile error: `declared and not used`, so the program does not build. | 2026-12-20 | 2026-12-24 | 3d | Scheduled |
| What does `git switch -c feat/check-one-url` do, and does it change the commit `main` points to? | It creates a new branch pointing at the current commit and switches to it. `main` does not move. | 2026-12-20 | 2026-12-24 | 3d | Correct 2026-12-21 |
| What two values does `http.Get` return, and what does `err != nil` mean? | It returns `resp` (a pointer to the response) and `err` (an `error`). `err != nil` means the request itself failed, and `err` holds the details. | 2026-12-21 | 2026-12-24 | 3d | Correct 2026-12-21 |
| A URL returns 404. Is `err` nil or non-nil, and where is the 404 stored? | `err` is nil, because the server replied. The code is in `resp.StatusCode` (and the text in `resp.Status`). | 2026-12-21 | 2026-12-22 | 1d | Reset 2026-12-21 (said "server side") |
| Why does reading `resp.StatusCode` after ignoring `err` with `_` cause a panic? | Because the request failed, so `resp` is nil. Reading a field through a nil pointer is a nil pointer dereference, a runtime panic. | 2026-12-21 | 2026-12-24 | 3d | Correct 2026-12-21 |
| What does `defer resp.Body.Close()` do, and where should it go? | It records `Close` to run when `main` returns, releasing the body and connection. It goes after the `if err != nil` block, on the success path. | 2026-12-21 | 2026-12-24 | 3d | Correct 2026-12-21 |
| What is `nil`, and what does a nil pointer mean? | `nil` means no value. A nil pointer points to no data, so using it to read a field causes a panic. | 2026-12-21 | 2026-12-24 | 3d | Correct 2026-12-21 |
| What is a struct in Go, and why did `checkURL` return a `Result` struct instead of three separate values? | To be written after checking. | 2026-12-23 | 2026-12-24 | 1d | New |
| Compare `time.Now()`, `time.Since(t)` and `.Milliseconds()`: what does each return? | To be written after checking. | 2026-12-23 | 2026-12-24 | 1d | New |
| What is `os.Args`, what is at index 0, and why check `len(os.Args)` first? | To be written after checking. | 2026-12-23 | 2026-12-24 | 1d | New |
| What does `%w` do in `fmt.Errorf("check %s: %w", url, err)`? | To be written after checking. | 2026-12-23 | 2026-12-24 | 1d | New |
| Why is `Result{}` not the same as `nil`? | To be written after checking. | 2026-12-23 | 2026-12-24 | 1d | New |
