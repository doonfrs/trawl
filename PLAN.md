# trawl — build plan

> A Go CLI that aggregates jobs from ATS APIs and RSS feeds, applies deterministic filters, and emits a daily Markdown digest. Primary goal: **learn Go**. Shipping is the byproduct.
>
> Step legend: **[T]** = taught (Claude writes, explains). **[X]** = exercise (you write, Claude reviews).
>
> Check off a step when its "Done when" condition is met and the change is committed.

---

## Progress

- [x] **Step 0 — Project skeleton [T]**
  - Created `go.mod`, `cmd/trawl/main.go` (prints `trawl: ready`), `.gitignore`, `README.md`. First commit in place.
  - **Concepts learned:** Go module layout, `go mod init`, `cmd/<name>/main.go` convention, the `internal/` privacy rule (used later), static-binary builds.

- [x] **Step 1 — First HTTP fetch [T]**
  - Fetched the Greenhouse Stripe board, printed body length (~287 KB).
  - **Concepts learned:** `net/http` GET, the `(value, error)` return pattern, `if err != nil`, `defer resp.Body.Close()`, `log.Fatalf` vs returning errors, status-code checking, `io.ReadAll`, format verbs (`%s`, `%d`, `%v`).

- [ ] **Step 2 — Parse JSON into structs [X]**
  - Define a `Job` struct with `json:"..."` tags (id, title, absolute_url, updated_at, location). Unmarshal into `struct{ Jobs []Job }`. Print the first 5 titles.
  - **New concept:** structs, JSON tags, `encoding/json.Unmarshal`.
  - **Hint:** Greenhouse wraps the array in `{"jobs": [...]}` — your top-level struct needs to match.
  - **Done when:** five real Stripe job titles print.

- [ ] **Step 3 — Many companies, one source [T]**
  - Hardcode a `[]string` of 5 Greenhouse slugs. Loop, fetch each, accumulate into a single `[]Job`. Print per-company totals and grand total.
  - **New concept:** slices and `append`, `for ... range`, splitting code into functions (e.g. `fetchGreenhouse(slug string) ([]Job, error)`).
  - **Done when:** `stripe: 412, ramp: 87, ...` plus a final total prints.

- [ ] **Step 4 — The `Source` interface [X]**
  - Define `type Source interface { Fetch(ctx context.Context) ([]Job, error) }`. Make `Greenhouse struct { Slugs []string }` implement it. `main` builds a `[]Source` and ranges over it.
  - **New concept:** interfaces, method receivers, `context.Context` (just plumbed through for now).
  - **Why this step matters:** every later source becomes "implement `Source`, plug it in" — `main` stops changing.
  - **Done when:** behaviour is identical but `main` only knows about `Source`.

- [ ] **Step 5 — Second source: Lever [T]**
  - Add `internal/source/lever.go`. Lever returns a flat array (not wrapped) with different field names. Map them into the same `Job` struct, set `Source: "lever"` on each.
  - **New concept:** payoff of interfaces (two JSON shapes, one normalized type), `internal/` package layout.
  - **Done when:** one run fetches Greenhouse + Lever jobs into one list, each tagged with its origin.

- [ ] **Step 6 — Configuration file [X]**
  - Move company lists into `config.yaml`. Parse with `gopkg.in/yaml.v3`. Fail loudly if missing.
  - **New concept:** third-party deps (`go get`), file I/O (`os.ReadFile`), YAML parsing.
  - **Schema sketch:**
    ```yaml
    sources:
      greenhouse:
        companies: [stripe, ramp, vercel]
      lever:
        companies: [netflix, brex]
    ```
  - **Done when:** editing `config.yaml` changes what gets fetched, no recompile.

- [ ] **Step 7 — Concurrent fetching [T]** — _the Go flagship moment_
  - Fetch all sources in parallel. `sync.WaitGroup` to wait, a buffered channel to collect results, `context.WithTimeout` on the parent so one hung source can't stall the run.
  - **New concept:** goroutines, channels, `sync.WaitGroup`, `context.WithTimeout`, per-goroutine error handling.
  - **Take your time here** — this is the concept Go is famous for. Expect the longest step.
  - **Done when:** total wall time ≈ slowest source, not sum of all sources.

- [ ] **Step 8 — Filter chain [X]**
  - Hard-skip rules: title-keyword blocklist, location not remote/Europe, posted before a `--since` date. Implement as `type Filter func(Job) bool` and a `[]Filter` that all must pass.
  - **New concept:** function values as first-class types, composing behaviour with slices of funcs.
  - **Done when:** filtered-in vs filtered-out counts print per source; obvious junk titles (e.g. "Sales Manager") disappear.

- [ ] **Step 9 — Dedup state [T]**
  - Persist seen jobs in `.trawl/state.json`. Key per job (`source:id` or `sha256(source+url)`). Skip keys already seen.
  - **New concept:** persistent state, `map[string]struct{}` as a set, `crypto/sha256`, file write patterns.
  - **Done when:** running twice in a row prints "0 new" the second time.

- [ ] **Step 10 — Markdown rendering [X]** — _first usable milestone_
  - Render new jobs into `out/YYYY-MM-DD.md` via `text/template`. Group by source. Each entry: title, location, date, link.
  - **New concept:** `text/template`, file output, sorting (`sort.Slice`).
  - **Done when:** opening today's MD file in VS Code shows a readable list. `trawl` is genuinely useful at this point.

- [ ] **Step 11 — CLI flags [T]**
  - Replace hardcoded paths with `flag.String`: `--config`, `--out`, `--since`, `--state`. Stdlib `flag` only (no cobra yet).
  - **New concept:** `flag` package, CLI ergonomics, sensible defaults.
  - **Done when:** `trawl --help` prints clean usage; flags actually change behaviour.

- [ ] **Step 12 — Ashby + Workable + RemoteOK + Himalayas [X]**
  - Four more `Source` implementations. Two ATS JSON (Ashby, Workable), two RSS (`github.com/mmcdole/gofeed`).
  - **New concept:** none — this is the **payoff lap**. You feel why the Step 4 interface was worth it.
  - **Done when:** all six sources fetch in parallel into one unified `[]Job`.

- [ ] **Step 13 — Tests [T]**
  - Table-driven tests for the filter chain. An `httptest.NewServer` test for one adapter (Greenhouse).
  - **New concept:** `testing` package, table-driven tests, `httptest`.
  - **Done when:** `go test ./...` passes.

- [ ] **Step 14 — Structured logging + run summary [X]**
  - Switch `fmt.Println` to `log/slog` with JSON handler. End-of-run summary: per-source fetched/filtered/new counts.
  - **New concept:** `log/slog`, structured logging mindset.
  - **Done when:** `trawl 2>&1 | jq` shows clean JSON log lines.

- [ ] **Step 15 — Build, cross-compile, release [T]**
  - `go build` for a local binary. Add `goreleaser` config + `.github/workflows/release.yml` to build Linux/macOS/Windows binaries on tag push. Tag `v0.1.0`.
  - **New concept:** Go's static-binary distribution story, GoReleaser, GitHub Actions release flow.
  - **Done when:** a `v0.1.0` GitHub release exists with downloadable binaries for three OSes.

---

## File layout (final, post-Step 15)

```
trawl/
├── cmd/trawl/main.go              # entrypoint, flag parsing, orchestration
├── internal/
│   ├── job/job.go                 # Job struct, key/hash
│   ├── source/
│   │   ├── source.go              # Source interface
│   │   ├── greenhouse.go          # steps 1-3
│   │   ├── lever.go               # step 5
│   │   ├── ashby.go               # step 12
│   │   ├── workable.go            # step 12
│   │   ├── remoteok.go            # step 12
│   │   └── himalayas.go           # step 12
│   ├── filter/filter.go           # step 8
│   ├── state/state.go             # step 9
│   ├── render/markdown.go         # step 10
│   └── config/config.go           # step 6
├── config.example.yaml
├── go.mod / go.sum
├── .goreleaser.yaml               # step 15
└── .github/workflows/release.yml  # step 15
```

This shape emerges step by step — don't pre-create the directories.

## Dependencies introduced along the way

| Step | Dep | Why |
|------|-----|-----|
| 6 | `gopkg.in/yaml.v3` | YAML config |
| 12 | `github.com/mmcdole/gofeed` | RSS parsing |
| 15 | `goreleaser` (dev tool) | Multi-OS release builds |

Everything else uses the standard library — deliberate, so learning energy goes into Go itself, not framework idioms.

## Verification

- After **each step**: `go run ./cmd/trawl` produces the behaviour in that step's "Done when". Commit before moving on.
- After **step 10**: open `out/$(date +%F).md` — readable digest of today's new jobs.
- After **step 13**: `go test ./...` passes.
- After **step 15**: `goreleaser release --snapshot --clean` produces local binaries; pushing a `v0.1.0` tag triggers the release workflow.

## Intentionally deferred

- Per-endpoint rate limiting (public APIs, low volume in v0).
- TUI / web UI (Markdown plays well with the LLM workflow).
- Database storage (JSON state file is fine until >10k jobs).
- LinkedIn / Indeed / Bayt / Naukrigulf scraping (session-locked or hostile; bad time-to-learn ratio).
- Publishing / promotion (Show HN, r/golang) — happens after step 15, not before.
