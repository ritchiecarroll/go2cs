# Lane H's case programs

106 small Go programs, written by hand between December 7 and December 24, 2026, while go2cs 1.26.12.1 was made. Most of
them are the smallest program that showed a fault, or a step on the way to it. The faults that were cured have a guard
in `src/tests/Behavioral` or a unit test; a program that became a guard word for word is not repeated here. There is no
generator of random programs in this folder: lane H did not use one.

## Running them

Each folder is a module of its own, and prints the same text every time. `compare.py` runs each one with Go and with
go2cs, one after the other, and compares the output and the exit code:

```bash
cd src/go2cs && go build -o /path/to/go2cs . && cd ../..
python src/tests/Probes/h/compare.py --go2cs /path/to/go2cs --out /path/to/an/empty/folder
```

Names after the options pick single programs. The exit code is the number of programs that are not equal, and a program
that is not equal leaves its text in the output folder. The programs whose names start with `windows-` run on Windows only.
`goroutine-id-01`, `goroutine-id-02` and `windows-overlapped-06` need modules from Go's module cache.

## What they cover

| Folder | Programs | The shape |
|---|---|---|
| `array-element-receiver-NN` | 20 | A pointer method called through a field of an array element (`a[i].base.inner.Set(v)`), in an array, a type parameter's array, a closure, a `defer` or a method value: it writes the element, not a copy, and a kept receiver still names it. |
| `type-param-array-NN` | 13 | A type parameter whose core type is an array (`A ~[2]B`): literals, element and row assignment, swaps, tuple and parenthesized assignment, value methods, an address taken before the write. |
| `array-copy-NN` | 3 | Go copies an array at every value transfer: into and out of generic bodies, `slices.SortFunc`, bare returns under `defer`. |
| `defined-over-embed-NN` | 16 | A defined type over a struct that embeds another (`type flat base`): promoted methods and fields through a value, a pointer, an explicit dereference, a method value, a local type, a kept receiver. |
| `generic-zero-value-NN` | 2 | The zero value of a type parameter whose argument is an array or a struct that holds one: `make`, spare capacity, `clear`, maps, channels, `unsafe.Sizeof`. |
| `generic-embed-NN` | 9 | Methods promoted from an embedded generic pointer, one and two levels deep, across packages, with and without an interface constraint; called, and used as method values. |
| `foreign-names-NN` | 7 | Types that share a name across packages, aliases of another package's interface, a type and a promoted method of one name, a field named like its own struct. |
| `odd-names-NN` | 7 | Go names that are predeclared or not ASCII: a parameter called `nil`, a type called `string`, `error`, `len` or `cap`, Unicode type and method names. |
| `paren-call-NN` | 3 | A parenthesized callee or operand: `(recover)()`, `(panic)(err)`, `m, ok := (<-c)`. |
| `interface-order-NN` | 4 | An interface converted to one it embeds, with the declaration before and after the use, in one file and in two. |
| `test-table-NN` | 2 | A local table of anonymous structs with function fields, as Go tests write it, and named constants beside it. |
| `reflect-variadic` | 1 | `reflect.Value.Call` of a variadic function over a struct type (written for Native AOT). |
| `goexit-panic-NN` | 2 | `runtime.Goexit` and panics that cross `defer`, range-over-func bodies and `iter.Pull`; which `recover` gets which value. |
| `unsafe-word-NN` | 5 | An interface or an integer read through `unsafe.Pointer` views: a local `eface` struct, a `uintptr` type, the way back from a pointer to a word, `weak.Make` over such a pointer. |
| `goroutine-id-NN` | 2 | `goid.Get` (assembly in Go) and `go-deadlock` over it, with and without `deadlock.Opts.Disable`. Two modules from the module cache. |
| `vendored` | 1 | A module with a vendor directory: an internal package, a generic type and a hook in the vendored module. |
| `windows-overlapped-NN` | 6 | Overlapped `ReadFile`, `ReadDirectoryChangesW` and completion ports, with collections and an allocation storm between the call and its completion; `fsnotify` over them (one module from the module cache). |
| `windows-syscall-order-NN` | 3 | A `syscall.SyscallN` with a pointer argument in a condition, a tuple assignment, a package variable. |

## What is known to differ

With Go 1.26.12 every program builds and ends with exit code 0. The comparison of all of them at one commit is not made
yet. Known from the days they were written:

- `unsafe-word-04`: the way back from an unsafe pointer to a word is refused with a panic that names it.
- `unsafe-word-05`: an interface read through a view whose first field is a `uintptr` panics; two weak pointers made from
  one interface are not equal, where Go's are.
- `goroutine-id-01`: stops in `goid.Get`, which is assembly in Go. See Known issues.

## Programs too large to keep here

**lazygit v0.67.0, its own 681 integration tests** (Windows). `lazygit/main.go` plays them on lazygit's simulated screen
with the test program that `PLAY_EXE` names, several at a time.

1. In a checkout of lazygit v0.67.0 change three lines of Go:
   - `vendor/github.com/petermattis/goid/goid_go1.5.go`: the body of `Get` becomes `return getSlow()` (Known issues);
   - `pkg/integration/components/test.go`: the path that is split at `integration/tests/` goes through
     `strings.ReplaceAll(path, "\\", "/")` first; Go needs this on Windows too;
   - `pkg/gui/gui.go`: `deadlock.Opts.Disable = true`, for the tests alone.
2. Put `lazygit/main.go` into a folder of that checkout, and build it and `pkg/integration/clients/injector` with Go.
3. Convert the checkout with `go2cs -recurse`, and publish the converted injector (Release, ReadyToRun).
4. In the checkout, set `PLAY_EXE` to one injector and then to the other: `play result.tsv 3`.

Read on December 24: Go passes 681. C# passes 677 with three at a time, and three of the other four when played alone.
The last one, `ui/range_select_with_autoscroll`, has a limit of two seconds that the C# version does not meet.

**fzf v0.76.0, 19 uses without a screen.** Build fzf with Go, convert it with `go2cs -recurse`, build that, and run
`fzf/uses.sh` with both programs, a file of about 35,000 paths (`git ls-files` of this repository) and a work folder.
Read on December 24: 19 of 19 equal.
