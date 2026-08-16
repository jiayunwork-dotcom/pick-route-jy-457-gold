package route_test

import (
	"testing"

	"pick-route/internal/route"
)

// TestNearestNeighbor checks that the permutation has length n+1 with the
// start first, every location visited once, and a correct total (category: other).
func TestNearestNeighbor(t *testing.T) {
	locs := []route.Point{
		{ID: "S1", X: 1, Y: 0},
		{ID: "S2", X: 2, Y: 0},
		{ID: "S3", X: 3, Y: 0},
	}
	start := route.Point{ID: "EXIT", X: 0, Y: 0}

	perm, dist := route.NearestNeighbor(locs, start)
	if len(perm) != len(locs)+1 {
		t.Fatalf("expected %d stops, got %d", len(locs)+1, len(perm))
	}
	if perm[0].ID != "EXIT" {
		t.Fatalf("start must be first, got %s", perm[0].ID)
	}
	seen := map[string]bool{}
	for _, p := range perm {
		if seen[p.ID] {
			t.Fatalf("location visited twice: %s", p.ID)
		}
		seen[p.ID] = true
	}
	if dist != 3 {
		t.Fatalf("expected distance 3 along x-axis, got %v", dist)
	}
}

// TestTwoOptNotWorse checks that 2-opt never produces a worse walk than
// Nearest-Neighbor on a constructed case (category: other).
func TestTwoOptNotWorse(t *testing.T) {
	locs := []route.Point{
		{ID: "A", X: 0, Y: 0},
		{ID: "B", X: 10, Y: 0},
		{ID: "C", X: 10, Y: 10},
		{ID: "D", X: 0, Y: 10},
	}
	start := route.Point{ID: "EXIT", X: 5, Y: 5}

	_, nnDist := route.NearestNeighbor(locs, start)
	toPerm, toDist := route.TwoOpt(locs, start)

	if toDist > nnDist+1e-9 {
		t.Fatalf("2-opt worse than NN: nn=%.2f to=%.2f", nnDist, toDist)
	}
	// Permutation must remain a valid walk starting at the exit.
	if toPerm[0].ID != "EXIT" {
		t.Fatalf("2-opt result must start at exit, got %s", toPerm[0].ID)
	}
	if len(toPerm) != len(locs)+1 {
		t.Fatalf("2-opt result has wrong length: %d", len(toPerm))
	}
}
