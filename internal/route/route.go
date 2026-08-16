// Package route builds picking walks with TSP approximations.
package route

import (
	"pick-route/internal/layout"
)

// Point is an alias for layout.Point so route APIs share the layout type.
type Point = layout.Point

// NearestNeighbor builds a pick walk starting at start, greedily extending to
// the closest unvisited location. It returns the full permutation (start first)
// and its total Manhattan distance.
func NearestNeighbor(locs []Point, start Point) ([]Point, float64) {
	if len(locs) == 0 {
		return []Point{start}, 0
	}
	remaining := make([]Point, len(locs))
	copy(remaining, locs)
	visited := make([]bool, len(locs))

	perm := []Point{start}
	cur := start
	total := 0.0
	for len(perm) <= len(locs) {
		best := -1
		bestDist := 0.0
		for i := range remaining {
			if visited[i] {
				continue
			}
			d := layout.Manhattan(cur, remaining[i])
			if best == -1 || d < bestDist {
				best = i
				bestDist = d
			}
		}
		visited[best] = true
		cur = remaining[best]
		perm = append(perm, cur)
		total += bestDist
	}
	return perm, total
}

// TwoOpt improves a Nearest-Neighbor walk with deterministic 2-opt moves
// (reverse internal segments). The start point stays first. The returned
// distance is never worse than the Nearest-Neighbor distance.
func TwoOpt(locs []Point, start Point) ([]Point, float64) {
	perm, _ := NearestNeighbor(locs, start)
	improved := true
	for improved {
		improved = false
		for i := 1; i < len(perm)-2; i++ {
			for j := i + 1; j < len(perm)-1; j++ {
				a, b := perm[i-1], perm[i]
				c, d := perm[j], perm[j+1]
				before := layout.Manhattan(a, b) + layout.Manhattan(c, d)
				after := layout.Manhattan(a, c) + layout.Manhattan(b, d)
				if after < before-1e-9 {
					reverse(perm[i : j+1])
					improved = true
				}
			}
		}
	}
	return perm, TotalDistance(perm, layout.Manhattan)
}

// OrOpt improves a Nearest-Neighbor walk by moving single points to better
// positions (Or-opt local search). The start point stays first.
func OrOpt(locs []Point, start Point) ([]Point, float64) {
	perm, _ := NearestNeighbor(locs, start)
	improved := true
	for improved {
		improved = false
		n := len(perm)
		for i := 1; i < n-1; i++ {
			for j := 1; j < n-1; j++ {
				if j == i || j == i-1 {
					continue
				}
				cand := movePoint(perm, i, j)
				cur := TotalDistance(perm, layout.Manhattan)
				nd := TotalDistance(cand, layout.Manhattan)
				if nd < cur-1e-9 {
					perm = cand
					improved = true
				}
			}
		}
	}
	return perm, TotalDistance(perm, layout.Manhattan)
}

// TotalDistance sums the edge lengths of a permutation using the given metric.
func TotalDistance(perm []Point, dist func(Point, Point) float64) float64 {
	total := 0.0
	for i := 1; i < len(perm); i++ {
		total += dist(perm[i-1], perm[i])
	}
	return total
}

// reverse reverses a slice segment in place.
func reverse(s []Point) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

// movePoint removes the point at index i and reinserts it after index j.
func movePoint(perm []Point, i, j int) []Point {
	p := perm[i]
	tmp := make([]Point, 0, len(perm)-1)
	for k := range perm {
		if k == i {
			continue
		}
		tmp = append(tmp, perm[k])
	}
	jInTmp := j
	if j > i {
		jInTmp = j - 1
	}
	res := make([]Point, 0, len(tmp)+1)
	res = append(res, tmp[:jInTmp+1]...)
	res = append(res, p)
	res = append(res, tmp[jInTmp+1:]...)
	return res
}
