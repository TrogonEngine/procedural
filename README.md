# Trogon Procedural

Generate fields, points and object placements from a seed, then rebuild only the cells affected by an edit.

[Go packages](https://trogonengine.github.io/docs/guides/modules/#procedural) · [All modules](https://trogonengine.github.io/docs/modules/) · [Changelog](https://trogonengine.github.io/docs/changelogs/procedural/)

## Sample a height field

Run this [example](example_test.go) from the repository root with Go 1.27 or later.

```sh
go test -v -run '^ExampleGraph_Walk$' .
```

The graph evaluates `2*x + z` on a 2 × 2 grid. It visits cells in row order and returns heights of −2, 0, −1 and 1.

[Install](GUIDE.md#install) · [Points and instances](GUIDE.md#points-and-instances) · [Regenerate only what changed](GUIDE.md#regenerate-only-what-changed)
