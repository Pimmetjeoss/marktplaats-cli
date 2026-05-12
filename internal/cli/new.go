// Hand-authored novel feature for marktplaats-pp-cli.
//
// 'new' syncs every saved watch and reports listings that appeared since the
// last invocation. State lives in ~/.config/marktplaats-pp-cli/watches.json:
// each watch tracks SeenItemIDs across runs and LastReportedAt records when
// the user last consumed the diff.

package cli

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

type newHit struct {
	WatchID    int    `json:"watch_id"`
	WatchLabel string `json:"watch_label,omitempty"`
	WatchQuery string `json:"watch_query"`
	ItemID     string `json:"item_id"`
	Title      string `json:"title"`
	PriceCents int    `json:"price_cents"`
	PriceType  string `json:"price_type,omitempty"`
	CityName   string `json:"city_name,omitempty"`
	VipURL     string `json:"vip_url,omitempty"`
	SellerName string `json:"seller_name,omitempty"`
	FirstSeen  string `json:"first_seen_at"`
}

func newNewCmd(flags *rootFlags) *cobra.Command {
	var limit int
	var noUpdate bool
	cmd := &cobra.Command{
		Use:         "new",
		Short:       "Show listings first observed since the previous run of saved watches",
		Long:        "Syncs every saved watch against Marktplaats, then reports listings whose itemId was not seen in any previous run. After reporting, marks the new ids as seen so the next 'new' run starts from a fresh baseline. Combine with `--no-update` to peek without advancing the cursor.",
		Example:     "  marktplaats-pp-cli new --json --select watch_query,title,price_cents,vip_url",
		Annotations: map[string]string{"pp:hand-authored": "true", "mcp:read-only": "false"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			s, err := loadWatches()
			if err != nil {
				return configErr(err)
			}
			if len(s.Watches) == 0 {
				return printJSONFiltered(cmd.OutOrStdout(), map[string]any{"hits": []newHit{}, "message": "no saved watches; create one with `marktplaats-pp-cli watch <query>`"}, flags)
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}
			now := time.Now().UTC().Format(time.RFC3339)
			var hits []newHit
			for idx := range s.Watches {
				w := &s.Watches[idx]
				params := map[string]string{
					"query":  w.Query,
					"limit":  strconv.Itoa(limit),
					"offset": "0",
				}
				for k, v := range w.Filters {
					params[k] = v
				}
				data, err := c.Get("/lrp/api/search", params)
				if err != nil {
					return apiErr(fmt.Errorf("watch %d (%q): %w", w.ID, w.Query, err))
				}
				resp, parsed := parseSearchPayload(data)
				seen := map[string]bool{}
				for _, id := range w.SeenItemIDs {
					seen[id] = true
				}
				var newIDs []string
				for _, item := range parsed {
					if item.ItemID == "" || seen[item.ItemID] {
						continue
					}
					hits = append(hits, newHit{
						WatchID:    w.ID,
						WatchLabel: w.Label,
						WatchQuery: w.Query,
						ItemID:     item.ItemID,
						Title:      item.Title,
						PriceCents: item.PriceCents,
						PriceType:  item.PriceType,
						CityName:   item.CityName,
						VipURL:     item.VipURL,
						SellerName: item.SellerName,
						FirstSeen:  now,
					})
					newIDs = append(newIDs, item.ItemID)
				}
				if !noUpdate {
					w.SeenItemIDs = append(w.SeenItemIDs, newIDs...)
					w.LastSyncedAt = now
					if len(newIDs) > 0 {
						w.LastReportedAt = now
					}
				}
				_ = resp
			}
			if !noUpdate {
				if err := saveWatches(s); err != nil {
					return configErr(err)
				}
			}
			return printJSONFiltered(cmd.OutOrStdout(), map[string]any{"hits": hits, "watch_count": len(s.Watches), "synced_at": now}, flags)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 30, "Listings per watch to fetch per sync")
	cmd.Flags().BoolVar(&noUpdate, "no-update", false, "Report new listings without marking them seen (preview mode)")
	return cmd
}

type searchItem struct {
	ItemID     string
	Title      string
	PriceCents int
	PriceType  string
	CityName   string
	VipURL     string
	SellerName string
}

func parseSearchPayload(data json.RawMessage) (map[string]any, []searchItem) {
	var resp struct {
		Listings []struct {
			ItemID    string `json:"itemId"`
			Title     string `json:"title"`
			PriceInfo struct {
				PriceCents int    `json:"priceCents"`
				PriceType  string `json:"priceType"`
			} `json:"priceInfo"`
			Location struct {
				CityName string `json:"cityName"`
			} `json:"location"`
			VipURL            string `json:"vipUrl"`
			SellerInformation struct {
				SellerName string `json:"sellerName"`
			} `json:"sellerInformation"`
		} `json:"listings"`
	}
	_ = json.Unmarshal(data, &resp)
	out := make([]searchItem, 0, len(resp.Listings))
	for _, l := range resp.Listings {
		out = append(out, searchItem{
			ItemID:     l.ItemID,
			Title:      l.Title,
			PriceCents: l.PriceInfo.PriceCents,
			PriceType:  l.PriceInfo.PriceType,
			CityName:   l.Location.CityName,
			VipURL:     l.VipURL,
			SellerName: l.SellerInformation.SellerName,
		})
	}
	return map[string]any{"count": len(out)}, out
}
