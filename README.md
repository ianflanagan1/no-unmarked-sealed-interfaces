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

`devbox run -- task check` runs the type checks, linters and tests.
