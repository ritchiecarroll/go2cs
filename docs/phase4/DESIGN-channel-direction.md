# DESIGN: a channel's direction inside a container type

**Status: RULED 2026-12-26 (COORD), nothing cut.** Choice D now, choice A later, choice B never alone (the choices are
below). Choice A belongs in the release that rebuilds every package to put an array's length in its C# type, since both
change public C# types, and users then rebuild and adapt once. The measurement that A starts with waits until that release is planned.

- Issue: [#73](https://github.com/ritchiecarroll/go2cs/issues/73).
- Entry for users: [`reflect` loses the direction of a channel inside a container](../KnownIssues.md#reflect-loses-the-direction-of-a-channel-inside-a-container).
- The same trouble with an array's length: issues [#90](https://github.com/ritchiecarroll/go2cs/issues/90) and the
  [Known issues entry](../KnownIssues.md#two-reflecttype-values-of-one-go-type-differ-where-one-does-not-know-an-arrays-length) it names.

## The cause

C# has one type, `channel<T>`, for `chan T`, `<-chan T` and `chan<- T`. The direction travels with the value (`ChanCargo`),
and with a struct field, a defined type and a declared func's signature as an attribute. `map[string]<-chan int` and
`map[string]chan int` are one C# type, `map<@string, channel<nint>>`, and the map object holds no direction, so `reflect`
has nothing to read. The length of an array inside a container type is lost in the same way.

## How often Go code has such a type

Type expressions with a direction, counted in the source text without test files: Go 1.26.12's own `src` without `cmd` (4,360
files), and the 183,316 files of a module cache that the fleet's module tests filled.

| Where the directed channel stands | Standard library | Modules |
|---|---|---|
| parameter or result of a func or method | 20 | 2,619 |
| method of an interface, or a constraint | 3 | 437 |
| struct field, variable, defined type, conversion or assertion | 21 | 603 |
| inside a slice or an array | 2 | 89 |
| inside a map | 2 | 15 |
| inside another channel | 0 | 28 |
| inside a func type | 0 | 125 |
| inside a variadic parameter or a pointer | 0 | 3 |

`reflect` answers right for the first three rows today. The others are what the entry is about, about 7 of 100 places in
modules. The ones that were opened (singleflight, os/signal, fsnotify, goleveldb, go-systemd, goupnp) keep waiting
goroutines in a list or a map and never hand the container to `reflect`. The count reads text and does not follow types,
so it does not show that for the rest.

## The choices

### A. A C# type for each direction (ruled: later)

`recvchan<T>` and `sendchan<T>` beside `channel<T>`.

- **Cures** the whole entry, func types included; a nil channel in generic code (J333, J386); the comparisons of J154; and
  `TypeFor` of any such type. It does nothing for array lengths.
- **Costs.** Every signature with a directed channel changes its C# type: 146 places in 49 files of the converted standard
  library, among them `context.Done`, `time.After`, `Timer.C` and `signal.Notify`. A package converted by an older release no
  longer fits, so every published module package is converted again, and a C# caller that wrote `channel<T>` changes its code.
  C# does not infer `T` through the conversion from `channel<T>`, so a call `f(ch)` of a generic `f[T any](c <-chan T)`
  needs its type argument written out. golib, both source generators and the converter change. Two to three weeks, an
  estimate and not a measurement.
- **Leaves wrong:** nothing known in this entry.

**First step, when that release is planned:** write golib's two types and one behavioral row by hand, about two days, and
count how many calls then need a written type argument, in the standard library and in ten modules.

### B. Write the directions down where the container enters an interface (ruled: never alone)

As the array lengths are written today.

- **Cures** `reflect.TypeOf(m)` for a container that converted code hands over directly, and what `reflect` reads out of it.
- **Costs** about a week. The emitted text changes only where such a type occurs; the cut for func types changed one line in
  the standard library.
- **Leaves wrong** `T` in a generic function, a container that comes out of another one, and one from code converted before.
- **Adds a fault as silent as the one it cures.** Where one side of a comparison has the record and the other does not,
  `reflect.TypeOf(a) == reflect.TypeOf(b)` turns from true to false.

Two measurements by C1 show the last two points:

1. `claude/c1-day-func-type-records` records the array lengths and channel directions of a func literal's type. A func
   literal that captures nothing is one C# object for every instance of a generic function, `mk[[2]int]` and `mk[[3]int]`,
   so it cannot hold the record of either.
2. `claude/c1-jan-bound-method-type` does the same for method values. 40 of 148 lines of its program went from right to
   wrong, because a method value that carries the record differs from one of the same type that does not.

J333 was the same fault for a nil channel.

### C. Refuse (advised against)

Panic, naming the issue, where `reflect` stores a directed channel into a container whose direction it does not know. A
day's work, and it ends the silent store of a wrong direction. It also stops every correct program that stores a
`<-chan int` into its own `map[string]<-chan int` through `reflect`: a candidate of 1.26.12.1 did that until 2026-12-24, in 44 of
296 measured calls.

### D. Leave it, with the entry and its workaround (ruled: now)

Costs nothing now, and leaves the entry as published.
