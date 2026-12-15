# Trogon Procedural

Generate integer fields on an X/Z grid. [Trogon Worlds](https://github.com/TrogonEngine/worlds) uses the same graph for whole maps and streamed chunks.

[Compile a graph](example_test.go) with `procedural.Compile`, then call `Walk` with a seed and a half-open region. Keep node IDs stable for repeatable random samples. Use pure evaluators and copy values you keep after the callback.

[Lay out points and instances](layout_example_test.go) with `procedural.CompileLayout`. Pins carry scalars, bounds, points or instances. A forest and a bookshelf share the `Scatter`, `Thin` and `Exclude` ops through one subgraph. The compiler names both nodes of an incompatible connection and the node IDs of every cycle, including subgraphs that call each other.

[Regenerate by cell](cells_test.go) with `Plan.Cells`. Each cell is evaluated on its own, with every call seeing the cell grown by the `Reach` its consumers declare, so worker count and cell order cannot change the result. `Set` replaces a constant and dirties only the cells it reaches; `Update` evaluates them in parallel and keeps the previous result whole if it fails or is cancelled.

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test ./...`

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)

[MIT license](LICENSE)
