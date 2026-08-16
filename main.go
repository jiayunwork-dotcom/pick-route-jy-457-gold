// Command pick-route is a CLI for warehouse picking route optimization.
// It only parses flags and wires the internal layout/order/route packages.
package main

import (
	"flag"
	"fmt"
	"os"

	"pick-route/internal/layout"
	"pick-route/internal/order"
	"pick-route/internal/route"
)

func main() {
	fs := flag.NewFlagSet("pick-route", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	whPath := fs.String("warehouse", "", "path to warehouse layout CSV")
	ordPath := fs.String("orders", "", "path to orders CSV")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if *whPath == "" || *ordPath == "" {
		fmt.Fprintln(os.Stderr, "usage: pick-route -warehouse <path> -orders <path>")
		os.Exit(2)
	}
	if err := run(*whPath, *ordPath); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run executes the full pipeline and prints the summary to stdout.
func run(whPath, ordPath string) error {
	w, err := layout.ParseWarehouse(whPath)
	if err != nil {
		return fmt.Errorf("warehouse: %w", err)
	}
	picks, err := order.ParseOrders(ordPath)
	if err != nil {
		return fmt.Errorf("orders: %w", err)
	}

	freq := order.Frequencies(picks)
	class, counts := order.ABCClassify(freq)

	locsByID := make(map[string]layout.Point, len(w.Points))
	for _, p := range w.Points {
		locsByID[p.ID] = p
	}
	visitLocs := order.VisitLocations(picks)
	routePoints := make([]layout.Point, 0, len(visitLocs))
	for _, loc := range visitLocs {
		pt, ok := locsByID[loc]
		if !ok {
			return fmt.Errorf("order location %q not found in warehouse", loc)
		}
		routePoints = append(routePoints, pt)
	}

	nnPerm, nnDist := route.NearestNeighbor(routePoints, w.Exit)
	toPerm, toDist := route.TwoOpt(routePoints, w.Exit)
	orPerm, orDist := route.OrOpt(routePoints, w.Exit)

	fmt.Println("=== Warehouse ===")
	fmt.Printf("points=%d exit=%s\n", len(w.Points), w.Exit.ID)
	fmt.Println("=== ABC Classification ===")
	fmt.Printf("A=%d B=%d C=%d\n", counts['A'], counts['B'], counts['C'])
	for _, loc := range visitLocs {
		fmt.Printf("  %s: freq=%d class=%c\n", loc, freq[loc], class[loc])
	}
	fmt.Println("=== Route Optimization ===")
	fmt.Printf("NearestNeighbor: dist=%.2f stops=%d\n", nnDist, len(nnPerm))
	fmt.Printf("TwoOpt:          dist=%.2f stops=%d\n", toDist, len(toPerm))
	fmt.Printf("OrOpt:           dist=%.2f stops=%d\n", orDist, len(orPerm))
	fmt.Println("NearestNeighbor path:")
	for i, p := range nnPerm {
		fmt.Printf("  %d: %s (%.0f,%.0f)\n", i, p.ID, p.X, p.Y)
	}
	return nil
}
