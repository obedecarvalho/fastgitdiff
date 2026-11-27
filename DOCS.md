# fastgitdiff documentation

## Usage and options

```sh
fastgitdiff [--tool name] [repository-path]
```

Without a path, the current directory is used. Bare repositories are not supported. Use `--tool` to choose a tool recognized by Git, for example `--tool vimdiff`; specify the tool name, not its executable path. Without this option, Git uses `diff.tool` or `merge.tool` from its configuration. To compare all files at once, the tool must support directory comparisons (`git difftool --dir-diff`).

Use `--help` or `-h` to show help, including the version. Use `--version` to show only the program name and version.

## Comparisons and navigation

Use Tab to switch between the two selectors and the file list; Enter opens the selector or selected file. Local states appear directly in the selector; branches, commits, remotes and tags are grouped by type. Within a group, type to search by name, hash or subject. Use the arrow keys and PgUp/PgDn to navigate and Esc to return to the main list. Commit searches cover the history of local branches, tags and HEAD; remote branches also appear as references, without fetching.

Searches and the file filter use fuzzy matching: typed characters must appear in order, without case sensitivity. Use `/` to filter files; Enter or Esc stops editing the filter.

Comparison examples:

- **HEAD → Staged:** changes prepared for commit.
- **Staged → Working tree:** changes not yet staged.
- **Branch → Branch:** compares the states directly, not their common ancestor.

Press `a` to open all files in a single directory comparison, ignoring the filter. The interface is suspended while the difftool runs and resumes when it finishes. Some combinations of identical states do not produce a comparison and are indicated in the interface. See the [controls](README.md#controls).

## Statistics and limitations

Totals always refer to the entire comparison, regardless of the filter; binary files do not have line counts. Results are not refreshed automatically: press `r` to recalculate them. The difftool uses the current state when opened, which may have changed since the last calculation.

Rename behavior and other options follow the Git configuration. Untracked files do not appear, following the default behavior of `git diff` and `git difftool`.
