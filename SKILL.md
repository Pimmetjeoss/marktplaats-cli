---
name: pp-marktplaats
description: "Search Marktplaats with filters, persist results locally, and watch saved searches for new listings and price drops... Trigger phrases: `search marktplaats`, `watch marktplaats for`, `marktplaats prijsdaling`, `wat staat er nieuw op marktplaats`, `use marktplaats`, `run marktplaats`."
author: "Pimmetjeoss"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - marktplaats-pp-cli
    install:
      - kind: go
        bins: [marktplaats-pp-cli]
        module: github.com/mvanhorn/printing-press-library/library/shopping/marktplaats/cmd/marktplaats-pp-cli
---

# Marktplaats — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `marktplaats-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install marktplaats --cli-only
   ```
2. Verify: `marktplaats-pp-cli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If the `npx` install fails (no Node, offline, etc.), fall back to a direct Go install (requires Go 1.26.3 or newer):

```bash
go install github.com/mvanhorn/printing-press-library/library/shopping/marktplaats/cmd/marktplaats-pp-cli@latest
```

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

Every Marktplaats scraper is a one-shot script. This CLI absorbs all of them and adds a local SQLite store that turns the largest Dutch classifieds site into a queryable dataset over time. Save searches, sync on a cron, and use `new` / `drops` / `fts` / `sql` to ask questions no one-shot scraper can answer.

## When to Use This CLI

Use this CLI when you want to watch Marktplaats over time rather than fire off a single search. Best for buy/sell monitoring, price tracking, and reseller research. Not the right tool for posting, messaging, or other authenticated actions — those require the official OAuth2 API which this CLI does not target.

## When Not to Use This CLI

Do not activate this CLI for requests that require creating, updating, deleting, publishing, commenting, upvoting, inviting, ordering, sending messages, booking, purchasing, or changing remote state. This printed CLI exposes read-only commands for inspection, export, sync, and analysis.

## Unique Capabilities

These capabilities aren't available in any other tool for this API.

### Local state that compounds
- **`watch`** — Save a search query plus filters as a named watch so 'new' can rerun it later.

  _Use once to capture an interest, then drive every later sync from the saved entry._

  ```bash
  marktplaats-pp-cli watch "vintage cannondale" --price-to 50000 --label "cannondale-deals"
  ```
- **`new`** — Sync every saved watch and report listings whose itemId has not been observed in any previous run.

  _Run this on a cron loop instead of re-greping search output yourself._

  ```bash
  marktplaats-pp-cli new --json --select watch_query,title,price_cents,vip_url
  ```

### Agent-native plumbing
- **`detail`** — Fetch a single listing's VIP page and extract the full JSON payload embedded in window.__CONFIG__.

  _Pull the full listing when search isn't enough — descriptions, all attributes, seller info._

  ```bash
  marktplaats-pp-cli detail "https://www.marktplaats.nl/v/.../m2397673689-..." --json --select title,priceCents,description,sellerInformation.name
  ```

## Command Reference

**listings** — Public Marktplaats listings searchable by query and filters

- `marktplaats-pp-cli listings` — Search Marktplaats listings by free-text query and filters


**Hand-written commands**

- `marktplaats-pp-cli detail <itemId>` — Fetch a single listing's full detail by extracting embedded JSON from its VIP page
- `marktplaats-pp-cli seller <sellerId>` — List everything a single seller currently has up for sale
- `marktplaats-pp-cli sync [search-id]` — Run saved searches and persist new listings into the local store (all saved searches when no id given)
- `marktplaats-pp-cli watch <query>` — Save a search with filters so 'sync' will rerun it; returns the watch id
- `marktplaats-pp-cli watches` — List saved watches with last-synced timestamp and hit count
- `marktplaats-pp-cli unwatch <watch-id>` — Remove a saved watch
- `marktplaats-pp-cli new` — Show listings first observed since the last sync (the 'what did I miss' command)
- `marktplaats-pp-cli drops` — Show price drops detected across snapshots in the local store
- `marktplaats-pp-cli stale` — Show watches that have not been synced recently
- `marktplaats-pp-cli fts <query>` — SQLite FTS5 search across locally synced listing titles and descriptions
- `marktplaats-pp-cli sql <query>` — Run a read-only SQL query against the local store (SELECT-only)
- `marktplaats-pp-cli export` — Export the local store as JSON, CSV, or NDJSON for further analysis


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
marktplaats-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Recipes


### Watch a query and report new daily

```bash
marktplaats-pp-cli watch "iphone 14" --price-to 60000 && marktplaats-pp-cli sync && marktplaats-pp-cli new --json --select itemId,title,priceCents,vipUrl
```

Save once, then sync + report on a daily cron.

### Find recent price drops over €10

```bash
marktplaats-pp-cli drops --min-drop 1000 --json --select itemId,title,priceCents,previousPriceCents,vipUrl
```

Limits output to the fields a downstream agent or notification needs.

### Pull a complete listing

```bash
marktplaats-pp-cli detail m1234567890 --json --select itemId,title,description,sellerInformation.name,location.cityName
```

`detail` extracts the embedded `window.__CONFIG__` blob and `--select` narrows the payload to specific dotted paths.

### Who is reselling the most?

```bash
marktplaats-pp-cli sql 'SELECT sellerId, COUNT(*) AS listingCount FROM listings GROUP BY sellerId ORDER BY 2 DESC LIMIT 10' --json
```

Composable SQL over the synced corpus answers questions the search endpoint can't.

## Auth Setup

No authentication required.

Run `marktplaats-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  marktplaats-pp-cli listings --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Read-only** — do not use this CLI for create, update, delete, publish, comment, upvote, invite, order, send, or other mutating requests

### Response envelope

Commands that read from the local store or the API wrap output in a provenance envelope:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal — piped/agent consumers get pure JSON on stdout.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
marktplaats-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
marktplaats-pp-cli feedback --stdin < notes.txt
marktplaats-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.marktplaats-pp-cli/feedback.jsonl`. They are never POSTed unless `MARKTPLAATS_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `MARKTPLAATS_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
marktplaats-pp-cli profile save briefing --json
marktplaats-pp-cli --profile briefing listings
marktplaats-pp-cli profile list --json
marktplaats-pp-cli profile show briefing
marktplaats-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `marktplaats-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

1. Install the MCP server:
   ```bash
   go install github.com/mvanhorn/printing-press-library/library/shopping/marktplaats/cmd/marktplaats-pp-mcp@latest
   ```
2. Register with Claude Code:
   ```bash
   claude mcp add marktplaats-pp-mcp -- marktplaats-pp-mcp
   ```
3. Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which marktplaats-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   marktplaats-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `marktplaats-pp-cli <command> --help`.
