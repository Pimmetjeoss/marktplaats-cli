// Hand-authored novel feature for marktplaats-pp-cli.
//
// 'detail' fetches a listing's VIP HTML page and extracts the embedded
// window.__CONFIG__ JSON blob, which contains the full listing payload
// (description, attributes, seller details). This avoids fragile DOM scraping.

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// extractConfigJSON locates the `window.__CONFIG__ = { ... };` assignment and
// returns the JSON object between the matched braces. Uses a brace counter so
// nested objects don't terminate the match early (a non-greedy regex would).
func extractConfigJSON(html string) (string, bool) {
	const marker = "window.__CONFIG__"
	idx := strings.Index(html, marker)
	if idx < 0 {
		return "", false
	}
	// Find the opening brace after the marker.
	rest := html[idx+len(marker):]
	start := strings.Index(rest, "{")
	if start < 0 {
		return "", false
	}
	depth := 0
	inString := false
	escape := false
	for i := start; i < len(rest); i++ {
		ch := rest[i]
		if escape {
			escape = false
			continue
		}
		if inString {
			if ch == '\\' {
				escape = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return rest[start : i+1], true
			}
		}
	}
	return "", false
}

func newDetailCmd(flags *rootFlags) *cobra.Command {
	var rawHTML bool
	cmd := &cobra.Command{
		Use:   "detail <itemId-or-vipUrl>",
		Short: "Fetch a single listing's full detail by extracting embedded JSON from its VIP page",
		Long: `Fetch a Marktplaats listing's VIP page and parse the embedded window.__CONFIG__ JSON.

Accepts either:
  * A full VIP path (e.g. /v/category/sub/m1234567890-slug) from a search result's vipUrl field
  * A full https://www.marktplaats.nl/v/... URL
  * A bare itemId (e.g. m1234567890) — the CLI then has to guess the slug, which fails for many items; prefer the vipUrl form returned by 'listings'.

The result is the embedded payload trimmed to the listing object so '--select' works on dotted paths like 'title' or 'attributes'.`,
		Example:     "  marktplaats-pp-cli detail /v/fietsen-en-brommers/fietsen-dames-damesfietsen/m2397673689-partij-2e-hands-fietsen-inruil-fietsen --json --select title,priceCents,description",
		Annotations: map[string]string{"pp:hand-authored": "true", "mcp:read-only": "true"},
		Args:        cobra.MinimumNArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			arg := args[0]
			vipURL, err := resolveVipURL(arg)
			if err != nil {
				return usageErr(err)
			}
			html, err := fetchVip(vipURL)
			if err != nil {
				return apiErr(err)
			}
			if rawHTML {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), html)
				return nil
			}
			cfgJSON, ok := extractConfigJSON(html)
			if !ok {
				return apiErr(fmt.Errorf("could not locate window.__CONFIG__ in VIP page; Marktplaats may have changed the markup"))
			}
			var payload map[string]json.RawMessage
			if err := json.Unmarshal([]byte(cfgJSON), &payload); err != nil {
				return apiErr(fmt.Errorf("parsing window.__CONFIG__ JSON: %w", err))
			}
			listing := pickListing(payload)
			if listing == nil {
				return printJSONFiltered(cmd.OutOrStdout(), payload, flags)
			}
			return printJSONFiltered(cmd.OutOrStdout(), listing, flags)
		},
	}
	cmd.Flags().BoolVar(&rawHTML, "raw-html", false, "Print the raw VIP HTML instead of the extracted JSON (debug)")
	return cmd
}

func resolveVipURL(arg string) (string, error) {
	if strings.HasPrefix(arg, "https://www.marktplaats.nl") {
		return strings.TrimPrefix(arg, "https://www.marktplaats.nl"), nil
	}
	if strings.HasPrefix(arg, "/v/") {
		return arg, nil
	}
	if strings.HasPrefix(arg, "m") && len(arg) >= 10 {
		// Bare itemId. We don't know the category slug; the unguessable path
		// pattern means we can't construct a working URL deterministically.
		return "", fmt.Errorf("bare itemId %q has no associated VIP URL on hand. Pass the full vipUrl from `listings` (the field looks like `/v/<category>/.../m12345-...`)", arg)
	}
	return "", fmt.Errorf("not a Marktplaats VIP URL or itemId: %q", arg)
}

func fetchVip(vipPath string) (string, error) {
	url := "https://www.marktplaats.nl" + vipPath
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "marktplaats-cli/0.1 (+https://github.com/Pimmetjeoss/marktplaats-cli)")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("VIP page returned HTTP %d for %s", resp.StatusCode, url)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func pickListing(payload map[string]json.RawMessage) any {
	// The full payload is large and varies; look for the most useful subset.
	for _, key := range []string{"adItem", "listing", "ad", "vipData"} {
		if raw, ok := payload[key]; ok {
			var v any
			if err := json.Unmarshal(raw, &v); err == nil {
				return v
			}
		}
	}
	return nil
}
