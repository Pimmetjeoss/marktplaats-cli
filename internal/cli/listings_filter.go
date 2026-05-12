// Hand-authored post-filter shim for marktplaats-pp-cli.
//
// Marktplaats's public /lrp/api/search endpoint silently ignores server-side
// price-bound parameters. To make --price-from / --price-to actually narrow
// the result set, we filter listings client-side after the response lands.
// This file augments the generated `listings` command (see promoted_listings.go)
// at runtime: the generated RunE still issues the search, but exposes a hook
// (filterListingsByPriceRange) that prunes the listings array in-place when
// price flags are set.

package cli

import (
	"encoding/json"
)

// filterListingsByPriceRange takes the raw API response, parses the
// "listings" array, drops items outside [fromCents, toCents], and returns
// the reserialized response. Pass 0 for either bound to disable that side
// of the filter. Items with priceCents == 0 (PriceType FREE / FAST_BID
// without a posted price) are excluded whenever any price bound is set,
// because those are typically "wanted" / service ads, not actual sales.
func filterListingsByPriceRange(raw json.RawMessage, fromCents, toCents int) json.RawMessage {
	if fromCents == 0 && toCents == 0 {
		return raw
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return raw
	}
	listingsRaw, ok := envelope["listings"]
	if !ok {
		return raw
	}
	var listings []map[string]json.RawMessage
	if err := json.Unmarshal(listingsRaw, &listings); err != nil {
		return raw
	}
	kept := make([]map[string]json.RawMessage, 0, len(listings))
	for _, l := range listings {
		priceInfoRaw, ok := l["priceInfo"]
		if !ok {
			continue
		}
		var pi struct {
			PriceCents int    `json:"priceCents"`
			PriceType  string `json:"priceType"`
		}
		if err := json.Unmarshal(priceInfoRaw, &pi); err != nil {
			continue
		}
		// Drop items whose priceType is not a real sale price.
		switch pi.PriceType {
		case "FIXED", "MIN_BID":
			// keep
		default:
			continue
		}
		if pi.PriceCents == 0 {
			continue
		}
		if fromCents > 0 && pi.PriceCents < fromCents {
			continue
		}
		if toCents > 0 && pi.PriceCents > toCents {
			continue
		}
		kept = append(kept, l)
	}
	keptRaw, err := json.Marshal(kept)
	if err != nil {
		return raw
	}
	envelope["listings"] = keptRaw
	// Reflect kept count in totalResultCount so consumers see something
	// truthful.
	envelope["totalResultCount"] = json.RawMessage([]byte(itoa(len(kept))))
	out, err := json.Marshal(envelope)
	if err != nil {
		return raw
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	negative := false
	if n < 0 {
		negative = true
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if negative {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
