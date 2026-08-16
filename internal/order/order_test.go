package order_test

import (
	"os"
	"path/filepath"
	"testing"

	"pick-route/internal/order"
)

// TestParseOrders checks the returned slice length/content and that a missing
// file errors (category: slice).
func TestParseOrders(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "orders.csv")
	content := "order_id,sku,loc,pick_seconds\nO1,K1,S1,10\nO2,K2,S2,20\nO3,K3,S1,15\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	picks, err := order.ParseOrders(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(picks) != 3 {
		t.Fatalf("expected 3 picks, got %d", len(picks))
	}
	if picks[0].SKU != "K1" || picks[0].Loc != "S1" || picks[0].Seconds != 10 {
		t.Fatalf("first pick parsed incorrectly: %+v", picks[0])
	}
	if picks[2].Loc != "S1" {
		t.Fatalf("third pick loc should be S1, got %s", picks[2].Loc)
	}

	// Missing file must error.
	if _, err := order.ParseOrders("/no/such/file.csv"); err == nil {
		t.Fatal("expected error for missing orders file")
	}
}

// TestFrequencies checks counts and that nil input yields a non-nil empty map
// (category: nil).
func TestFrequencies(t *testing.T) {
	m := order.Frequencies(nil)
	if m == nil {
		t.Fatal("expected non-nil map for nil input")
	}
	if len(m) != 0 {
		t.Fatalf("expected empty map, got %d entries", len(m))
	}

	picks := []order.Pick{
		{Loc: "S1"}, {Loc: "S1"}, {Loc: "S2"}, {Loc: "S3"}, {Loc: "S2"},
	}
	m = order.Frequencies(picks)
	if m["S1"] != 2 || m["S2"] != 2 || m["S3"] != 1 {
		t.Fatalf("unexpected frequencies: %v", m)
	}
}

// TestABCClassify checks A/B/C assignment and that nil input yields non-nil
// maps (category: other).
func TestABCClassify(t *testing.T) {
	class, counts := order.ABCClassify(nil)
	if class == nil || counts == nil {
		t.Fatal("expected non-nil maps for nil input")
	}

	freq := map[string]int{"S1": 50, "S2": 30, "S3": 15, "S4": 5}
	class, counts = order.ABCClassify(freq)
	// total = 100. Sorted desc: S1(50) A, S2(80) B, S3(95) C, S4(100) C.
	if class["S1"] != 'A' {
		t.Fatalf("S1 expected A, got %c", class["S1"])
	}
	if class["S2"] != 'B' {
		t.Fatalf("S2 expected B, got %c", class["S2"])
	}
	if class["S3"] != 'C' || class["S4"] != 'C' {
		t.Fatalf("S3/S4 expected C, got %c/%c", class["S3"], class["S4"])
	}
	if counts['A'] != 1 || counts['B'] != 1 || counts['C'] != 2 {
		t.Fatalf("unexpected counts: %v", counts)
	}
}
