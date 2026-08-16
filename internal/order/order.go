// Package order parses picking orders and derives frequency / ABC analytics.
package order

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Pick is a single order line: which SKU, at which location, taking Seconds.
type Pick struct {
	OrderID, SKU, Loc string
	Seconds           int
}

// isBlank reports whether every field in a CSV record is empty.
func isBlank(rec []string) bool {
	for _, f := range rec {
		if strings.TrimSpace(f) != "" {
			return false
		}
	}
	return true
}

// ParseOrders reads a CSV of picks.
// Expected header: order_id,sku,loc,pick_seconds.
// Returns an error if the file is missing or malformed.
func ParseOrders(path string) ([]Pick, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open orders file: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read orders csv: %w", err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("orders file has no data rows")
	}
	if len(records[0]) < 4 {
		return nil, fmt.Errorf("orders header must have 4 columns")
	}

	var picks []Pick
	for i, rec := range records[1:] {
		if isBlank(rec) {
			continue
		}
		if len(rec) < 4 {
			return nil, fmt.Errorf("orders row %d has insufficient columns", i+2)
		}
		sec, err := strconv.Atoi(strings.TrimSpace(rec[3]))
		if err != nil {
			return nil, fmt.Errorf("orders row %d pick_seconds not integer: %w", i+2, err)
		}
		picks = append(picks, Pick{
			OrderID: strings.TrimSpace(rec[0]),
			SKU:     strings.TrimSpace(rec[1]),
			Loc:     strings.TrimSpace(rec[2]),
			Seconds: sec,
		})
	}
	return picks, nil
}

// VisitLocations returns unique location ids in first-appearance order.
func VisitLocations(picks []Pick) []string {
	seen := make(map[string]bool)
	var out []string
	for _, p := range picks {
		if !seen[p.Loc] {
			seen[p.Loc] = true
			out = append(out, p.Loc)
		}
	}
	return out
}

// Frequencies counts visits per location. nil input yields an empty non-nil map.
func Frequencies(picks []Pick) map[string]int {
	var m map[string]int
	for _, p := range picks {
		m[p.Loc]++
	}
	return m
}

// ABCClassify splits locations into A (~top 70% cumulative frequency),
// B (next ~20%), C (rest). nil input yields non-nil empty maps.
// Classification is deterministic (frequency desc, then id asc as tiebreak).
func ABCClassify(freq map[string]int) (map[string]rune, map[rune]int) {
	class := make(map[string]rune)
	counts := map[rune]int{'A': 0, 'B': 0, 'C': 0}
	if len(freq) == 0 {
		return class, counts
	}

	type item struct {
		loc string
		f   int
	}
	var items []item
	total := 0
	for loc, f := range freq {
		items = append(items, item{loc, f})
		total += f
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].f != items[j].f {
			return items[i].f > items[j].f
		}
		return items[i].loc < items[j].loc
	})

	cum := 0
	for idx, it := range items {
		cum += it.f
		ratio := float64(cum) / float64(total)
		var c rune
		if idx == 0 {
			// The single most-frequent location is always A.
			c = 'A'
		} else if ratio <= 0.70 {
			c = 'A'
		} else if ratio <= 0.90 {
			c = 'B'
		} else {
			c = 'C'
		}
		class[it.loc] = c
		counts[c]++
	}
	return class, counts
}
