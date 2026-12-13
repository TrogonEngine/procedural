# Trogon Procedural

Generate integer fields on an X/Z grid. [Trogon Worlds](https://github.com/TrogonEngine/worlds) uses the same graph for whole maps and streamed chunks.

[Compile a graph](example_test.go) with `procedural.Compile`, then call `Walk` with a seed and a half-open region. Keep node IDs stable for repeatable random samples. Use pure evaluators and copy values you keep after the callback.

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test ./...`
