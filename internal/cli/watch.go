// Hand-authored novel feature for marktplaats-pp-cli.

package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

type watchEntry struct {
	ID             int               `json:"id"`
	Query          string            `json:"query"`
	Filters        map[string]string `json:"filters,omitempty"`
	Label          string            `json:"label,omitempty"`
	CreatedAt      string            `json:"created_at"`
	LastSyncedAt   string            `json:"last_synced_at,omitempty"`
	LastReportedAt string            `json:"last_reported_at,omitempty"`
	SeenItemIDs    []string          `json:"seen_item_ids,omitempty"`
}

type watchState struct {
	Watches []watchEntry `json:"watches"`
	NextID  int          `json:"next_id"`
}

func watchesPath() (string, error) {
	home, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "marktplaats-pp-cli")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "watches.json"), nil
}

func loadWatches() (*watchState, error) {
	path, err := watchesPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &watchState{NextID: 1}, nil
	}
	if err != nil {
		return nil, err
	}
	var s watchState
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parsing watches.json: %w", err)
	}
	if s.NextID == 0 {
		s.NextID = 1
	}
	return &s, nil
}

func saveWatches(s *watchState) error {
	path, err := watchesPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func newWatchCmd(flags *rootFlags) *cobra.Command {
	var label string
	var priceFrom, priceTo, distanceMeters int
	var postcode, sortBy, sortOrder, l1, l2 string
	cmd := &cobra.Command{
		Use:         "watch <query>",
		Short:       "Save a Marktplaats search so 'sync' (via 'new') will rerun it",
		Long:        "Save a search query plus filters as a watch. Run 'marktplaats-pp-cli new' to sync all watches and report listings that appeared since the last run. Watches live in ~/.config/marktplaats-pp-cli/watches.json.",
		Example:     "  marktplaats-pp-cli watch \"vintage cannondale\" --price-to 50000\n  marktplaats-pp-cli watch fiets --postcode 1011AA --distance-meters 25000 --label \"amsterdam-fietsen\"",
		Annotations: map[string]string{"pp:hand-authored": "true"},
		Args:        cobra.MinimumNArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			query := args[0]
			s, err := loadWatches()
			if err != nil {
				return configErr(err)
			}
			filters := map[string]string{}
			if priceFrom > 0 {
				filters["priceFrom"] = strconv.Itoa(priceFrom)
			}
			if priceTo > 0 {
				filters["priceTo"] = strconv.Itoa(priceTo)
			}
			if postcode != "" {
				filters["postcode"] = postcode
			}
			if distanceMeters > 0 {
				filters["distanceMeters"] = strconv.Itoa(distanceMeters)
			}
			if sortBy != "" {
				filters["sortBy"] = sortBy
			}
			if sortOrder != "" {
				filters["sortOrder"] = sortOrder
			}
			if l1 != "" {
				filters["l1CategoryId"] = l1
			}
			if l2 != "" {
				filters["l2CategoryId"] = l2
			}
			w := watchEntry{
				ID:        s.NextID,
				Query:     query,
				Filters:   filters,
				Label:     label,
				CreatedAt: time.Now().UTC().Format(time.RFC3339),
			}
			s.Watches = append(s.Watches, w)
			s.NextID++
			if err := saveWatches(s); err != nil {
				return configErr(err)
			}
			return printJSONFiltered(cmd.OutOrStdout(), w, flags)
		},
	}
	cmd.Flags().StringVar(&label, "label", "", "Optional human-readable label for the watch")
	cmd.Flags().IntVar(&priceFrom, "price-from", 0, "Minimum price in euro cents")
	cmd.Flags().IntVar(&priceTo, "price-to", 0, "Maximum price in euro cents")
	cmd.Flags().StringVar(&postcode, "postcode", "", "Center postcode for distance-based filtering")
	cmd.Flags().IntVar(&distanceMeters, "distance-meters", 0, "Maximum distance from postcode in meters")
	cmd.Flags().StringVar(&sortBy, "sort-by", "", "Sort field: SORT_INDEX, PRICE, DATE")
	cmd.Flags().StringVar(&sortOrder, "sort-order", "", "Sort direction: INCREASING or DECREASING")
	cmd.Flags().StringVar(&l1, "l1-category-id", "", "Top-level category ID")
	cmd.Flags().StringVar(&l2, "l2-category-id", "", "Sub-category ID")
	return cmd
}

func newWatchesCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:         "watches",
		Short:       "List saved Marktplaats watches",
		Example:     "  marktplaats-pp-cli watches --json",
		Annotations: map[string]string{"pp:hand-authored": "true", "mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := loadWatches()
			if err != nil {
				return configErr(err)
			}
			sort.Slice(s.Watches, func(i, j int) bool { return s.Watches[i].ID < s.Watches[j].ID })
			return printJSONFiltered(cmd.OutOrStdout(), s.Watches, flags)
		},
	}
	return cmd
}

func newUnwatchCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:         "unwatch <watch-id>",
		Short:       "Remove a saved Marktplaats watch by id",
		Example:     "  marktplaats-pp-cli unwatch 3",
		Annotations: map[string]string{"pp:hand-authored": "true"},
		Args:        cobra.MinimumNArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				return nil
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return usageErr(fmt.Errorf("watch-id must be an integer: %s", args[0]))
			}
			s, err := loadWatches()
			if err != nil {
				return configErr(err)
			}
			before := len(s.Watches)
			out := s.Watches[:0]
			var removed *watchEntry
			for _, w := range s.Watches {
				if w.ID == id {
					tmp := w
					removed = &tmp
					continue
				}
				out = append(out, w)
			}
			s.Watches = out
			if len(s.Watches) == before {
				return notFoundErr(fmt.Errorf("no watch with id %d", id))
			}
			if err := saveWatches(s); err != nil {
				return configErr(err)
			}
			return printJSONFiltered(cmd.OutOrStdout(), map[string]any{"removed": removed, "remaining": len(s.Watches)}, flags)
		},
	}
	return cmd
}
