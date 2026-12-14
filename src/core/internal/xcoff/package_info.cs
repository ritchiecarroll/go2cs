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
using dwarf = go.debug.dwarf_package;
// </ImportedTypeAliases>

using go;
using static go.@internal.xcoff_package;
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
[assembly: GoImplement<Section, io_package.ReaderAt>(Promoted = true)]
[assembly: GoImplement<nobitsSectionReader, io_package.ReaderAt>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.Closer>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.ReaderAt>(Pointer = true)]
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

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Archive))]
[assembly: GoFieldAccess(typeof(AuxCSect32))]
[assembly: GoFieldAccess(typeof(AuxCSect64))]
[assembly: GoFieldAccess(typeof(AuxFcn32))]
[assembly: GoFieldAccess(typeof(AuxFcn64))]
[assembly: GoFieldAccess(typeof(File))]
[assembly: GoFieldAccess(typeof(FileHeader32))]
[assembly: GoFieldAccess(typeof(FileHeader64))]
[assembly: GoFieldAccess(typeof(LoaderHeader32))]
[assembly: GoFieldAccess(typeof(LoaderHeader64))]
[assembly: GoFieldAccess(typeof(LoaderSymbol32))]
[assembly: GoFieldAccess(typeof(LoaderSymbol64))]
[assembly: GoFieldAccess(typeof(Member))]
[assembly: GoFieldAccess(typeof(Reloc32))]
[assembly: GoFieldAccess(typeof(Reloc64))]
[assembly: GoFieldAccess(typeof(Section))]
[assembly: GoFieldAccess(typeof(SectionHeader32))]
[assembly: GoFieldAccess(typeof(SectionHeader64))]
[assembly: GoFieldAccess(typeof(SymEnt32))]
[assembly: GoFieldAccess(typeof(SymEnt64))]
[assembly: GoFieldAccess(typeof(Symbol))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("internal/xcoff/ar.go", "ar.cs", "AEuYAaKCgpSCgoKUgqyygoKClKiShpaSgqaCpLSkpoKClIKmgoKmlKaCgrjKgqaCgqaClIKClKaCgpSCgpSUgoKCgrqSgpSCpoKUgpSCgrqssoKCpg==", "104-106:1")]
[assembly: GoPositionMap("internal/xcoff/file.go", "file.cs", "AFmyAZKCgpSCgoKUgqyygoKClK7CgoKmqqKCgqaqooKUqJKClKiShJKAgqSCpoKmgIKkgoKCgoKUgoCCpIKCgoK0goCCpIKCgoK2griCgIKmkoCCpIKCgpS4gIKkgoKUgoKCgpSCgIKkgoKCgoKCtIKAgqSCgoKCgoKkgoKUgoKotoCCpIKCgoKClIKAgqSCgoKCgoKClIKCgtiCgIKkgoKCgoKCgraCpoKmgpSClKbcgpSCgIKktIKAgqTagoKmgoKUgoCCpIKCtIKAgqSCgqSCgoKAguyCgpSClIKClIKAgqSCgpSCgIKkgoKClIKUgsiCgIKkgoKCgoKUgsi4AAkKgqiSgoKClKiSgoKCgoKCgoKUpqamiLKCgoKCgoKUuIKq1ICCpIKCgpSCgIKkgoK0goCCpIKCyICCpIKAgraUgoKCgoKCgoKCgoKCgpSUpq7CgoKmgpSCgoKClIKClIKCgrSCgpSCgoLIgpSCgriCgriClIKCgoKClIKClIKUgoKUgoKCprSCgpSClIKClKSCgoKUpqyygoKUgg==")]
// </GoSourcePositionMaps>

namespace go.@internal;

using static go.@internal.xcoff_package;
using dwarf = go.debug.dwarf_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("xcoff")]
public static partial class xcoff_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("Flmagic", "Flmemoff", "Flgstoff", "Flgst64off", "Flfstmoff", "Fllstmoff", "Flfreeoff")] internal partial struct bigarFileHeader {}
    [GoValueClone("Arsize", "Arnxtmem", "Arprvmem", "Ardate", "Aruid", "Argid", "Armode", "Arnamlen")] internal partial struct bigarMemberHeader {}
    internal partial struct nobitsSectionReader {}
    [GoBoxViews] public partial struct Archive {}
    public partial struct ArchiveHeader {}
    [GoBoxViews] public partial struct AuxCSect32 {}
    [GoBoxViews] public partial struct AuxCSect64 {}
    [GoBoxViews] public partial struct AuxFcn32 {}
    [GoBoxViews] public partial struct AuxFcn64 {}
    [GoValueClone("Xfname")] public partial struct AuxFile64 {}
    public partial struct AuxSect64 {}
    public partial struct AuxiliaryCSect {}
    public partial struct AuxiliaryFcn {}
    [GoBoxViews] public partial struct File {}
    public partial struct FileHeader {}
    [GoBoxViews] public partial struct FileHeader32 {}
    [GoBoxViews] public partial struct FileHeader64 {}
    public partial struct ImportedSymbol {}
    [GoBoxViews] public partial struct LoaderHeader32 {}
    [GoBoxViews] public partial struct LoaderHeader64 {}
    [GoBoxViews] [GoValueClone("Lname")] public partial struct LoaderSymbol32 {}
    [GoBoxViews] public partial struct LoaderSymbol64 {}
    [GoBoxViews] public partial struct Member {}
    public partial struct MemberHeader {}
    public partial struct Reloc {}
    [GoBoxViews] public partial struct Reloc32 {}
    [GoBoxViews] public partial struct Reloc64 {}
    [GoBoxViews] public partial struct Section {}
    public partial struct SectionHeader {}
    [GoBoxViews] [GoValueClone("Sname")] public partial struct SectionHeader32 {}
    [GoBoxViews] [GoValueClone("Sname")] public partial struct SectionHeader64 {}
    [GoBoxViews] [GoValueClone("Nname")] public partial struct SymEnt32 {}
    [GoBoxViews] public partial struct SymEnt64 {}
    [GoBoxViews] public partial struct Symbol {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸdebugꓸdwarf() => builtin.initPackage(typeof(debug.dwarf_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸsaferio() => builtin.initPackage(typeof(go.@internal.saferio_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(go.strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(xcoff_package.Archive)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xcoffᴛArchive;
[GoMethodHost(typeof(xcoff_package.File)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xcoffᴛFile;
[GoMethodHost(typeof(xcoff_package.Section)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xcoffᴛSection;
[GoMethodHost(typeof(xcoff_package.nobitsSectionReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class xcoffᴛnobitsSectionReader;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class xcoffᴛArchive {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Close(this ref Archive a) => xcoff_package.Close⁔(ref a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<File>, error) GetFile(this ref Archive arch, @string name) => xcoff_package.GetFile⁔(ref arch, name);
}
partial class xcoffᴛFile {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Close(this ref File f) => xcoff_package.Close⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Section> Section(this ref File f, @string name) => xcoff_package.Section⁔(ref f, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Section> SectionByType(this ref File f, uint32 typ) => xcoff_package.SectionByType⁔(ref f, typ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> CSect(this ref File f, @string name) => xcoff_package.CSect⁔(ref f, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<dwarf.Data>, error) DWARF(this ref File f) => xcoff_package.DWARF⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<@string>, error) readImportIDs(this ref File f, ж<Section> Ꮡs) => xcoff_package.readImportIDs⁔(ref f, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<ImportedSymbol>, error) ImportedSymbols(this ref File f) => xcoff_package.ImportedSymbols⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) ImportedLibraries(this ref File f) => xcoff_package.ImportedLibraries⁔(ref f);
}
partial class xcoffᴛSection {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) Data(this ref Section s) => xcoff_package.Data⁔(ref s);
}
partial class xcoffᴛnobitsSectionReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) ReadAt(this ref nobitsSectionReader _, slice<byte> p, int64 off) => xcoff_package.ReadAt⁔(ref _, p, off);
}
// </MethodForwarders>
