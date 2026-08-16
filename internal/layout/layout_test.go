package layout_test

import (
	"os"
	"path/filepath"
	"testing"

	"pick-route/internal/layout"
)

// TestParseWarehouse checks error handling for a missing file and that a
// well-formed file yields a warehouse with the exit point set.
func TestParseWarehouse(t *testing.T) {
	// Missing file must return an error (category: error).
	if _, err := layout.ParseWarehouse("/nonexistent/path/warehouse.csv"); err == nil {
		t.Fatal("expected error for missing file, got nil")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "wh.csv")
	content := "id,x,y,type\nEXIT,0,0,exit\nS1,1,2,shelf\nS2,3,4,shelf\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	w, err := layout.ParseWarehouse(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !w.Exit.IsExit || w.Exit.ID != "EXIT" {
		t.Fatalf("exit not parsed correctly: %+v", w.Exit)
	}
	if len(w.Points) != 3 {
		t.Fatalf("expected 3 points, got %d", len(w.Points))
	}

	// No exit point must error.
	bad := filepath.Join(dir, "noexit.csv")
	os.WriteFile(bad, []byte("id,x,y,type\nS1,1,2,shelf\n"), 0o644)
	if _, err := layout.ParseWarehouse(bad); err == nil {
		t.Fatal("expected error when no exit point present")
	}
}

// TestManhattanDistance checks that Manhattan distance equals |dx|+|dy| and
// that Warehouse.Distance delegates to it (category: other).
func TestManhattanDistance(t *testing.T) {
	a := layout.Point{X: 0, Y: 0}
	b := layout.Point{X: 3, Y: 4}
	if got := layout.Manhattan(a, b); got != 7 {
		t.Fatalf("expected Manhattan 7, got %v", got)
	}
	w := layout.Warehouse{}
	if got := w.Distance(a, b); got != 7 {
		t.Fatalf("expected Distance 7, got %v", got)
	}
}
