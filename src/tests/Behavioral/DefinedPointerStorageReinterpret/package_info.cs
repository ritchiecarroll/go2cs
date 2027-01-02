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
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(PB))]
[assembly: GoFieldAccess(typeof(big))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.Cmd))]
[assembly: GoFieldAccess(typeof(holdsInt))]
[assembly: GoFieldAccess(typeof(node))]
[assembly: GoFieldAccess(typeof(nodeRef))]
[assembly: GoFieldAccess(typeof(pairInts))]
[assembly: GoFieldAccess(typeof(slots))]
[assembly: GoFieldAccess(typeof(withIP))]
[assembly: GoFieldAccess(typeof(withPT))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("finalizer.go", "finalizer.cs", "AAwegoKAtoKClKaCgoKCgpSClIKClII=", "17-17:1")]
[assembly: GoPositionMap("generic.go", "generic.cs", "7sKClKaQlIKCgoI=")]
[assembly: GoPositionMap("kept.go", "kept.cs", "ABo2lKKCppSCsoKCgoKCgoKCgoKClIKCgpSCgoKCgpSCgoKCgoKCgpSCgoKUgoKCgg==")]
[assembly: GoPositionMap("main.go", "main.cs", "AAwslIKCgqaClIKCgqayorSCgoCAkoCAgICSgICAgICSgoCAgICSgoKCgoKCgpSAgICAkoKCgoKUgICAgICkgoKCgoKCgoKCgoI=", "25-29:1;43-43:1;44-44:2;45-45:3;46-46:4;47-47:5;48-48:6;49-49:7;50-58:8;59-59:9;60-65:10;66-66:11", "", "", "", "16:39,17:9")]
[assembly: GoPositionMap("nil.go", "nil.cs", "ABYsgoKCgraSkoKUgoSCoqSQkKKQkKKQkKK2goCSgqaClKQACxiClILEgoKSkrSmgoKCgoKSgoKCgpSCgpSCgoKCgqaWlIKCgoKApIKCtILY", "26-28:1;29-29:2;30-33:3;35-35:4;38-38:5;39-39:6;41-41:7;41-41:7.1;42-42:8;42-42:8.1;43-43:9;43-43:9.1;44-44:10;48-48:1;74-74:1;78-78:2;79-79:3;115-119:1;118-118:1.1", "", "150=Invoke/1/1/4", "122:17", "73:45,74:9")]
[assembly: GoPositionMap("values.go", "values.cs", "AA0ggrKCgoKC0rKwgMqCgqKCgoKClLS0lIKCvIKygoKCqpKClIKCgpSigoLUooKC5KKCguSigoKUooKCgpSigoIABxKCsoKCgpSCgoKClIKCgoKCmoKCgoKCgpSCgoKCgoKUgoKCgoKClIKCgoKClIKCgoKCABY0goKCpoKUpoKCgoKUgoKkgoKYgoKCgpKCmIKCgqKCloKCgoKCgpSCgoKYgoKCgoKClIKCgpiEgoKCloSCgoI=", "22-22:1;23-25:2;24-24:2.1;32-43:1;44-47:2;57-59:1;62-65:2;66-70:3;71-75:4;76-80:5;81-85:6;86-90:7;91-96:8;97-101:9;111-115:1;116-121:2;122-128:3;132-139:4;140-147:5;148-155:6;156-162:7;163-169:8;195-199:1;208-211:1;210-210:1.1;212-215:2;214-214:2.1;216-219:3;218-218:3.1;222-229:4;232-238:5;240-247:6;248-252:7;255-262:8;263-267:9;270-277:10;271-276:10.1;278-285:11;279-284:11.1", "", "", "", "237:43,238:9")]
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
    internal partial struct done {}
    internal partial struct holder {}
    internal partial struct holder2 {}
    [GoBoxViews] internal partial struct holdsInt {}
    internal partial struct node {}
    internal partial struct nodeRef {}
    [GoBoxViews] internal partial struct pairInts {}
    [GoBoxViews] internal partial struct slots {}
    internal partial struct view {}
    [GoBoxViews] internal partial struct withIP {}
    internal partial struct withPT {}
    public partial struct Done {}
    public partial struct Events {}
    public partial struct PB {}
    public partial struct PT {}
    [GoValueClone("pad")] public partial struct big {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
