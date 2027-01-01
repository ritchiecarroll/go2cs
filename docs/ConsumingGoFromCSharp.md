# Consuming converted Go from C#

go2cs turns a Go package into an ordinary .NET assembly, so C# calls it like any other library. Go's standard
library is converted and published on NuGet, and so are Go modules listed on [nugetgo.net](https://nugetgo.net).
This page shows what calling them looks like: imports, numbers, strings, errors, slices, maps, pointers, goroutines
and channels. Most of it reads the way the Go code does.

> **About the examples:** every snippet in this document comes from a small console app,
> [`src/tests/CSharpConsumer`](https://github.com/ritchiecarroll/go2cs/tree/master/src/tests/CSharpConsumer). Its
> runner converts two Go modules, [`github.com/google/uuid`](https://github.com/google/uuid) and
> [`github.com/ritchiecarroll/hashset`](https://github.com/ritchiecarroll/hashset), builds the app against them and
> the converted standard library, and checks that each example behaves as shown here. A `…` in a snippet marks
> lines it leaves out, most often those checks.

## A five-minute start

Each Go standard-library package is the NuGet package `go.` plus its import path, with dots for slashes: `strings`
is `go.strings`, and `unicode/utf8` is `go.unicode.utf8`. Each one brings `go.lib`, the runtime library that
carries Go's semantics. Make a console project, with the .NET 10 SDK, and add two packages:

```shell
dotnet new console -o hello
cd hello
dotnet add package go.strings
dotnet add package go.fmt
```

Then make this the whole of `Program.cs`:

<!-- illustration: the first example of src/tests/CSharpConsumer's Program.cs, without a mark for the lines it leaves out, so
     that it builds as pasted (C5, 2026-12-23: with the marks it stopped with CS1056) -->
```csharp
using fmt = go.fmt_package;
using strings = go.strings_package;

@string shout = strings.ToUpper("hello, gopher");
fmt.Println(shout, len(shout));     // HELLO, GOPHER 13
```

`dotnet run` prints `HELLO, GOPHER 13`. That is the whole pattern: one `using` alias per Go package, and the calls
read like Go. `@string` is Go's string type ([Strings](#strings)), and the packages bring `@string` and Go's
built-ins such as `len` into scope for you ([Imports](#imports)).

A published Go module works the same way. `github.com/google/uuid` is `nugetgo.github.com.google.uuid`. Take the revision
that was built on the `go.*` release you use, which its README names: an older one does not restore beside newer `go.*`
packages, and the restore stops with `NU1107`
([why, and what to do](KnownIssues.md#a-nugetgo-package-built-on-126103-beside-the-go-126111-packages-fails-at-restore)).

```shell
dotnet add package nugetgo.github.com.google.uuid
```

<!-- illustration: the uuid example of the same Program.cs, without a mark for the lines it leaves out, so that it builds as
     pasted -->
```csharp
using go.github.com.google;                 // the methods of github.com/google/uuid
using uuid = go.github.com.google.uuid_package;

uuid.UUID id = uuid.New();
@string text = id.String();
```

## Getting a converted package

There are two ways to get one:

- **Reference a published package.** The Go standard library is published as the `go.*` packages, and the
  [nugetgo.net](https://nugetgo.net) registry lists Go modules converted and published to NuGet, such as
  `nugetgo.github.com.ritchiecarroll.hashset`. Add them as a `PackageReference`, like any other package.
  A `nugetgo.*` package is compiled against one `go.*` release, which its README names: use it with that release
  of the `go.*` packages. A later release can change a package's public shape, and then the package needs its
  rebuild for that release. For example, an exported package variable whose address Go code takes, such as
  `os.Args`, is a ref property, so an assembly compiled against a `go.*` release that exposed it as a field fails
  with `MissingFieldException` until it is rebuilt.
- **Convert it yourself.** `go2cs -recurse=nuget <module_dir> <output_root>` converts a module and its dependencies
  (see [Converting a real-world module](ConvertingAModule.md)). Each Go package becomes one C#
  project; add the ones you call as `ProjectReference` items.

The C# you write is the same either way. The `go.*` packages are built and versioned together, so use one version
of them in a project.

**A converted project takes the newest `go.*` release of its Go minor.** `-recurse=nuget` sets `GoStdLibVersion` to
the converting toolchain's minor with a float, for example `1.26.*`, so the next restore takes a later go2cs release of
that minor. A project that references a module's own package (`nugetgo.*`) names its release exactly instead
([why](ConvertingAModule.md#mapping-modules-to-nuget-packages)). A later release can need the project converted again, as 1.26.12.1 does for everything converted before it
([Known issues](KnownIssues.md#a-project-converted-with-an-earlier-release-takes-newer-go-packages)). To stay on the
release you converted with, set `GoStdLibVersion` yourself, for example `dotnet build -p:GoStdLibVersion=1.26.12.3`.
<!-- 2026-12-26 (COORD, on i9's reading of the published packages): the text said "without a reconversion". -->

If you convert and publish a module of your own, its nuget.org page is covered in
[Publishing your conversion: the package page](ConvertingAModule.md#publishing-your-conversion-the-package-page).

### The break floor

The check arrives with `go.*` 1.26.11.1; a project whose `go.lib` is 1.26.10.3 or older is not checked. From that
release, the build checks each converted package it uses against the **break floor**: the newest `go.*` release that
changed members that compiled code binds. The floor is `go.*` 1.26.12.1, which among other changes gives a Go variadic
parameter the C# form `go.variadic<T>` and every defined func type a delegate of its own (see *Upgrading from
an earlier release* in the release notes)<!-- 2026-12-04 (G), the .5 release day pass: the release notes' section is
"Upgrading from an earlier release" (NEWS.md, the 1.26.11.2 entry). -->; the floor before it, 1.26.11.1, moved promoted-method forwarders into classes of their own and
renamed the standard-library assemblies. A package built below it, such as a `nugetgo.*` revision built against
`go.*` 1.26.11.1, mostly does not get this far: it does not restore beside the newer `go.*` packages (`NU1107`,
[above](#a-five-minute-start)). It does restore when your project itself references, at the newer release, the `go.*`
packages it needs, and it would then fail at run time with `MissingMethodException`. So the build stops before
compiling anything, with [`GO2CS3002`](DiagnosticCodes.md): one error for each such package, naming it and the release
it was built on, and one more saying the build stops.
<!-- 2026-12-27 (C5), linux/amd64, nuget.org only: uuid's revision 4 (built on 1.26.11.1) beside go.fmt 1.26.12.1 stopped with
     NU1107 on go.unicode.utf16; its revision 5 (built on 1.26.12.1) restored without a warning and the example ran. -->
<!-- 2026-12-03 (H), .5 visitor pass (b), windows: the floor read 1.26.11.1 here while the .5 go.lib.targets sets
     GoBreakFloor 1.26.11.2 (its own comment names the .5 breaks). Measured: nugetgo.github.com.google.uuid 1.6.0.4,
     built on 1.26.11.1, failed with GO2CS3002 against the 1.26.11.2 RC packages, and with GoAllowBelowBreakFloor=true
     died with MissingMethodException on fmt.Errorf (wall E). The pin and go.gen examples moved to 1.26.11.2 with it:
     release-nuget.ps1 bumps only its record paths, never a docs example (COORD ruling F4). -->

Reference the package's revision built for the floor release or later. On nuget.org a deprecated revision names the
revision that replaces it, and each revision's `go2cs/source-metadata.txt` names the release it was built on. A
project converted with `go2cs -recurse=nuget` picks up the newer revision by converting again with
`-nuget-map-refresh`. To build anyway and accept the risk, set `<GoAllowBelowBreakFloor>true</GoAllowBelowBreakFloor>`
in the project: each error is then a warning, and the build goes on. The project file cannot lower `GoBreakFloor`,
because go.lib sets it after the project body, but a `Directory.Build.targets` can, which has the same effect as the
opt-out.

The check knows a converted module by the `go2cs/source-metadata.txt` that `nugetgo-pack.ps1` writes into every
package it packs. A `nugetgo.*` package without that file counts as built on an unknown release, below the floor. A
module packed some other way, under an ID that does not start with `nugetgo.`, is not checked.

## Imports

A Go package becomes a static class named `<name>_package`, where `<name>` is the name in its `package` clause. The
namespace is `go` and the import path without its last element: `strings` is `go.strings_package`, `unicode/utf8` is
`go.unicode.utf8_package`, and `github.com/google/uuid` is `go.github.com.google.uuid_package`. When the package name
differs from the last element of the path, that element stays in the namespace, a version such as `v5` included. A
character that a C# name cannot hold, such as a hyphen, becomes `_`, and an element that is a C# keyword gets an `@`:

| Import path | Go package name | C# class |
|:--|:--|:--|
| `github.com/google/uuid` | `uuid` | `go.github.com.google.uuid_package` |
| `github.com/golang-jwt/jwt/v5` | `jwt` | `go.github.com.golang_jwt.jwt.v5.jwt_package` |
| `github.com/dustin/go-humanize` | `humanize` | `go.github.com.dustin.go_humanize.humanize_package` |
| `gopkg.in/yaml.v3` | `yaml` | `go.gopkg.@in.yaml.v3.yaml_package` |

The `package_info.cs` file in a converted package's folder holds its namespace and class.
<!-- src/go2cs/visitImportSpec.go: packageKeepsDirectorySegment and namespaceWithDirectorySegment. C5, 2026-12-21: read
     from the converted output of 15 packages, the four above among them. A `main` package never keeps the element, and
     a difference in letter case alone does not count. -->

An exported Go function is a static method on that class, and a Go type is
nested in it, so `strings.Builder` is `strings_package.Builder`. A Go method is a C# extension method.

**The recommended form is one alias per package**, so call sites read like Go. These are the imports behind every
example on this page:

<!-- source: src/tests/CSharpConsumer/Program.cs:10-24 -->
```csharp
using go;                                   // golib, and the methods of every Go package whose import path has no slash
using static go.builtin;                    // Go's built-ins: nil, len, append, delete, @new, goǃ, Ꮡ
using go.github.com.google;                 // the methods of github.com/google/uuid
using go.github.com.ritchiecarroll;         // the methods of github.com/ritchiecarroll/hashset

using errors = go.errors_package;
using fmt = go.fmt_package;
using io = go.io_package;
using strconv = go.strconv_package;
using strings = go.strings_package;
using sync = go.sync_package;
using time = go.time_package;
using utf8 = go.unicode.utf8_package;
using uuid = go.github.com.google.uuid_package;
using hashset = go.github.com.ritchiecarroll.hashset_package;
```

`go` is the namespace of golib, the runtime library: `@string`, `slice<T>`, `map<K,V>`, `channel<T>`, `ж<T>` and
`error` live there. `go.builtin` holds Go's built-in functions and `nil`.

**Go methods come through the namespace, not the alias.** An alias names the package class, which reaches the
package's functions and types. Go methods are C# extension methods, and C# finds those only through a namespace
import (or `using static` on the type's method holder class, such as `timeᴛDuration`). Every standard-library package whose import path has no slash (`strings`,
`fmt`, `time`, `bytes`, `sync`, `strconv`, `errors` and the rest) lives in the namespace `go`, so `using go;` brings
all of their methods. A package whose path has a slash needs its own namespace as well: `encoding/hex` needs
`using go.encoding;`, `io/fs` needs `using go.io;`, and `github.com/google/uuid` needs `using go.github.com.google;`.
Without it, a method call such as `id.String()` does not compile, and the error names some other package's
`String` method, which can mislead.

<!-- source: src/tests/CSharpConsumer/Program.cs:78-79 -->
```csharp
time.Duration timeout = 90 * time.Second;
@string shown = timeout.String();   // a Go method: found through `using go;`
```

**Packages from NuGet bring the usings for you.** Every `go.*` and `nugetgo.*` package adds `using go;` and
`using static go.builtin;` to your project as global usings, and each package you reference directly also adds its
own namespace, such as `go.encoding` for `go.encoding.hex`, so its Go methods are in scope. Set the MSBuild property
`GoConsumerUsings` to `false` to turn them off. Writing the same usings in a file as well does no harm. Set
`GoGlobalPackageAliases` to `true` to get each directly referenced package's alias as well, named for the Go
package (`hex` for `go.encoding.hex_package`); it is off by default, because a file that also declares that alias
fails with CS1537. A conversion you reference as projects adds none of these, so write them yourself, as
`Program.cs` does.

**Lowercase aliases raise warning CS8981**, which notes that an all-lowercase name may become a C# keyword one day.
The aliases are deliberate. The packages add CS8981 to your `NoWarn` along with the usings above, under the same
switch, so `GoConsumerUsings=false` brings the warning back along with the usings. With a conversion you reference as
projects, or in a project that sets `GoConsumerUsings` to `false`, turn the warning off in the project file:

```xml
<NoWarn>$(NoWarn);CS8981</NoWarn>
```

**Two other forms work too.** `using static` on a package class gives bare names for the package's functions,
types, constants and variables. It does not bring methods. From 1.26.11.1 the methods a type declares are
extension methods of one class per receiver type beside the package class (`timeᴛDuration`), as a method a struct
promotes from an embedded field is, and the namespace brings them (`using go;`, or the package's own namespace,
both of which the packages add for you). Several
`using static` lines can collide, though: `Contains` is in `strings`, `bytes` and `slices`, and
`Reader` is a type in both `strings` and `bytes`. It suits a file that leans on one package. The package class
itself, through `using go;`, always works and reads a little noisier:

<!-- source: src/tests/CSharpConsumer/Program.cs:75-76 -->
```csharp
@string bare = ToUpper("gopher");                       // using static go.strings_package;
@string qualified = strings_package.ToUpper("gopher");  // using go;
```

**An import for its side effect needs a line of code.** In Go, `import _ "github.com/lib/pq"` registers a database driver, and
`import _ "image/png"` an image format. C# has no such import: a `using` or a package reference alone does not load the
package, and nothing is registered. Use something of the package first:

<!-- illustration: one line for each kind; they stand in no source of the repository -->
```csharp
_ = new pq.Driver();     // before sql.Open("postgres", ...)
_ = new png.Encoder();   // before image.Decode
_ = md5.New();           // before crypto.MD5.New()
```

Without the line, `sql.Open` returns `sql: unknown driver "postgres" (forgotten import?)`, `image.Decode` returns
`image: unknown format`, and `crypto.MD5.New()` panics with `crypto: requested hash function #2 is unavailable`. A program that
uses the package anyway needs no such line.
<!-- 2026-12-27 (C5): measured on linux-x64 with the go.* 1.26.12.1 packages, each with the package referenced, once with the
     using alone and once with the line. The drivers were lib/pq 1.12.3 and go-sql-driver/mysql 1.10.0. The registration is in the
     package's module initializer, which .NET runs before the first use of anything in the assembly. A line later in the same
     method is enough too: .NET loads the package when it compiles the method. That is why the line is given before the call. -->

### How a Go declaration appears in C#

| Go | C# |
|---|---|
| `func Atoi(s string) (int, error)` | `public static (nint, error) Atoi(@string s)` |
| `func (d Duration) String() string` | `public static @string String(this Duration d)` |
| `func (b *Builder) WriteString(s string) (int, error)` | `public static (nint, error) WriteString(this ж<Builder> Ꮡb, @string s)` |
| `func (uuid *UUID) UnmarshalText(data []byte) error` | `public static error UnmarshalText(this ref UUID uuid, slice<byte> data)` |
| `type Duration int64` | `partial struct Duration` |
| `const Second Duration = 1000 * Millisecond` | `public static Duration Second => 1000000000` |
| `var ErrSyntax = errors.New("invalid syntax")` | `public static error ErrSyntax` |
| `type Writer interface { Write(p []byte) (n int, err error) }` | `partial interface Writer { (nint n, error err) Write(slice<byte> p); }` |

Each function, type, constant and variable sits in its package class, so the C# caller writes `strconv.Atoi(..)`,
`time.Second` and `io.Writer`. Each method sits in its receiver type's method holder (`timeᴛDuration`), and a call
reads `d.String()`. A value method extends `T`; a pointer method extends `ж<T>` or `ref T` ([Pointers](#pointers)).

Because methods are not in the package class, a constant may share a method's name as it does in Go: `time.Second`
keeps its name beside `Time`'s `Second()` method.
<!-- Until 2026-11-11 every method was a member of the package class, and a clashing name took a `Δ` prefix: `time.Second` was `time.ΔSecond`. -->

A Go interface is a C# interface, so a C# class can implement one and hand it to Go:

<!-- source: src/tests/CSharpConsumer/Program.cs:344-354 -->
```csharp
sealed class CollectingWriter : io.Writer
{
    public readonly StringBuilder Text = new();

    public (nint n, error err) Write(slice<byte> p)
    {
        string chunk = (@string)p;      // Go: string(p)
        Text.Append(chunk);
        return (len(p), null);
    }
}
```

<!-- illustration: adapted, owed a real excerpt -->
```csharp
var log = new CollectingWriter();
fmt.Fprintf(log, "%d gophers\n", 3);    // Go calls the C# Write
// log.Text.ToString() == "3 gophers\n"
```

<!-- attribute-shown: hand-written code keeps it -->
**Declaring a Go interface in your own C#** (a `[GoType] partial interface`, generic or not) needs two things:

- the `go.gen` package, the go2cs source generator, referenced with `PrivateAssets="all"`, as a `-recurse=nuget`
  conversion already does; `go.lib` does not bring it. Give it the same version as your other `go.*` packages;
- a place inside a class whose name ends in `_package`, in a namespace, as converted code has it.

Without `go.gen`, an assertion to your interface fails even when the value has every method, and nothing warns at build
time: the two-result form reads false and the one-result form panics with `interface conversion`. With `go.gen` and the
interface in another place, the build stops with [`GO2CS0023`](DiagnosticCodes.md), which names it. Before
1.26.12.1 the build did not stop there, and the assertion failed in the same way. A struct with fields stops it
too; for one without fields, or a type with a definition, `GO2CS0023` is a warning.

```xml
<PackageReference Include="go.gen" Version="1.26.12.3" PrivateAssets="all" />
```

This program needs `go.errors` and `go.gen`, and prints `True boom`:

<!-- Written for this page; built and run as it stands from the 1.26.12.1-ci.51355785113 packages, on linux/amd64 by C5 and
     on windows/amd64 by COORD, 2026-12-23. -->
<!-- attribute-shown: hand-written code keeps it -->
```csharp
using errors = go.errors_package;
using MyApp;

object v = errors.New("boom");
var (e, ok) = v._<my_package.Failer>(ᐧ);     // Go: e, ok := v.(Failer)
Console.WriteLine($"{ok} {(ok ? e!.Error() : "")}");

namespace MyApp
{
    public static partial class my_package
    {
        [GoType] public partial interface Failer { @string Error(); }
    }
}
```
<!-- 2026-12-23 (C5, second walk from the packages, linux/amd64): with go.gen, the same interface asserted true in a class
     my_package in namespace MyApp only. Directly in the namespace, or in a class named Types there: builds with no warning and
     reads false. In a class my_package outside any namespace, or in no class and no namespace: CS0400. Since
     2026-12-24 go2cs-gen refuses all four with GO2CS0023 (J62). -->
<!-- 2026-11-30, P2's consumer check (COORD 15:33Z), JIT, against the go.* 1.26.11.2-ci.46397764043 feed: one value
     with every method and two interfaces the consumer declares (Namer, and generic Source[T]). Without go.gen:
     Namer ok=False, Source[int] ok=False, and thing.(Namer) panics "interface conversion"; the build exits 0 with no
     warning. With go.gen (PrivateAssets="all"): all three match Go. The -recurse=nuget emission:
     src/go2cs/projectFileWriter.go:428 `<PackageReference Include="go.gen" Version="$(GoStdLibVersion)" PrivateAssets="all" />`. -->

## Numbers

Go's `int` is a native-sized integer, so it is C# `nint`, and C# `int` is Go's `int32`. The rest match by size:

| Go | C# |
|---|---|
| `int`, `uint` | `nint`, `nuint` |
| `int8`, `int16`, `int32`, `int64` | `sbyte`, `short`, `int`, `long` |
| `uint8` (`byte`), `uint16`, `uint32`, `uint64` | `byte`, `ushort`, `uint`, `ulong` |
| `rune` | `int` |
| `float32`, `float64` | `float`, `double` |

So `len` returns `nint`, and so does `strconv.Atoi`. Hold the result in `var` or `nint`, or cast it where you need
an `int`. C# integer literals `append` to a `slice<nint>` as they are:

<!-- source: src/tests/CSharpConsumer/Program.cs:86-87, 89, 91-92 -->
```csharp
var size = len("héllo");            // nint, Go's int: 6 bytes
int small = (int)len("héllo");      // C# int is Go's int32, so cast when you need one
…
var (num, aerr) = strconv.Atoi("42");   // (nint, error)
…
slice<nint> nums = new nint[] { 1, 2, 3 };
nums = append(nums, 4, 5);              // C# int literals append to a slice<nint>
```

## Strings

A Go string is `@string`: a UTF-8 string, like Go's. (`string` is a C# keyword, and `@` lets the name be used
anyway.) It converts to and from `System.String` implicitly, transcoding between UTF-16 and UTF-8, so a C# string
goes wherever Go takes a string, and a `"..."u8` literal goes in as its UTF-8 bytes, with no transcoding. An
`@string` compares with a C# string literal directly.

<!-- illustration: adapted, owed a real excerpt -->
```csharp
@string hello = "héllo, 世界";      // System.String converts to @string (UTF-16 to UTF-8)
string back = hello;                // and back (UTF-8 to UTF-16)
// hello == "héllo, 世界", and strings.HasSuffix(hello, "世界"u8) is true
```

`len` counts UTF-8 bytes, as in Go, even on a C# string: `len("héllo")` is 6. To count characters, count runes:
`len(hello)` is 14 bytes, and `utf8.RuneCountInString(hello)` counts its 9 runes.

**A C# string in a Go `any` is not equal to Go's string.** Where a Go function takes a string, C# converts yours. Where it takes `any`,
which is `object` in C#, nothing is converted, and there is no error. Go prints the text and says that it is a string, but `==` with a Go
string is false, a map does not find it as a key, and `reflect.DeepEqual` is false. Write the conversion yourself, also for the
values that you put into a Go map or slice of `any`:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
query.Run((@string)"Dune");                                          // a parameter of type any
var input = new map<@string, object> { ["title"] = (@string)"Dune" };   // a value of type any
```

A C# `List` or `Dictionary` is no Go slice or map: in an `any` Go sees an unknown type. Build a `slice<object>` or a
`map<@string, object>`, with numbers as `nint` or `double`.

<!-- 2026-12-28 (C5; COORD's order, J572): a console project that references a converted func Describe(x any), linux-x64, the packages of the
     next release's rehearsal: "hi" and a string variable is=true eq=false map=0 DeepEqual=false, (@string)"hi" all true; the same for a value
     of map[string]any and an element of []any. %T of a List<string> is List[string], of a Dictionary Dictionary[string,interface {}]. -->

## Printing Go values

Print a Go value through `fmt`, or call its `String()` or `Error()` method, and you get the text Go prints:

<!-- source: src/tests/CSharpConsumer/Program.cs:108-110, 112 -->
```csharp
error diskFull = errors.New("disk full");
time.Duration wait = 1500 * time.Millisecond;
fmt.Println(diskFull, wait);        // disk full 1.5s
…
Console.WriteLine($"{diskFull.Error()} after {wait.String()}");    // disk full after 1.5s
```

`Console.WriteLine(x)`, `$"{x}"` and a debugger call .NET's `ToString()`, and it gives the same text. A converted
value's `ToString()` returns its `Error()`, else its `String()`, chosen the way `fmt`'s `%v` chooses: for a pointer,
`Error()` wins over `String()` whichever of them has the pointer receiver. A value with neither method prints its
fields or its underlying value, and a pointer with neither prints its address.

<!-- source: src/tests/CSharpConsumer/Program.cs:114 -->
```csharp
Console.WriteLine($"{diskFull} after {wait}");                    // disk full after 1.5s
```

A method that panics prints Go's `%!v(PANIC=String method: …)` text instead of throwing. A Go func value (a .NET
delegate) keeps its .NET text. A value of a generic Go type prints its fields or its underlying value, not its
`String()` or `Error()`, because its methods are generic extension methods, which `ToString()` does not call. A
`*big.Float` prints its `String()`, 10 significant digits, where `%v` calls its `Format` method and prints the
shortest exact text.
`fmt.Sprintf("%v", x)` gives the Go text of any value as an `@string`. Converted Go code's `print` and `println`
print a named value's underlying value and a pointer's address, as in Go, never its `String()`. That holds for a
type-parameter value in generic code too.
<!-- A pointer: src/core/golib/builtin.cs:3679 (`IPrintPointer pointer => GoPrintText.NilText(arg) ?? pointer.PrintPointer(),`).
     Every other value: src/core/golib/builtin.cs:3680 (`_ => GoPrintText.NilText(arg) ?? GoPrintText.Text(arg) ?? arg.ToString()`).
     The run-time unwrap of a named basic type:
     src/core/golib/GoPrintText.cs:31 (`GoReflect.TryUnwrapWrapperValue(value, out object? underlying)`).
     Guard:
     src/tests/GolibTests/PrintFloatArgumentTests.cs:78 (`ANamedBasicTypePrintsItsUnderlyingValueNeverItsStringMethod`).
     Probe at 3e3f18925a: func show[T any](v T) { println(v) } emits println((v).OrTypedNilOf()), which passes the
     boxed value to that unwrap; go1.26.10 prints 1000000000 for show(time.Second). -->

A debugger display also calls `ToString()`, so it runs the type's `String()`. A `String()` that blocks or runs long
hits the debugger's evaluation timeout.

`fmt` formats Go values, so give it a `slice<T>` rather than a C# array:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
slice<nint> scores = new nint[] { 7, 8, 9 };
// fmt.Sprintf("%v", scores) == "[7 8 9]"
```

## Errors

Go reports failure with an `error` value rather than an exception, and you check it exactly as in Go. A function
with several results returns a C# tuple:

```go
n, err := strconv.Atoi("42")
if err != nil {
    fmt.Println("not a number:", err)
}
```

<!-- source: src/tests/CSharpConsumer/Program.cs:120-124 -->
```csharp
var (n, err) = strconv.Atoi("42");
if (err != nil)
{
    Console.WriteLine($"not a number: {err.Error()}");
}
```

Wrapping and matching work as in Go:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
var (_, bad) = strconv.Atoi("forty-two");
error wrapped = fmt.Errorf("reading config: %w", bad);
// wrapped.Error() == "reading config: strconv.Atoi: parsing \"forty-two\": invalid syntax"
// errors.Is(wrapped, strconv.ErrSyntax) is true
```

`errors.Is` asks for one certain error. To ask for a kind of error, and to read its fields, use `errors.AsType`, with the type as Go
code would write it, `*strconv.NumError`:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
var (numError, isNumError) = errors.AsType<ж<strconv.NumError>>(wrapped);
if (isNumError)
{
    Console.WriteLine($"{numError.Value.Func}: {numError.Value.Num}");   // Atoi: forty-two
}
```

Do not use C#'s own `is` or `switch` for this. `bad is ж<strconv.NumError>` compiles, and is always false: when a pointer is
stored in an `error`, C# sees the object that holds the pointer, and that object has a type of its own. An error that is
wrapped in another one is not found by `is` either.

<!-- 2026-12-28 (C5; COORD's order): run on linux-x64 with the published go.* packages 1.26.12.2, from an empty home: AsType true with
     "Atoi: forty-two" for the wrapped error; `is` false for ж<strconv.NumError> as an error and as an object, whose type is
     NumErrorжerror. A type that Go uses without a pointer, syscall.Errno, does answer to `is`; the advice holds for it all the same. -->

Compare an error with `nil`. To produce a nil error from C#, write `null` (or `default`), and make a Go error with
`errors.New`:

<!-- source: src/tests/CSharpConsumer/Program.cs:53-57 -->
```csharp
static error CheckName(@string name)
{
    if (len(name) == 0) return errors.New("empty name");
    return null;                        // a nil error: write null (or default)
}
```

A project made by `dotnet new` has nullable warnings on, and there the compiler warns about a `null` returned as an
`error` (CS8603, or CS8619 in a tuple). Write `null!` instead, or set `<Nullable>annotations</Nullable>` in the project.

Where the rest of a C# program expects exceptions, turn the error into one at the boundary:

<!-- source: src/tests/CSharpConsumer/Program.cs:60-65 -->
```csharp
static nint ParsePort(@string text)
{
    var (port, err) = strconv.Atoi(text);
    if (err != nil) throw new FormatException(err.Error());
    return port;
}
```

`Must()` does this in one call, on a bare `error` result or on up to three values before the `error`: it returns the
values when the error is nil, and otherwise throws `GoErrorException`. That is a `PanicException`, as a failed Go
`Must` panics, and its `Err` is the original error, so `errors.Is` still works:

<!-- source: src/tests/CSharpConsumer/Program.cs:140, 142-144, 146-148, 150 -->
```csharp
nint port = strconv.Atoi("8080").Must();    // the value, or a GoErrorException
…
try
{
    strconv.Atoi("eighty").Must();
…
}
catch (GoErrorException ex) when (errors.Is(ex.Err, strconv.ErrSyntax))
{
…
}
```

In the `catch`, `ex.Message` is the Go error's text: `strconv.Atoi: parsing "eighty": invalid syntax`.

## Panics and exceptions

A Go `panic` that is not recovered reaches C# as a `PanicException`. Its `State` is the value Go passed to
`panic`, and its `Message` is that value's text, as Go prints it:

<!-- source: src/tests/CSharpConsumer/Program.cs:153-155, 157-160, 162 -->
```csharp
try
{
    uuid.MustParse("not-a-uuid");
…
}
catch (PanicException panic)
{
    // panic.State is the value Go passed to panic; panic.Message is its text
…
}
```

Here `panic.Message` starts `uuid: Parse(not-a-uuid)`.

A panic that nothing catches ends the program as Go ends it: exit code 2, and Go's report on standard error. The
report names your own C# methods in stack order, innermost first, among any Go functions on the stack, each with its
file and line:

<!-- source: src/tests/CSharpConsumer/Program.cs:373, 375, 377-381 -->
```csharp
static nint CrashOuter() => CrashMiddle() + 1;
…
static nint CrashMiddle() => CrashDeep() + 1;
…
static nint CrashDeep()
{
    slice<nint> one = new nint[] { 7 };
    return one[3];                      // Go: panic: runtime error: index out of range [3] with length 1
}
```

```text
panic: runtime error: index out of range [3] with length 1

goroutine 1 [running]:
Program.CrashDeep(...)
	/work/consumer/Program.cs:380
Program.CrashMiddle(...)
	/work/consumer/Program.cs:375
Program.CrashOuter(...)
	/work/consumer/Program.cs:373
…
```

A Go function prints as Go names it (`strings.Map()`, with its Go file and line), a lambda with the name the C#
compiler gave it, and a namespace stands before the type. The lines come from the program's `.pdb`; without it, and
in a Native AOT build, a C# method prints with its name alone. A method the JIT inlined has no frame, as in a .NET
stack trace. Frames of .NET and of go2cs's own runtime are left out.
<!-- 2026-12-28 (P3, J564), go1.26.12, linux/amd64, Release, at claude/c1-next-union-rehearsal c182781ef0 with this
     change: src/tests/CSharpConsumer run with `index`, `callback` and `goroutine` printed the reports its checks 14
     read, exit 2 each; the report above is the first, its path shortened. In 1.26.12.2 or earlier the same program
     printed the panic line and `goroutine 1 [running]:` with no frame. Code: src/core/runtime/managed_impl.cs
     `hostFrameName`. -->

The other way round, a C# exception thrown from C# code that Go calls (a C# `String()` method that `fmt` calls,
say) reaches your C# caller unchanged. Go's deferred calls still run on the way out, and Go's `recover()` does not
catch it, so Go code cannot swallow it:

<!-- source: src/tests/CSharpConsumer/Program.cs:357-360 -->
```csharp
sealed class NotReady : fmt.Stringer
{
    public @string String() => throw new InvalidOperationException("not ready");
}
```

<!-- illustration: adapted, owed a real excerpt -->
```csharp
fmt.Sprint(new NotReady());     // fmt calls the C# String method, under a Go recover()
// throws the C# InvalidOperationException from NotReady.String()
```

Two exceptions are Go's own: `NullReferenceException` and `DivideByZeroException` are how .NET reports a nil
dereference and an integer division by zero, so Go code treats them as Go runtime panics, which `recover()` can
catch.

## Slices

A Go slice is `slice<T>`. `foreach` over a slice gives its values, as over any C# collection. `range(s)` gives
Go's `(index, value)` pairs, so the loop reads like Go's `range`:

<!-- source: src/tests/CSharpConsumer/Program.cs:183-188, 190-191 -->
```csharp
slice<@string> words = strings.Fields("  the quick  brown fox ");
var lengths = new StringBuilder();
foreach (var (i, w) in range(words))    // Go: for i, w := range words
{
    lengths.Append($"{i}:{len(w)} ");
}
…
nint letters = 0;
foreach (var w in words) letters += len(w);     // Go: for _, w := range words
```

For the indices alone, range the length: `foreach (var i in range(len(words)))`, Go's `for i := range len(words)`.
A Go array works the same way. A named slice type ranges with its element type named, `range<uint>(x)`, because C#
cannot infer it through the type's conversion to `slice<T>`.

A collection expression builds a slice where C# knows the target is a `slice<T>`, as Go's `[]int{2, 3, 5}` does:

<!-- source: src/tests/CSharpConsumer/Program.cs:193-194 -->
```csharp
slice<nint> primes = [2, 3, 5];     // Go: primes := []int{2, 3, 5}
slice<@string> none = [];           // an empty slice, not nil
```

`[]` is an empty slice, as Go's `[]string{}` is; a nil slice is `nil` or `default`. Where C# has no target type,
as with `var`, name it: `var primes = slice<nint>([2, 3, 5]);`.

LINQ sees the slice as its values. The same holds for a Go array and for a named slice or array type:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
// words.Count(w => len(w) == 5) == 2
List<@string> list = new(words);
@string[] array = words.ToArray();
```

A C# array converts to a slice implicitly, and the slice **shares** the array, as a Go slice shares its backing
array: a write through either one shows in the other. Converting a slice back to `T[]` makes a copy. `ToSpan()`
gives a `Span<T>` over the slice's elements without copying.

<!-- source: src/tests/CSharpConsumer/Program.cs:205-207, 209, 212 -->
```csharp
int[] numbers = [1, 2, 3];
slice<int> shared = numbers;        // wraps the same array: no copy
shared[0] = 10;
…
int[] copy = shared;                // converting back to T[] copies
…
Span<int> span = shared.ToSpan();   // a view, no copy
```

`len` works on a slice, an array, a map, a channel or a string, as in Go.

## Maps

A Go map is `map<K,V>`. Reading a missing key gives the zero value, the comma-ok form tells you whether the key is
there, and `delete` removes one:

```go
ages := map[string]int{"ann": 31, "bob": 42}
age, ok := ages["ann"]
delete(ages, "bob")
```

<!-- source: src/tests/CSharpConsumer/Program.cs:217-218, 220, 222, 224-225 -->
```csharp
var ages = new map<@string, nint> { ["ann"] = 31, ["bob"] = 42 };
nint unknown = ages["zed"];         // a missing key gives the zero value
…
var (age, ok) = ages["ann", ꟷ];     // Go: age, ok := ages["ann"]
…
delete(ages, "bob");
…
nint total = 0;
foreach (var (name, years) in ages) total += years;   // Go: for name, years := range ages
```

The `ꟷ` in the comma-ok read comes from `go.builtin`; it picks the form that returns `(value, ok)`. The order of
a `foreach` over a map is randomised, as in Go, so do not depend on it. A Go map is also an `IDictionary<K,V>`, so
it goes to C# code that takes one:

<!-- source: src/tests/CSharpConsumer/Program.cs:227 -->
```csharp
IDictionary<@string, nint> dict = ages;   // a Go map is an IDictionary<K, V>
```

## Pointers

A Go `*T` is `ж<T>`, a box holding a value on the heap. Go's `new(T)` is `@new<T>()`, and `var` holds the box
without your writing its type:

<!-- source: src/tests/CSharpConsumer/Program.cs:231-233 -->
```csharp
var sb = @new<strings.Builder>();   // Go: sb := new(strings.Builder)
sb.WriteString("go");
sb.WriteString("pher");
```

`sb.String()` is then `"gopher"`. Every pointer method takes the box. Some, such as uuid's `UnmarshalText`, also take a plain local, passed by
reference, so the method updates it:

<!-- source: src/tests/CSharpConsumer/Program.cs:235-236 -->
```csharp
var target = new uuid.UUID();
error uerr = target.UnmarshalText("6ba7b810-9dad-11d1-80b4-00c04fd430c8"u8.ToArray());
```

`Ꮡ(value)` makes a new box holding a copy of the value, like Go's `&T{...}`, and `.Value` reads or writes what a
box holds. For a value method, call it on `.Value`.

<!-- source: src/tests/CSharpConsumer/Program.cs:238-239, 241-243 -->
```csharp
ж<uuid.UUID> boxed = Ꮡ(new uuid.UUID());    // Go: boxed := &uuid.UUID{}
boxed.UnmarshalText("6ba7b810-9dad-11d1-80b4-00c04fd430c8"u8.ToArray());
…
nint count = 1;
ж<nint> counter = Ꮡ(count);         // a new box holding a copy of count
counter.Value = 2;
```

`count` is still 1: the box holds a copy.

`@new<T>()` holds Go's zero value of `T`. For a converted type that is what Go's `new(T)` gives. For a struct you
write in C# yourself, it is the struct's `default`: its parameterless constructor and field initializers do not run.
To box a constructed value, write `Ꮡ(new MyStruct())`.
<!-- 2026-11-29 (P2, the new<T> seat, P3's review NIT 3): @new<T> builds its zero with GoZero<T>, which constructs a
     struct only through the hook or factory go2cs-gen writes on a converted one; before, Activator ran the
     parameterless constructor of any struct. src/core/golib/builtin.cs, @new<T>. -->

## Goroutines and channels

`goǃ` starts a goroutine, from C# as from converted Go, and a Go channel is `channel<T>`, with `Send` and
`Receive`:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
var results = new channel<nint>(1);
goǃ(() => results.Send(42));        // Go: go func() { results <- 42 }()
// results.Receive() == 42
```

`sync.WaitGroup` works as in Go. `Close` closes a channel, and `foreach` ranges over it until it is closed and
drained:

<!-- source: src/tests/CSharpConsumer/Program.cs:251-261 -->
```csharp
var wg = @new<sync.WaitGroup>();
var squares = new channel<nint>(3);
for (nint i = 1; i <= 3; i++)
{
    wg.Add(1);
    goǃ(k => { squares.Send(k * k); wg.Done(); }, i);   // i is passed now, as in Go's go f(i)
}
wg.Wait();
squares.Close();
nint sum = 0;
foreach (var sq in squares) sum += sq;  // Go: for sq := range squares, until it is closed
```

`TrySend` and `TryReceive` never wait: they return `false` when the operation would block. An unbuffered channel
(`new channel<T>(0)`) makes the sender wait for a receiver, as in Go, and Go's `select` is available too
([Channels and select](ConversionStrategies.md#channels-and-select)).

<!-- illustration: not converter output -->
```csharp
var mailbox = new channel<@string>(1);
// mailbox.TrySend("hi") is true, and a second TrySend is false: the buffer is full
// mailbox.TryReceive(out var got) is true, with got == "hi"
```

`ReceiveAsync` and `SendAsync` are the awaitable forms of `Receive` and `Send`, for C# code that must not block a
thread. They are the same channel operations, waiting in the channel's own queue with Go's rules, and they take a
`CancellationToken`: a canceled receive takes no value, and a canceled send delivers nothing.

<!-- source: src/tests/CSharpConsumer/Program.cs:277-279 -->
```csharp
var replies = new channel<nint>(0);
Task<nint> reply = replies.ReceiveAsync();      // awaitable: no thread waits for the sender
goǃ(() => replies.Send(99));
```

`reply` completes with 99.

A few things behave as Go's runtime does, so they are worth knowing from the C# side:

- By default, each goroutine runs on its own thread for as long as it runs. golib reuses the thread for a later goroutine
  once it ends, so starting one usually costs a hand-off rather than a new thread.
- `Send`, `Receive` and `WaitGroup.Wait` block the calling thread until they can complete. Keep them off a UI
  thread: await `ReceiveAsync` or `SendAsync` instead, or run them inside `Task.Run`.
- A panic that a goroutine does not recover ends the process, as it does in Go. The goroutine runs on its own
  thread, so a `try`/`catch` around `goǃ` cannot see it; catch it inside the goroutine's own body instead, or
  let it end the program as Go would.

## A real third-party module: uuid

[`github.com/google/uuid`](https://github.com/google/uuid) shows most of these shapes at once. `uuid.UUID` is a Go
`[16]byte`, a fixed-size array, and it indexes like one:

<!-- source: src/tests/CSharpConsumer/Program.cs:290-291, 294, 296, 299 -->
```csharp
uuid.UUID id = uuid.New();
@string text = id.String();
…
var (parsed, perr) = uuid.Parse("6ba7b810-9dad-11d1-80b4-00c04fd430c8");
…
var (_, badId) = uuid.Parse("not-a-uuid");
…
Span<byte> view = parsed.ToSpan();
```

`perr` is nil and `badId` is not, `parsed[0]` is `0x6b`, and `len(parsed)` is 16.

A Go array is a value: `copied := parsed` copies its 16 bytes. A C# assignment copies only the struct around
them, so both variables would share the bytes; `Clone()` makes the copy Go makes:

<!-- source: src/tests/CSharpConsumer/Program.cs:301 -->
```csharp
uuid.UUID copied = parsed.Clone();  // Go: copied := parsed
```

uuid's `Version` type keeps its Go name beside the `Version` method, because the method stands in the
`UUID` type's method holder, not in the package class:

<!-- source: src/tests/CSharpConsumer/Program.cs:304 -->
```csharp
uuid.Version version = parsed.Version();    // the type and the method keep the name Version
```
<!-- Until 2026-11-11 the type was `uuid.ΔVersion`, because the package class also held the `Version` method. -->

`MustParse`, like other Go `Must` functions, panics on bad input; see [Panics and exceptions](#panics-and-exceptions).

## Generics: hashset

[`github.com/ritchiecarroll/hashset`](https://github.com/ritchiecarroll/hashset)'s `HashSet[T]` is a Go map type,
and its generic functions and methods keep their type parameters. `hashset.NewHashSet<int>` is Go's
`hashset.NewHashSet[int32]`:

<!-- source: src/tests/CSharpConsumer/Program.cs:308, 312-313, 315 -->
```csharp
var set = hashset.NewHashSet<int>(new[] { 1, 2, 3 });   // Go: hashset.NewHashSet[int32]
…
var keySum = 0;
foreach (var (key, _) in set) keySum += key;   // a Go map: (key, value) pairs
…
slice<int> keys = set.Keys();
```

`set.Add(2)` returns false, since 2 is already in the set, and `set.Add(4)` returns true.

`AsReadOnlySet()` hands any Go map's keys, a plain `map<K,V>` or a named map type like `HashSet<T>`, to C# code
that takes an `IReadOnlySet<K>`. The view is live and read-only, and a nil map is the empty set:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
IReadOnlySet<int> members = set.AsReadOnlySet();    // a live, read-only view of the keys
// members.Contains(4) is true
```

<a id="rough-edges"></a>

## Good to know

Each item is a first surprise, and what to write instead.

- **A Go method does not compile.** Import the package's namespace as well as its alias: `using go;` for a
  standard-library package without a slash, `using go.encoding;` for `encoding/hex`, `using go.github.com.google;`
  for uuid ([Imports](#imports)).
- **Warning CS8981 on each alias.** The NuGet packages switch it off for you. With a conversion you reference as
  projects, or with `GoConsumerUsings` set to `false`, add `<NoWarn>$(NoWarn);CS8981</NoWarn>` to the project.
- **`array<T>.Alias` or a `slice<T>` static member does not compile (CS0119).** With `using static go.builtin`,
  the builtin functions `array<T>(…)` and `slice<T>(…)` are found first: write `go.array<T>.Alias` and `go.slice<T>`
  ([Public surface](PublicSurface.md)).
- **Warning GO2CS0022 on a name under a Go `internal` or `vendor` package** (`go.internal.*`,
  `go.crypto.@internal.*`, `go.vendor.*`). Go lets only the standard library, or code
  under the package's own root, import an `internal` or `vendor` package, and Go changes those packages without
  notice between releases, so they carry no compatibility promise ([Public surface](PublicSurface.md#tier-3-no-promise)).
  Use the public package that wraps what you need. A value of an internal type that a public function returns is
  fine: `var` and its methods do not name the package.
- **`int n = len(s)` does not compile.** Go's `int` is `nint`: use `var`, `nint`, or a cast ([Numbers](#numbers)).
- **`error e = nil;` does not compile.** Compare with `nil`, but produce a nil error with `null` or `default`.
- **`foreach (var (i, v) in s)` does not compile.** `foreach` over a slice or an array gives its values; Go's
  `(index, value)` pairs are `range(s)`: `foreach (var (i, v) in range(s))` ([Slices](#slices)).
- **`$"{f}"` on a Go func value prints the delegate's .NET type name.** Print it through `fmt` instead
  ([Printing Go values](#printing-go-values)).
- **A copy of a Go array value shares its bytes.** `var b = a;` on a `uuid.UUID` copies the C# struct, not the
  array inside it: write `a.Clone()`.
- **A Go map type is not an `ISet<T>`.** It is an `IDictionary<K,V>`; hashset's `HashSet<T>` is
  `IDictionary<T, EmptyStruct>`. Use its Go methods, `len` and `foreach`, pass it where an `IDictionary` goes, or
  call `AsReadOnlySet()` for an `IReadOnlySet<T>` of its keys ([Generics: hashset](#generics-hashset)).
- **Errors are values, not exceptions.** Check `err != nil` after each call that can fail, and throw where your C#
  wants an exception, or call `Must()` ([Errors](#errors)).
- **A channel call blocks its thread.** Keep `Send`, `Receive` and `Wait` off a UI thread: await `ReceiveAsync`
  or `SendAsync`, or wrap them in `Task.Run`.
- **Startup is faster from `dotnet publish`.** The converted packages are IL that the JIT compiles the first time
  each method runs. ReadyToRun compiles it ahead of time, and the .NET SDK applies ReadyToRun only when it
  publishes: `dotnet run` and `dotnet build` never do. A program that go2cs converts sets
  `<PublishReadyToRun>true</PublishReadyToRun>` in its project. In your own project that references `go.*`
  packages, add that property and run the output of `dotnet publish -c Release`. ReadyToRun shortens a converted
  program's startup noticeably; [Tuning converted code](Tuning.md#choosing-a-deployment) has a measurement. A single-file publish also needs
  `<PublishReadyToRunComposite>false</PublishReadyToRunComposite>`, because its default composite image runs the
  ReadyToRun compiler out of memory
  ([Known issues](KnownIssues.md#a-single-file-publish-with-composite-readytorun-runs-out-of-memory)).
  <!-- The converter's Exe template: src/go2cs/csproj-template.xml:58 `<PublishReadyToRun>true</PublishReadyToRun>`
       (with PublishTrimmed, scoped off Library projects). The figure: P1's measurement of PerfStartup
       (src/tests/Performance/PerfStartup) at a5aa6a23f7 on linux-x64, median 488 ms under the JIT and 329 ms with
       ReadyToRun (-33%). Checked with .NET SDK 10.0.112 on linux-x64: `dotnet publish -c Release` with the
       property infers the runtime identifier and writes a ReadyToRun image; `dotnet build` of the same project
       does not. -->
- **`System.Text.Json` throws "Reflection-based serialization has been disabled for this application".** The .NET SDK
  turns that library's reflection off in every project that sets `PublishTrimmed` or `PublishAot`. A program that go2cs
  converts sets `PublishTrimmed`, so C# code you add to one meets this in `dotnet run` as well as in the published
  program. Go's own `encoding/json` is not affected. To serialize your C# classes, turn the reflection back on in the
  project file:

  ```xml
  <JsonSerializerIsReflectionEnabledByDefault>true</JsonSerializerIsReflectionEnabledByDefault>
  ```

  This works with the default trim mode, `partial`, which keeps your own classes whole. With `TrimMode` set to `full`
  it is not enough: the properties of your classes can be trimmed away, and the serializer then writes `{}` without an
  error. There, use .NET's
  [source generation](https://learn.microsoft.com/dotnet/standard/serialization/system-text-json/source-generation)
  for JSON instead.
  <!-- 2026-12-27 (i9), win-x64, .NET SDK 10.0.405, go.* 1.26.12.1. A C# class written and read with JsonSerializer:
       ok in a project with no trim setting; InvalidOperationException in `dotnet run` with PublishTrimmed or PublishAot
       in the project, in a trimmed publish and in a Native AOT publish; ok with the property in both publishes. With
       the property, PublishAot and TrimMode=full: writes {} with exit 0, and the read throws NotSupportedException. In
       a converted program with a C# file added, `dotnet run`: throws without the property, ok with it. The switch is
       set by Microsoft.NET.ILLink.targets, under Condition PublishTrimmed == true. Source generation with TrimMode=full: write and read ok, trimmed
       publish and Native AOT. -->
- **Glyphs.** Consumer code rarely types one: `var` hides `ж<T>`, `@new<T>()` stands in for `Ꮡ`, channels have
  `Send` and `Receive`, and aliases keep call sites Go-shaped. What remains is `goǃ`, which completion lists when
  you type `go`, `ꟷ` in a map's comma-ok read, and the occasional `Δ` name, such as a field named like its own struct (`l.ΔLabel`). Every glyph
  is in the table at
  [Reading Converted Code: Names and Glyphs](ConversionStrategies.md#reading-converted-code-names-and-glyphs).

## Further reading

- [The public surface](PublicSurface.md): which converted names are a promise, which are not, and how a promised
  name changes.
- [Limitations](Limitations.md): where converted Go differs from Go, and what to do about it.
- [Frequently asked questions](FAQ.md): short answers for Go and C# developers meeting go2cs.
- [Conversion Strategies](ConversionStrategies.md): how each Go construct is converted, and why.
