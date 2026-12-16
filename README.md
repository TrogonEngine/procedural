# Trogon Procedural

Generate data from graphs of small functions. The same seed gives the same result for a whole map or one chunk, whatever the order. [Trogon Worlds](https://github.com/TrogonEngine/worlds) builds terrain with it.

[Documentation](https://trogonengine.github.io/docs/procedural/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/procedural@latest
```

Needs Go 1.27 or later.

## Fields on a grid

[Compile a graph](example_test.go) with `procedural.Compile`, then call `Walk` with a seed and a half-open region. Keep node IDs stable for repeatable random samples. Use pure evaluators and copy values you keep after the callback.

## Points and instances

[Lay out points and instances](layout_example_test.go) with `procedural.CompileLayout`. Pins carry scalars, bounds, points or instances. A forest and a bookshelf share the `Scatter`, `Thin` and `Exclude` ops through one subgraph. The compiler names both nodes of an incompatible connection and the node IDs of every cycle, including subgraphs that call each other.

## Regenerate only what changed

[Regenerate by cell](cells_test.go) with `Plan.Cells`. Each cell is evaluated on its own, with every call seeing the cell grown by the `Reach` its consumers declare, so worker count and cell order cannot change the result. `Set` replaces a constant and dirties only the cells it reaches; `Update` evaluates them in parallel and keeps the previous result whole if it fails or is cancelled.

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

[MIT](LICENSE).
