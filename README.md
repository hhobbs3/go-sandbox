Helpful Go commands:

TESTING
Test everything in current directory and downstream (verbose)
go test ./... -v

Test example package
go test -v ./example


---

# Go Features & Patterns to Explore

## Language Features
- **Error Handling**: Explore custom error types, error wrapping (`errors.Is`, `errors.As`, `fmt.Errorf` with `%w`), and sentinel errors.
- **Defer, Panic, Recover**: Practice resource cleanup, error recovery, and understand when to use (and avoid) panic.
- **Pointers**: Deepen understanding of pointer semantics, nil pointers, and pointer receivers.
- **Slices & Maps Internals**: Learn about slice capacity, copy, append, and map iteration order (randomized since Go 1.12).
- **Struct Tags**: Use struct tags for encoding/json, database, and validation libraries.
- **iota & Constants**: Practice enum-like patterns with `iota`.
- **Blank Identifier**: Use `_` for ignoring values, implementing interfaces, and import side-effects.

## Concurrency
- **Select Statement**: Multiplex channels, timeouts, and cancellation.
- **Mutexes & RWMutex**: Use `sync.Mutex`, `sync.RWMutex` for shared state.
- **WaitGroups & Once**: Use `sync.WaitGroup` for goroutine coordination, `sync.Once` for one-time initialization.
- **Context Package**: Pass cancellation and deadlines through call chains.

## Testing & Tooling
- **Table-Driven Tests**: Write tests using slices of test cases.
- **Benchmarks**: Use `go test -bench .` for performance testing.
- **Code Generation**: Try `go generate` for repetitive code.
- **Race Detector**: Run `go test -race` to find data races.

## Idioms & Patterns
- **Functional Options**: Use variadic functions for configuration.
- **Interface Satisfaction**: Implicit interface implementation, interface pollution, and zero-value usability.
- **Error Values vs. Panics**: Prefer errors for expected problems, panics for programmer bugs.
- **Zero Values**: Design APIs so zero values are useful.

## Non-Obvious Quirks
- **Map Iteration Order**: It is randomized; never depend on order.
- **Nil Slices vs. Empty Slices**: `nil` and `[]T{}` behave differently in some cases (e.g., JSON encoding).
- **Unexported Fields**: Only exported fields (capitalized) are accessible from other packages and for encoding.
- **Shadowing**: Variable shadowing can cause subtle bugs.
- **Escape Analysis**: Understand when variables escape to the heap.

---

# Helpful Go Resources

- [Go Tour](https://tour.golang.org/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Proverbs](https://go-proverbs.github.io/)
- [Go Blog](https://blog.golang.org/)

---

_Keep this list updated as you learn!_
