# DATA: three trim settings for a converted program, and what each does to ordinary .NET libraries

Lane i9, 2026-12-27. Published 1.26.12.1 packages, win-x64, .NET SDK 10.0.405, 4 of 24 CPUs. No go2cs code was changed.

## Answer

The question was whether a converted program should publish with `TrimMode=full` by default. **No: keep `partial`, and trim
the `go.*` packages inside it.** That gives nearly all of the gain, and it broke none of the .NET libraries tried here.
A full trim broke several, and one of them without an error.

COORD accepted this on 2026-12-27, for the release after 1.26.12.2: `partial` stays the default, golib and the `go.*`
packages are marked trimmable, `full` stays the user's own choice, and the new behaviour has a switch to turn it off.

| Setting | .NET framework | golib and `go.*` | The program and all other libraries |
|---|---|---|---|
| `partial` (today) | trimmed | whole | whole |
| `go-only` (proposed) | trimmed | trimmed | whole |
| `full` | trimmed | trimmed | trimmed |

## The gain

Program A is the walkthrough's `fatih/color` program from [`ConvertingAModule.md`](../ConvertingAModule.md). Program B uses
`encoding/json` and `text/template`, and calls methods by name. Each published program printed what Go prints.

| Program and publish | | `partial` | `go-only` | `full` |
|---|---|---|---|---|
| A, default (ReadyToRun) | size | 108.1 MB | 95.2 MB | 94.9 MB |
| | start | 286 ms | 277 ms | 277 ms |
| A, Native AOT | size | 263.6 MB | 208.6 MB | 207.0 MB |
| | start | 150 ms | 74 ms | 73 ms |
| | publish | 346 s | 290 s | 291 s |
| B, default (ReadyToRun) | size | 103.1 MB | 90.6 MB | 90.5 MB |
| | start | 392 ms | 381 ms | 380 ms |
| B, Native AOT | size | 213.9 MB | 168.8 MB | 168.7 MB |
| | start | 142 ms | 80 ms | 80 ms |
| | publish | 238 s | 194 s | 197 s |

A native program is about a fifth smaller and starts in about half the time. The default publish is 12% smaller and
starts 2 to 3% faster.

## Ordinary .NET libraries

A C# program that uses `go.strings` and `go.encoding.json` beside common .NET libraries. Every row works in an untrimmed
build.

| Library | `partial` | `go-only` | `full` |
|---|---|---|---|
| Newtonsoft.Json, write | ok | ok | **writes `{}`, no error, exit 0** |
| Newtonsoft.Json, read | ok | ok | exception |
| YamlDotNet, read | ok | ok | ok; exception in Native AOT |
| XmlSerializer, write | ok | ok | ok; exception in Native AOT |
| Dapper | ok | ok | exception |
| A class loaded by its name | ok | ok | not found |
| Microsoft.Data.Sqlite | ok | ok | ok |
| Microsoft.Extensions.DependencyInjection | ok | ok | ok |
| System.Text.Json by reflection | exception | exception | exception |
| Size, default publish | 115.7 MB | 82.7 MB | 80.5 MB |
| Size, Native AOT | 152.2 MB | 120.8 MB | 116.8 MB |

- **The cause is not the libraries.** A full trim removes members of the user's own classes, which such a library reaches
  only by reflection.
- **The publish does not point to it.** In the Native AOT publishes, the same assemblies got trim warnings under all three
  settings.
- **Dapper** throws in a Native AOT program under every setting: it generates code at run time.
- **System.Text.Json** throws under every setting because the SDK turns its reflection off, not because of the trim.
  [Consuming converted Go from C#](../ConsumingGoFromCSharp.md#good-to-know) has the property that turns it on. With that
  property and `full`, it writes `{}` as Newtonsoft.Json does.

## How `go-only` was made here, and how it should ship

Here, a target that runs before `PrepareForILLink` set the metadata `TrimMode=link` on golib and each `go.*` assembly
(74 to 83 of them). Both compilers honor that. The SDK's `TrimmableAssembly` list is not enough: ILLink honors it, and the
native compiler ignores it (the executable had the same size as with `partial`). So the sentence on the
[Roadmap](../Roadmap.md#closing-the-native-aot-size-gap) that a setting in the program is not honored is true of the
list, and not of the metadata.

The target depends on a private SDK target, so it is not the form to ship. The supported form is the `IsTrimmable` mark
inside each package's assembly. **That form is not measured here.**

## What supports `go-only`, and what is still open

`go-only` trims a subset of what `full` trims. The hosted full-trim run of 2026-12-26 (52024785469, win-x64, 12 shards)
published 269 behavioral programs with `full`, and none was red because of the full trim. That covers Go code on
Windows. Still open:

- a .NET library that reflects over a type from a `go.*` package;
- the behavioral programs with `go-only` itself;
- Linux and macOS;
- the mark inside the packages.

## How it was measured

One publish per row, one at a time. Start is the median of 30 runs from launch to exit, with the settings interleaved in random order;
the same file entered twice differed by less than 1 ms. Sizes leave out `.pdb` files. Program A's two Native AOT publishes
with `partial` and `full` are those of
[the publish-cost record](DATA-aot-publish-cost-1-26-12-1.md), with the same packages. Library versions: Newtonsoft.Json 13.0.3,
YamlDotNet 16.3.0, Dapper 2.1.66, Microsoft.Data.Sqlite and Microsoft.Extensions.DependencyInjection 10.0.0. Memory and running
speed were not measured.
