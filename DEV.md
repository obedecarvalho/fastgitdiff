# Development

## Requirements

Linux, Go 1.24 or later, Git 2.43 or later, and internet access to download dependencies on the first build. Install `just` to use the recipes below.

## Build and run

From the project root:

```sh
just build
./bin/fastgitdiff
```

You can also run without building a binary using `just run` or `just run /path/to/repository`. Without `just`, use `go build -o bin/fastgitdiff .` or `go run .`.

Local builds show the version `dev`; release versions match the tag.

## Tests and checks

Run tests with `just test` or `go test -v ./...`. Use `just vet` for static analysis, `just fmt` to format the code, and `just check` to check formatting, run static analysis and run tests. Use `just --list` to list available recipes.

GitHub Actions runs the checks on pushes to `master` and pull requests targeting it.

## Releases

When a tag is pushed, GitHub Actions checks formatting, runs static analysis and tests, builds Linux AMD64 and ARM64 binaries, and creates a release with them.
