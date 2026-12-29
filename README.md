# Go package reflectx provides generic helpers built on reflect and runtime

[![License MIT](https://img.shields.io/badge/license-MIT-royalblue.svg)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/powerman/reflectx?color=blue)](https://go.dev/)
[![Test](https://img.shields.io/github/actions/workflow/status/powerman/reflectx/test.yml?label=test)](https://github.com/powerman/reflectx/actions/workflows/test.yml)
[![Coverage Status](https://raw.githubusercontent.com/powerman/reflectx/gh-badges/coverage.svg)](https://github.com/powerman/reflectx/actions/workflows/test.yml)
[![Release](https://img.shields.io/github/v/release/powerman/reflectx?color=blue)](https://github.com/powerman/reflectx/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/powerman/reflectx.svg)](https://pkg.go.dev/github.com/powerman/reflectx)

![Linux | amd64 arm64 armv7 ppc64le s390x riscv64](https://img.shields.io/badge/Linux-amd64%20arm64%20armv7%20ppc64le%20s390x%20riscv64-royalblue)
![macOS | amd64 arm64](https://img.shields.io/badge/macOS-amd64%20arm64-royalblue)
![Windows | amd64 arm64](https://img.shields.io/badge/Windows-amd64%20arm64-royalblue)

## Rationale

Errors, logs and metrics often need the name of the current method.
The usual ways to get it have a price:

- **String literals** (`"Create: %w"`) are repeated in every method,
  and nothing fails when one becomes wrong after a rename or copy-paste.
- **Generated wrappers** add a build step and see only calls made through the interface,
  not what happens inside of a method.
- **`runtime.Caller`** returns a symbol name like
  `example.com/app/repo.(*Repo[...]).Create.func1`.
  Its format is not documented, and it differs for closures, generics, inlined functions,
  `init` and bodies of range-over-func loops.

This package does the last one and takes care of parsing,
so a single helper is able to find out which method has called it.
It also lists methods of an interface,
so the same names are known in advance, before the first call.

## Install

```sh
go get github.com/powerman/reflectx
```

## Quick start

Add the method name to errors, without repeating it in each method:

```go
var errNotFound = errors.New("not found")

func (s *service) Create(ctx context.Context) error {
    return wrapErr(errNotFound) // Create: not found
}

func (s *service) Delete(ctx context.Context) error {
    return wrapErr(errNotFound) // Delete: not found
}

// wrapErr adds the name of the calling method to err.
func wrapErr(err error) error {
    // 0 is wrapErr itself, 1 is the method which called it.
    return fmt.Errorf("%s: %w", reflectx.CallerMethodName(1), err)
}
```

Initialize Prometheus metrics for all methods,
so each of them is exported as 0 before the first error:

```go
type Service interface {
    Create(ctx context.Context) error
    Delete(ctx context.Context) error
}

for _, method := range reflectx.MethodsFor[Service]() { // Create, Delete
    errorsTotal.WithLabelValues(method)
}
```

## API overview

Name of the caller, for a call in the method `Create` of `*Repo`
in the package `example.com/app/repo`:

| Function               | Result                 |
| ---------------------- | ---------------------- |
| `CallerMethodName`     | `Create`               |
| `CallerTypeMethodName` | `Repo.Create`          |
| `CallerFuncName`       | `Create`               |
| `CallerPkg`            | `repo`                 |
| `CallerPkgPath`        | `example.com/app/repo` |

`CallerFuncName` works in functions too,
while `CallerMethodName` and `CallerTypeMethodName` panic there.

Names of all methods of an interface:

- `MethodsFor[Service]()` — when the interface is known at compile time.
- `MethodsOf(new(Service))` — when the interface is received as a value of type `any`.

## Limitations

- Each `Caller*` call examines the stack, which takes about 100 ns without allocations.
  The first call from each place in the code is slower, then its result is cached.
- A closure has no name of its own,
  so it is reported as the function or method which contains it.
- Type arguments of generic types and functions are not available:
  a method of both `Repo[int]` and `Repo[string]` is reported as `Repo.Create`.
- A method with a value receiver and a name like `func1` looks like a closure,
  so it is reported incorrectly.
- Inside a range-over-func loop `skip` must also count frames of the iterator.

See [Go Reference](https://pkg.go.dev/github.com/powerman/reflectx) for details.
