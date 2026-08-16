// Package layout parses warehouse layouts and computes Manhattan distances.
package layout

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Point is a single coordinate in the warehouse. IsExit marks the packing exit.
type Point struct {
	ID     string
	X, Y   float64
	IsExit bool
}

// Warehouse holds all points and a reference to the exit point.
type Warehouse struct {
	Points []Point
	Exit   Point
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

// ParseWarehouse reads a CSV warehouse layout.
// Expected header: id,x,y,type. One row must have type=exit.
// Returns an error if the file is missing, malformed, or has no exit point.
func ParseWarehouse(path string) (Warehouse, error) {
	f, err := os.Open(path)
	if err != nil {
		return Warehouse{}, fmt.Errorf("open warehouse file: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return Warehouse{}, fmt.Errorf("read warehouse csv: %w", err)
	}
	if len(records) < 2 {
		return Warehouse{}, fmt.Errorf("warehouse file has no data rows")
	}
	if len(records[0]) < 4 {
		return Warehouse{}, fmt.Errorf("warehouse header must have 4 columns")
	}

	var w Warehouse
	foundExit := false
	for i, rec := range records[1:] {
		if isBlank(rec) {
			continue
		}
		if len(rec) < 4 {
			return Warehouse{}, fmt.Errorf("warehouse row %d has insufficient columns", i+2)
		}
		id := strings.TrimSpace(rec[0])
		x, err := strconv.ParseFloat(strings.TrimSpace(rec[1]), 64)
		if err != nil {
			return Warehouse{}, fmt.Errorf("warehouse row %d x not numeric: %w", i+2, err)
		}
		y, err := strconv.ParseFloat(strings.TrimSpace(rec[2]), 64)
		if err != nil {
			return Warehouse{}, fmt.Errorf("warehouse row %d y not numeric: %w", i+2, err)
		}
		typ := strings.TrimSpace(rec[3])
		p := Point{ID: id, X: x, Y: y, IsExit: typ == "exit"}
		w.Points = append(w.Points, p)
		if p.IsExit {
			w.Exit = p
			foundExit = true
		}
	}
	if !foundExit {
		return Warehouse{}, fmt.Errorf("warehouse has no exit point")
	}
	return w, nil
}

// Manhattan returns the Manhattan distance |dx|+|dy| between two points.
func Manhattan(a, b Point) float64 {
	dx := a.X - b.X
	if dx < 0 {
		dx = -dx
	}
	dy := a.Y - b.Y
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}

// Distance returns the Manhattan distance between two points in the warehouse.
func (w Warehouse) Distance(a, b Point) float64 {
	return Manhattan(a, b)
}
