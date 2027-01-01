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
using static go.github.com.spf13.cobra.doc_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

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
[assembly: GoImplement<byName, sort_package.Interface>]
[assembly: GoImplement<bytes_package.Buffer, io_package.StringWriter>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(GenManHeader))]
[assembly: GoFieldAccess(typeof(go.github.com.spf13.cobra_package.Command))]
[assembly: GoFieldAccess(typeof(go.github.com.spf13.pflag_package.Flag))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/doc/man_docs.go", "man_docs.cs", "ACVMggAGEqKCgpSCgpSCpoKCpoKClIKCgoKUpIIAETSygpSCpoKCpoKClIKUgoKCgoKUlJSCgpSmooKCpsaCgoKCpqKCgpSCgpSUgpSElJSClIK4goKCgoKUgoKCgriygpaUlIKCgoKUgoKCgoKCgoKCgriCgoKClIKUlIKU", "160-184:1;225-229:1", "", "", "77:17")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/doc/md_docs.go", "md_docs.cs", "ACRAooKCgoKCpoKCgoKClKiCqKKClIKUgoKCgqaCpoKCpoKUgoKCgoKCgoKCgsqClIKClIKCgpSUgpSCAAISgoKCqqKCgpSCuIKCgoKUpIKUgpQ=", "53-53:1;91-95:1;126-126:1;127-127:2", "", "", "151:17")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/doc/rest_docs.go", "rest_docs.cs", "ACI8ooKCgoKCgqaCgoKCgoKUqIKogqiigpSClIKCgpSUgoKCgoKClIKmgoKCpoKUgoKCgoKCgoKCgsqClIKClIKClJSClIIAAhKCgqqigoKUgriCgoKClKSClIKUqIKCgoKCgoKUgpQ=", "105-109:1;139-139:1", "", "", "162:17")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/doc/util.go", "util.cs", "ABk0ooKUgoKUlKqCgpTKgoI=")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/doc/yaml_docs.go", "yaml_docs.cs", "ADRqgoKCqKKCgpSCuIKCgoKUpIKUgpSogqiigpSClIKUgqaCpoKClIKCpoKCgoKUgoKCgpSUpoKCgqaClKailIiC7JTquA==", "54-54:1;55-55:2;89-89:1;152-172:1", "", "158=forceMultiLine/1/1/4;167=forceMultiLine/1/2/2,forceMultiLine/2/2/3", "78:17")]
// </GoSourcePositionMaps>

namespace go.github.com.spf13.cobra;

using static global::go.github.com.spf13.cobra.doc_package;

[GoPackage("doc", ImportPath = "github.com/spf13/cobra/doc")]
public static partial class doc_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct byName {}
    internal partial struct cmdDoc {}
    public partial struct GenManHeader {}
    public partial struct GenManTreeOptions {}
    public partial struct cmdOption {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸcpuguy83ꓸgo_md2manꓸv2ꓸmd2man() => builtin.initPackage(typeof(global::go.github.com.cpuguy83.go_md2man.v2.md2man_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸspf13ꓸcobra() => builtin.initPackage(typeof(global::go.github.com.spf13.cobra_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸspf13ꓸpflag() => builtin.initPackage(typeof(global::go.github.com.spf13.pflag_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_yaml_inꓸyamlꓸv3() => builtin.initPackage(typeof(global::go.go.yaml.@in.yaml.v3.yaml_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(doc_package.byName)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class docᴛbyName;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class docᴛbyName {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this byName s) => doc_package.Len⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this byName s, nint i, nint j) => doc_package.Swap⁔(s, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this byName s, nint i, nint j) => doc_package.Less⁔(s, i, j);
}
// </MethodForwarders>
