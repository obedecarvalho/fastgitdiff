# fastgitdiff

A terminal interface for comparing Git repository states and opening differences with `git difftool`. Designed for Linux, it also works over SSH if the selected diff tool works in that environment.

## Installation and usage

Download the latest Linux AMD64 release:

```sh
VERSION=$(curl -fsSL https://api.github.com/repos/obedecarvalho/fastgitdiff/releases/latest | grep '"tag_name":' | cut -d '"' -f 4)
curl -fL -o fastgitdiff "https://github.com/obedecarvalho/fastgitdiff/releases/download/${VERSION}/fastgitdiff-linux-${VERSION}-amd64"
chmod +x fastgitdiff
./fastgitdiff
```

For Linux ARM64, replace `amd64` with `arm64` in the download URL. You can also [build from source](DEV.md#build-and-run).

To run `fastgitdiff` from any directory, install it in `$HOME/.local/bin`:

```sh
mkdir -p "$HOME/.local/bin"
mv fastgitdiff "$HOME/.local/bin/fastgitdiff"
```

Git 2.43 or later and a diff tool configured in Git are required. To choose a tool or repository:

```sh
./fastgitdiff --tool vimdiff /path/to/repository
```

Without a path, the current directory is used. See [usage and configuration](DOCS.md) for details. Use `--help` or `-h` for help and `--version` to show the version.

## Controls

| Key | Action |
| --- | --- |
| Tab | Switch focus between selectors and the file list |
| Enter | Open the selector or selected file |
| Arrow keys / PgUp / PgDn | Navigate options and files |
| Esc | Go back or stop editing the filter |
| / | Filter files by path |
| a | Open all files in a directory comparison |
| x | Swap comparison sides |
| c | Clear selections |
| r | Refresh statistics |
| q | Quit |

## Documentation

- [Usage, comparisons and configuration](DOCS.md)
- [Building and development](DEV.md)
