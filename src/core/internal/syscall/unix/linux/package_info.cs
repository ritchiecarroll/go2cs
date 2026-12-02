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
using static go.@internal.syscall.unix_package;
using System.ComponentModel;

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
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This package's string literals are hoisted to `static readonly` fields (the standard
// library's form, or -hoist-literals), so no converted file passes a bare literal for
// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip
// the assembly.
[assembly: GoHoistedLiterals]

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("", Standard = true)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("internal/syscall/unix/at.go", "at.cs", "AAscgoKCpqKCpqaCgoKmooKmpoKCgpSCgpSUzIKmpoKCgqaqgpSmgoKClK6ClKaCgoKUgoKUzoKUpoKCgpSCgpTOgpSmgoKClIKClMiClA==")]
[assembly: GoPositionMap("internal/syscall/unix/at_fstatat.go", "at_fstatat.cs", "AAscgoKCgqbCgqY=")]
[assembly: GoPositionMap("internal/syscall/unix/copy_file_range_unix.go", "copy_file_range_unix.cs", "AAscsgAEEIKClA==")]
[assembly: GoPositionMap("internal/syscall/unix/eaccess.go", "eaccess.cs", "AAscgtyU")]
[assembly: GoPositionMap("internal/syscall/unix/faccessat_syscall.go", "faccessat_syscall.cs", "AAoW")]
[assembly: GoPositionMap("internal/syscall/unix/fchmodat_linux.go", "fchmodat_linux.cs", "AAwcuIIABxCCgpSCmKKClJSUpqY=")]
[assembly: GoPositionMap("internal/syscall/unix/fcntl_unix.go", "fcntl_unix.cs", "AAsi9IKCgpQ=")]
[assembly: GoPositionMap("internal/syscall/unix/getrandom.go", "getrandom.cs", "AA0iAAwQkoKCgpSUgpSogoKUlA==")]
[assembly: GoPositionMap("internal/syscall/unix/kernel_version_ge.go", "kernel_version_ge.cs", "AAcSopQ=")]
[assembly: GoPositionMap("internal/syscall/unix/kernel_version_linux.go", "kernel_version_linux.cs", "AAkc4oKCpqiCgriCgoKUuA==")]
[assembly: GoPositionMap("internal/syscall/unix/net.go", "net.cs", "AAsguLi4uLi4uA==")]
[assembly: GoPositionMap("internal/syscall/unix/nonblocking_unix.go", "nonblocking_unix.cs", "AAoWgoKClKaC")]
[assembly: GoPositionMap("internal/syscall/unix/pidfd_linux.go", "pidfd_linux.cs", "AAkSgoKClKaCgoKU")]
[assembly: GoPositionMap("internal/syscall/unix/tcsetpgrp_linux.go", "tcsetpgrp_linux.cs", "AAoewqKClA==")]
[assembly: GoPositionMap("internal/syscall/unix/utimes.go", "utimes.cs", "AAse")]
[assembly: GoPositionMap("internal/syscall/unix/waitid_linux.go", "waitid_linux.cs", "AA0igsKClA==")]
// </GoSourcePositionMaps>

namespace go.@internal.syscall;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("unix")]
public static partial class unix_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct siErrnoCode {}
    public partial struct GetRandomFlag {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸstrconv() => builtin.initPackage(typeof(go.@internal.strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸsyscall() => builtin.initPackage(typeof(syscall_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(unix_package.SiginfoChild)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSiginfoChild;
// </MethodHolders>
