# Marktplaats CLI

**Search Marktplaats with filters, persist results locally, and watch saved searches for new listings and price drops over time.**

Every Marktplaats scraper is a one-shot script. This CLI absorbs all of them and adds a local SQLite store that turns the largest Dutch classifieds site into a queryable dataset over time. Save searches, sync on a cron, and use `new` / `drops` / `fts` / `sql` to ask questions no one-shot scraper can answer.

Learn more at [Marktplaats](https://www.marktplaats.nl).

## Install

The recommended path installs both the `marktplaats-pp-cli` binary and the `pp-marktplaats` agent skill in one shot:

```bash
npx -y @mvanhorn/printing-press install marktplaats
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install marktplaats --cli-only
```


### Without Node (Go fallback)

If `npx` isn't available (no Node, offline), install the CLI directly via Go (requires Go 1.26.3 or newer):

```bash
go install github.com/mvanhorn/printing-press-library/library/shopping/marktplaats/cmd/marktplaats-pp-cli@latest
```

This installs the CLI only — no skill.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/marktplaats-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-marktplaats --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-marktplaats --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-marktplaats skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-marktplaats. The skill defines how its required CLI can be installed.
```

## Authentication

Marktplaats has no public API key. The CLI uses the same unauthenticated `/lrp/api/search` endpoint the website calls. No login required.

## Quick Start

```bash
# Search bikes under €200 within 25km of central Amsterdam, agent-friendly output.
marktplaats-pp-cli search fiets --price-to 20000 --postcode 1011AA --distance-meters 25000 --json


# Save the search; sync will rerun it.
marktplaats-pp-cli watch "vintage cannondale" --price-to 50000


# Run every saved watch and persist results into the local store.
marktplaats-pp-cli sync


# Show only listings first observed since the previous sync.
marktplaats-pp-cli new --json


# Show listings whose price dropped between snapshots.
marktplaats-pp-cli drops --json

```

## Unique Features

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

## Usage

Run `marktplaats-pp-cli --help` for the full command reference and flag list.

## Commands

### listings

Public Marktplaats listings searchable by query and filters

- **`marktplaats-pp-cli listings list`** - Search Marktplaats listings by free-text query and filters


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
marktplaats-pp-cli listings

# JSON for scripting and agents
marktplaats-pp-cli listings --json

# Filter to specific fields
marktplaats-pp-cli listings --json --select id,name,status

# Dry run — show the request without sending
marktplaats-pp-cli listings --dry-run

# Agent mode — JSON + compact + no prompts in one flag
marktplaats-pp-cli listings --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Read-only by default** - this CLI does not create, update, delete, publish, send, or mutate remote resources
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `5` API error, `7` rate limited, `10` config error.

## Use with Claude Code

Install the focused skill — it auto-installs the CLI on first invocation:

```bash
npx skills add mvanhorn/printing-press-library/cli-skills/pp-marktplaats -g
```

Then invoke `/pp-marktplaats <query>` in Claude Code. The skill is the most efficient path — Claude Code drives the CLI directly without an MCP server in the middle.

<details>
<summary>Use as an MCP server in Claude Code (advanced)</summary>

If you'd rather register this CLI as an MCP server in Claude Code, install the MCP binary first:


```bash
go install github.com/mvanhorn/printing-press-library/library/shopping/marktplaats/cmd/marktplaats-pp-mcp@latest
```

Then register it:

```bash
claude mcp add marktplaats marktplaats-pp-mcp
```

</details>

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/marktplaats-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


```bash
go install github.com/mvanhorn/printing-press-library/library/shopping/marktplaats/cmd/marktplaats-pp-mcp@latest
```

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "marktplaats": {
      "command": "marktplaats-pp-mcp"
    }
  }
}
```

</details>

## Health Check

```bash
marktplaats-pp-cli doctor
```

Verifies configuration and connectivity to the API.

## Configuration

Config file: `~/.config/marktplaats-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

## Troubleshooting
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

### API-specific

- **search returns empty for a query that works in the browser** — Check filters: priceFrom/priceTo are in CENTS not euros; postcode without distance-meters is ignored.
- **sync hits the 5000-listing cap on broad queries** — Pass `--slice-prices` to bucket the query by price range and stitch results.
- **detail command returns empty** — Marktplaats moved the embedded JSON block — run `marktplaats-pp-cli doctor` to verify the extractor still matches.

---

## Sources & Inspiration

This CLI was built by studying these projects and resources:

- [**marktplaats-scraper-tool**](https://github.com/jensjeflensje/marktplaats-scraper-tool) — Python (30 stars)
- [**mpscraper**](https://github.com/timvink/mpscraper) — R (20 stars)
- [**chadsr/marktplaats-scraper**](https://github.com/chadsr/marktplaats-scraper) — Go (15 stars)
- [**MarktplaatsCrawler**](https://github.com/GreenpantsDeveloper/MarktplaatsCrawler) — Python (10 stars)
- [**nagsterFVZ/marktplaats-scraper**](https://github.com/nagsterFVZ/marktplaats-scraper) — Python (5 stars)

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
