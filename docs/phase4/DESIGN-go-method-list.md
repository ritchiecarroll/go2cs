# DESIGN: which methods golib keeps through a trim

> **State: a page for review (2026-12-27, i9), nothing built.** COORD asked for it before any code, with the most the
> change could save. It is part c of the trim work: parts a and b, on `claude/i9-trimmable-packages` (bb1370d107), mark
> golib and the `go.*` packages trimmable and add the switch `GoTrimPackages=false`. Background:
> [DATA-trim-modes.md](DATA-trim-modes.md), [PLAN-golib-full-trim.md](../PLAN-golib-full-trim.md) stage 5.

## 1. The answer in short

- **It is worth doing.** After parts a and b, a list that keeps only what is needed can save at most 13 to 14 MB of a
  trimmed program (14 to 15%) and 21 to 23 MB of a native one (11 to 12%).
- **The two publish forms need different lists.** A trimmed program loses nothing from a traceback when plain functions
  are no longer kept. A native program does: their frames disappear, and `runtime.Callers` returns wrong frames.
- **Proposal:** build the short list for the trimmed form first. Take the native form only together with a cure for its
  frame names.

## 2. What is kept today

go2cs-gen writes one line per package class, `[assembly: GoExtensionHost(typeof(sort_package))]`. The attribute's
parameter is annotated so that a trimmer keeps **every static method** of that class, and all the code those methods
call.

In the `go.*` assemblies of the README program that is 712 classes with 26,086 static methods:

| Kind | Methods | IL bytes |
|---|---:|---:|
| Go methods (C# extension methods, generated overloads included) | 6,168 | 119,382 |
| their async twins | 693 | 45,346 |
| plain functions | 17,528 | 1,435,830 |
| their async twins | 1,697 | 108,127 |

The IL is each method's own body, so the column does not say what a method drags in.

## 3. The most it can save

Measured on win-x64 (SDK 10.0.405, 4 of 24 CPUs) at bb1370d107, with the annotation removed, so that the list keeps
nothing at all. That is a floor for the size and not a design: a Go method that only an interface reaches is lost there
without a word. Bytes of the publish without `.pdb` files; both programs still print what Go prints.

| Program | Form | Before the mark | Marked (parts a and b) | List keeps nothing | Most to save |
|---|---|---:|---:|---:|---:|
| README's | trimmed | 106,695,913 | 95,159,292 | 80,756,750 | 14.4 MB (15%) |
| README's | native | 263,602,688 | 209,231,872 | 186,062,336 | 23.2 MB (11%) |
| JSON and templates | trimmed | 95,734,377 | 90,287,343 | 77,408,513 | 12.9 MB (14%) |
| JSON and templates | native | 213,932,032 | 168,753,664 | 147,890,688 | 20.9 MB (12%) |

The JSON program's marked sizes were taken before the annotation on `GoTaskBuilder.Start`, which adds 0.3 MB to the
README program's trimmed form and 0.6 MB to its native one, so its true savings are a little larger. A real list keeps
the Go methods and what they call, and saves less than this. How much less is not measured.

## 4. Who reads a kept method

| Reader | What it needs | Without it |
|---|---|---|
| Method lookup: a type assertion, `fmt`, `errors`, `reflect`'s method set, the interface shells | Go methods, exported or not, by receiver type. It drops twins itself (`IsTwinMember`). | The assertion fails or the method is missing, silently |
| A traceback and `runtime.Callers`, **native only** | The `MethodBase` of each frame, plain functions included | The frame is left out |
| A twin's frame | Its state machine's `MoveNext` and state field, its start method with the `[GoTwinOf]` stamp, and the Go function the stamp names | The frame has no Go name, or `MoveNext` for one |
| Names of `init` functions and function literals | `ᴛᴛinit`, `Main` and the enclosing method, looked up by name | A different name in the frame |
| Issue 159's table (`IGoMethodSource`, `IGoPromotedMethodSource`) | Nothing from the list: these are instance methods of the struct, which a trimmer follows | |
| `//go:linkname` | Nothing from the list: the converter writes a direct call | |

For the twin's row, the state machine is kept since bb1370d107 and the Go function by the `DynamicDependency` that
go2cs-gen already writes on each twin. The start method is kept only by today's list, so a shorter list must name it.

The issue 159 row is read from `claude/h-i116-promoted-method-source`. The linkname row is my reading of the converter's
output and has no test of its own here.

### The frames, measured

A probe walks the stack inside seven library calls (`sort.Slice`, `slices.SortFunc`, `sync.OnceFunc`, `Once.Do`,
`strings.Map`, `strings.FieldsFunc`, `slices.Chunk`) and asks .NET for each library frame's method.

| Form | List of today | List keeps nothing |
|---|---|---|
| Trimmed | 0 of 13 frames without a method | 0 of 13, the same output |
| Native | 0 of 13 | 8 of 13: every plain function |
| Native with twins | 0 of 21 | 10 of 21 |

The native floor also drops `main.main` and the program's own callbacks, although the program's assembly is kept whole.
The likely cause is that `runtime.Callers` counts its `skip` over frames that are no longer there; this is not proven.
It matters because `runtime.Caller` would then name a wrong line and not fail.

## 5. The design

**The Go methods, for both forms.** The host line no longer keeps methods. go2cs-gen writes a `DynamicDependency` for
each Go method instead, as it already does for each Go type (`GoTypeRegistry`), on the same empty module initializer. A
generator does not see what a sibling generator adds, so each template that adds an extension method to a package class
writes the line for it, as the templates already do for the classes they add.

Two places could hold the line:

1. **The module initializer.** Every Go method of a package the program uses is kept. Simple, and as safe as today.
2. **A member of the receiver type**, so that a type's methods go when the type does. Smaller, but a type that is known
   and never built, such as `reflect.TypeOf((*T)(nil))`, could answer with a shorter method set and no error.

I propose the first. The second saves more only if the first turns out to keep much, and it needs its own proof.

**Plain functions and twins, trimmed form.** Nothing keeps them; the trimmer follows calls.

**Plain functions, native form.** One of these, and it is the open question:

- **N1. Keep today's list for native publishes.** The host attribute stays as it is, and the trimmed form drops it by
  a feature switch that the trimmer reads. No native saving, no risk.
- **N2. Name a frame without a `MethodBase`.** .NET keeps every compiled method's name for stack traces
  (`DiagnosticMethodInfo`); the probe reads it for all 21 frames. The runtime package would take the name from there.
  But it decides with attributes which frames are Go's (`[GeneratedCode]`, `[StackTraceHidden]`, `[GoWrapper]`), and
  those are not there without the method. The generator would have to write them into a table by name.

I propose N1 now and N2 as its own piece of work if somebody needs the last 21 to 23 MB.

## 6. What must be shown

- The method set of every Go type in every `go.*` assembly is the same with today's list and with the new one, read from
  the published output and not from the build. This is the test that can catch a forgotten template.
- A struct reached only through an interface: assertion, `fmt` with `String` and `Error`, `errors.As`, `reflect`'s
  `NumMethod` and `MethodByName`, an unexported method in an interface, a method promoted from an embedded struct and
  from an embedded interface, a generic struct.
- The frame probe above, in all forms, against the unmarked tree.
- The behavioral programs in the go-only mode, hosted.
- **Stop rule:** if the trimmed form saves less than 5 MB on the README program, it is not worth the new lines in every
  package, and this ends here.

## 7. Questions for G

1. Is there a reader of these methods that section 4 misses?
2. Module initializer or receiver type (section 5)?
3. Do you agree to leave the native form on today's list for now (N1)?
4. The feature switch of N1: is there a simpler way to give the two forms different lists? The attribute's annotation is
   the same for both, and I have not yet tried one.
