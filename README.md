# pick-route

A small, dependency-free Go module for **warehouse picking route optimization**
(logistics & warehouse heatmap domain, task 184).

It imports a warehouse layout (shelf / aisle / exit coordinates from CSV) and
order data (SKU / location / pick time from CSV), then:

- computes **Manhattan distances** between locations,
- classifies picking locations with **ABC analysis** by pick frequency,
- builds an optimized pick walk using **TSP approximations**:
  - Nearest-Neighbor construction
  - 2-opt improvement
  - Or-opt improvement

All computation uses only the Go standard library. There is no network access.

## CLI usage

Build and run:

```bash
go build ./...
go run . -warehouse example/warehouse.csv -orders example/orders.csv
```

Flags:

| flag          | meaning                          | required |
|---------------|----------------------------------|----------|
| `-warehouse`  | path to warehouse layout CSV     | yes      |
| `-orders`     | path to order data CSV           | yes      |

Exit codes:

- `0`  success (prints ABC summary + route distances)
- `1`  input unreadable / malformed (clear message on stderr)
- `2`  missing required arguments (usage on stderr)

### Example files

- `example/warehouse.csv` — header `id,x,y,type`; one `exit` row at `0,0`
  (id `EXIT`) and several `shelf` rows (`S1`..`S5`).
- `example/orders.csv` — header `order_id,sku,loc,pick_seconds`; rows that
  reference the shelf ids above.

### Sample output

Running the happy path prints the warehouse summary, the ABC classification
counts and per-location frequencies, and the three route distances (NN, 2-opt,
Or-opt) with the Nearest-Neighbor walk.

## Packages

- `internal/layout` — `Point`, `Warehouse`, CSV parsing, Manhattan distance.
- `internal/order`  — `Pick` parsing, visit locations, frequency, ABC classify.
- `internal/route`  — `NearestNeighbor`, `TwoOpt`, `OrOpt`, `TotalDistance`.

## Tests

```bash
go test ./...
```
