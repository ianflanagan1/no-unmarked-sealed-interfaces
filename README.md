# go-analyzer-no-unmarked-sealed-interfaces

A Go analyzer that reports a sealed interface that gochecksumtype doesn't check, so that every closed family is one it checks.

## What it reports

An interface is sealed when it has an unexported method, such as `isShape()`: only its own package can implement it, so its variants are known, and it is a closed family. [gochecksumtype](https://github.com/alecthomas/go-check-sumtype) reports a type switch on a family that leaves out a variant, but only for an interface it reads a mark for. It reads a mark from a type declaration's own doc comment: a line that starts with `//sumtype:decl`, with no space after the slashes, which marks the last type the declaration names. So:

```go
// Shape is a closed family.
//
//sumtype:decl
type Shape interface{ isShape() }
```

is marked, and each of these is reported:

- a sealed interface with no mark;
- one whose mark is on its own doc comment inside a `type ( … )` group, which gochecksumtype doesn't read;
- one in a group whose mark is above the group, other than the group's last type;
- one whose mark has a space after the slashes, `// sumtype:decl`.

An interface with only exported methods is open, and passes.

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-unmarked-sealed-interfaces/cmd/go-analyzer-no-unmarked-sealed-interfaces
go tool go-analyzer-no-unmarked-sealed-interfaces ./...
```

- **The pattern `./...`** reads the module's own packages; another module's families are its own checks' business.
- **Test files** are read too. Add `-test=false` to leave them out.

It exits with status 3 when it reports anything.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.
