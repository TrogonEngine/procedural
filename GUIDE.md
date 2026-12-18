# Trogon Procedural

Generate data from graphs of small functions. The same seed gives the same result for a whole map or one chunk, whatever the order. [Trogon Worlds](https://github.com/TrogonEngine/worlds) builds terrain with it.

[Documentation](https://trogonengine.github.io/docs/procedural/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/procedural@latest
```

Needs Go 1.27 or later.

| Task | Set up | Evaluate |
| --- | --- | --- |
| Compute one or more integers at each X/Z coordinate | [`Compile`](graph.go) | `Graph.Walk` emits one coordinate at a time in row order |
| Place objects with typed operations and subgraphs | [`CompileLayout`](layout.go) | `Plan.Run` returns values in `Layout.Outputs` order |
| Rebuild a layout after local edits | [`Plan.Cells`](cells.go) on a compiled layout | `Cells.Update` returns the cells it evaluated |

## Fields on a grid

This [example](example_test.go) computes `2*x + z`. A region includes its minimum and excludes its maximum. X increases within each row, then Z advances to the next row. The four heights are `-2, 0, -1, 1`.

Use the following snippet inside a function taking `ctx context.Context` and returning `error`. Import `context`, `fmt` and `github.com/trogonengine/procedural`.

```go
g, err := procedural.Compile([]procedural.Node{
    {ID: "height", Eval: func(s procedural.Sample, _ []int64) (int64, error) {
        return 2*int64(s.X) + int64(s.Z), nil
    }},
}, "height")
if err != nil {
    return err
}
r := procedural.Region{MinX: -1, MaxX: 1, MaxZ: 2}
return g.Walk(ctx, 42, r, func(x, z int32, values []int64) error {
    fmt.Println(x, z, values[0])
    return nil
})
```

The callback receives values in the order requested at compile time. Copy any values you keep because the next callback reuses the slice. Discard partial results on error.

Keep evaluators pure and node IDs stable. For random choices, call `RandomAt` with absolute coordinates and a distinct channel per choice. This keeps overlapping chunks in agreement. One walk can evaluate up to 16,777,216 nodes in total, counting all active nodes at each coordinate.

## Points and instances

The [forest and bookshelf](layout_example_test.go) share one subgraph. [`Scatter`](ops.go) puts at most one point in each spacing-sized square. `Thin` gives each point a chance to survive (`700` means 70%). `Exclude` clears a box on X/Z. `Place` attaches an asset to each remaining point.

Pins carry scalars, bounds, points or instances. The compiler validates even unused calls, names both ends of a type mismatch and reports cycles through nested subgraphs.

## Regenerate only what changed

1. Call `plan.Cells(seed, size, region)` with a positive cell size. It includes every full cell overlapping the X/Z region, up to 65,536 cells.
2. Call `cells.Update(ctx, workers)` to generate them. The order of the cells and the number of workers do not change the result. A worker count below one uses `GOMAXPROCS`. Read a single cell with `At` or merge all cells in row order with `Result`.
3. Replace a constant with `Set` using its full node path and the original type. Keep its slices unchanged. Call `Update` again. A failed or cancelled update leaves the previous results intact and the pending edits ready to retry.

Set an operation's `Reach` to the distance on X and Z that it needs to read beyond a cell. For example, with a reach of one, a point just outside the grid can affect a cell at its edge. Each output point still belongs to just one cell. [The cell tests](cells_test.go) compare different schedules with a whole-layout run. Use `Plan.Run` for operations that reduce points or instances to a scalar or bounds.

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

[MIT](LICENSE).
