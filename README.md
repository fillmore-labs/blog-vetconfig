# Running your own linters with `go test`

Example project for the blog post
[“Run your own linters with `go test`: `go.vet` files in Go 1.28”](https://blog.fillmore-labs.com/posts/static-analysis-1/).

It configures a suite of analyzers with [`vetconfig`](https://github.com/fillmore-labs/vetconfig) in
[`internal/vet/vetconfig.yaml`](internal/vet/vetconfig.yaml) and enables it in [`go.vet`](go.vet). `main.go` contains
the bug from the post, so the checks fail.

## Go 1.28

`go.vet` files are read by `go test` with the `vetfiles` experiment enabled:

```sh
go install golang.org/dl/go1.28rc1@latest
go1.28rc1 download
export PATH="$(go1.28rc1 env GOROOT)/bin:$PATH" GOEXPERIMENT=vetfiles

go test ./...
```

```text
# fillmore-labs.com/blog/vetconfig
./main.go:13:14: Error type "crypto/aes.KeySizeError" should be queried as a value ("errors.AsType[aes.KeySizeError]"), not a pointer. (et:ast)
go.vet:1:1:     from analyzer "errortype" (fillmore-labs.com/blog/vetconfig/internal/vet.Suite[errortype]), enabled here
FAIL    fillmore-labs.com/blog/vetconfig [build failed]
```

Change `*aes.KeySizeError` to `aes.KeySizeError` in `main.go`, and the tests pass.

## Go 1.26 and 1.27

The generated command runs the same suite:

```sh
go run ./internal/vet/vettool ./...
```

## Changing the configuration

Edit `internal/vet/vetconfig.yaml`, then regenerate:

```sh
go generate ./...
go mod tidy
```

## License

Licensed under the Apache License 2.0. See [LICENSE](LICENSE) for details.
