# Trogon Procedural

Build deterministic graphs of integer fields for games and tools. Use one graph to generate a whole area or the same area in independently streamed chunks. [Trogon Worlds](https://github.com/TrogonEngine/worlds) uses this package for terrain and surface placement.

```go
graph, err := procedural.Compile([]procedural.Node{{
    ID: "scatter",
    Eval: func(s procedural.Sample, _ []int64) (int64, error) {
        return int64(s.RandomAt(s.X, s.Z, 0) % 100), nil
    },
}}, "scatter")
if err != nil {
    return err
}
return graph.Walk(ctx, 42, procedural.Region{MaxX: 32, MaxZ: 32},
    func(x, z int32, values []int64) error {
        if values[0] < 15 {
            fmt.Println("tree", x, z)
        }
        return nil
    })
```

Import `github.com/trogonengine/procedural`. Compilation validates every branch and schedules the nodes needed by the requested outputs. A shared input runs once per coordinate. Each random stream depends on the seed, node ID, channel and global coordinates. Keep IDs stable when moving nodes around. Write pure evaluators and copy any values you retain beyond the callback.

Regions include their lower edges and exclude their upper edges. The current evaluator handles scalar integer values on an X/Z grid. It rejects cycles, unknown inputs and oversized requests. Cancellation stops the walk between cells. The caller owns any partial results.

Run `GOWORK=off CGO_ENABLED=0 go test ./...` with Go 1.27.1. The package uses only the standard library.
