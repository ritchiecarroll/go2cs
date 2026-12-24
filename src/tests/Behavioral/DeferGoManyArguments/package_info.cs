// go2cs code converter defines `global using` statements here for imported type
// aliases as package references are encountered via `import' statements. Exported
// type aliases that need a `global using` declaration will be loaded from the
// referenced package by parsing its 'package_info.cs' source file and reading its
// defined `GoTypeAlias` attributes.

// Package name separator "dot" used in imported type aliases is extended Unicode
// character '\uA4F8' which is a valid character in a C# identifier name. This is
// used to simulate Go's package level type aliases since C# does not yet support
// importing type aliases at a namespace level.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.main_package;

// For encountered type alias declarations, e.g., `type Table = map[string]int`,
// go2cs code converter will generate a `global using` statement for the alias in
// the converted source, e.g.: `global using Table = go.map<go.@string, nint>;`.
// Although scope of `global using` is available to all files in the project, all
// converted Go code for the project targets the same package, so `global using`
// statements will effectively have package level scope.

// Additionally, `GoTypeAlias` attributes will be generated here for exported type
// aliases. This allows the type alias to be imported and used from other packages
// when referenced.

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<T, I>(Pointer = true)]
[assembly: GoImplement<T, I>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(T))]
[assembly: GoFieldAccess(typeof(box))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA8gopSigoKmopSiggAKEqKUsgALEoKClLKCgpSypIKCgqSAgKKAgKKClIKUgqaCggAIEoKCgqaCgpSCgoKCgpSCgoKClJSCkoCSgpSCgoKCgpSCgoKCgoKCgpKCgoKCgpKCgoKCkoKCgoKSgoKCgoKCkpKSgoKCgoKSkpKSkpKCgoKCgoKCgoKCoJKCgoKSgoKCgrKygJKCkoKCgoKCgoKCgoKCgoKCgoCSgoKigJKCgoKCkoKCgICAkoKC0pKSgoKCgoKCkoKUgqKClIKSgoKCgoKAkoKS", "93-97:1;104-110:1;106-108:1.1;111-116:2;112-114:2.1;117-124:3;118-122:3.1;119-119:3.1.1;125-131:4;126-129:4.1;132-135:5;136-140:6;141-146:7;147-151:8;152-156:9;157-166:10;167-178:11;179-186:12;185-185:12.1;187-192:13;193-201:14;196-196:14.1;198-198:14.2;199-199:14.3;202-211:15;212-225:16;214-214:16.1;218-218:16.2;226-226:17;227-235:18;238-241:19;243-246:20;248-251:21;253-257:22;254-254:22.1", "229=main.T.V", "339=Invoke/1/1/4", "78:17,140:21,146:21,152:21,163:21,170:21,176:21,181:21,183:21,189:21,195:21,203:21,205:21,207:21,214:21,216:21,218:21,220:21,222:21,224:21,230:21,231:21,232:21,244:21,245:21,260:31,262:47,263:47,268:21,269:21,270:27,271:31,273:80,281:21,289:21,294:21,311:21,313:21,314:27,315:27,321:15,327:15,334:15,335:21,345:19", "127:39,128:9,154:58,155:17,237:47,238:13,257:47,258:13,340:47,341:13")]
// </GoSourcePositionMaps>

namespace go;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface setter<X> {}
    [GoBoxViews] internal partial struct box {}
    public partial interface I {}
    [GoValueClone("k")] public partial struct Gen<K> {}
    public partial struct Num {}
    [GoValueClone("arr")] public partial struct T {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface setterΔshape<T, X> { static abstract void Set(T self, @string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16); }
    internal readonly partial struct NumжsetterΔshape : setterΔshape<ж<Num>, Num> { public static void Set(ж<Num> self, @string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) => self.Set(tag, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16); }
    internal readonly partial struct setterΔshapeOf<T, X> : setterΔshape<T, X> where T : setter<X> { public static void Set(T self, @string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) => self.Set(tag, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16); }
    // </ShapeWitnesses>
}
