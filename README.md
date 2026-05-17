# trawl

A Go CLI that aggregates job listings from ATS APIs (Greenhouse, Lever, Ashby, Workable) and RSS feeds (RemoteOK, Himalayas), applies deterministic filters, and emits a daily Markdown digest you can hand to an LLM cheaply.

Status: under construction. Tracking progress against a step-by-step Go-learning ladder.

## Quick start

```sh
go run ./cmd/trawl
```

## Build

```sh
go build -o trawl ./cmd/trawl
./trawl
```
