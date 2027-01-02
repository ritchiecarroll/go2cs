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
[assembly: GoDynamicTypeLift("7374727563747b6120696e7433323b206220696e7433327d", "st_in")]
[assembly: GoDynamicTypeLift("7374727563747b7320737472696e673b206d752073796e632e4d757465787d", "mu_m")]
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

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(eface))]
[assembly: GoFieldAccess(typeof(grid))]
[assembly: GoFieldAccess(typeof(mu))]
[assembly: GoFieldAccess(typeof(own))]
[assembly: GoFieldAccess(typeof(rec))]
[assembly: GoFieldAccess(typeof(small))]
[assembly: GoFieldAccess(typeof(st))]
[assembly: GoFieldAccess(typeof(table))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("alive.go", "alive.cs", "AAsaloCQtoCQtIKClKiCgoKCgoKmgoKCgqaCgrKCkpKSkpKCkpKSkoKCgoKC", "16-16:1;19-19:1;49-49:1;50-50:2;51-51:3;52-52:4;53-53:5;54-54:6;55-55:7;56-56:8;57-57:9;58-58:10")]
[assembly: GoPositionMap("main.go", "main.cs", "ADBSgoKCgvKCpoKCgoKCgpTKgICkgoCAooCAooKCgoKCpIKCkJLIgoKCkJLIgrKysoKCgoKCgrKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgpSAgICSgoKCgoKCgoKCgoKCgoKCgoKCgoKUgoKCgpCAkraCgoKCooKClJSCgoKCpoKCgoKCgoI=", "66-66:1;66-66:1.1;67-67:2;67-67:2.1;68-74:3;73-73:3.1;75-79:4;77-77:4.1;78-78:4.2;83-87:1;85-85:1.1;86-86:1.2;132-132:1;133-133:2;134-134:3;135-135:4;136-136:5;137-137:6;138-138:7;139-139:8;140-140:9;141-141:10;142-142:11;143-143:12;144-144:13;145-145:14;146-146:15;147-147:16;148-148:17;149-149:18;150-150:19;151-151:20;152-152:21;153-153:22;155-161:23;159-159:23.1;160-160:23.2;167-172:24")]
[assembly: GoPositionMap("moved.go", "moved.cs", "ABMomIKCgqaCgoKCgoKClIKClIKklIKagoKCgoKysrKysrKygoI=", "25-29:1;59-59:1;59-59:2;60-60:3;60-60:4;61-61:5;61-61:6;62-62:7;62-62:8;63-63:9;63-63:10;64-64:11;64-64:12;65-65:13;65-65:14", "", "", "", "23:45,24:9")]
[assembly: GoPositionMap("places.go", "places.cs", "ABgyoKKCgoKmgpaCgpKSkpKSkpKSkpKSkpIAChSCgrjKgoKCgoKCgoKCgoKCgqKCgqKCgpSCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgg==", "27-31:1;38-38:1;39-39:2;40-40:3;41-41:4;42-42:5;43-43:6;44-44:7;45-45:8;46-46:9;47-47:10;48-48:11;49-49:12;50-50:13;51-51:14", "", "", "", "32:39,33:9")]
// </GoSourcePositionMaps>

namespace go;

[GoPackage("main")]
[GoTestMatchingConsoleOutput]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct eface {}
    internal partial struct entry {}
    internal partial struct faceWords {}
    [GoBoxViews] [GoValueClone("rows", "b")] internal partial struct grid {}
    [GoBoxViews] internal partial struct mu {}
    [GoBoxViews] internal partial struct mu_m {}
    [GoBoxViews] [GoValueClone("s")] internal partial struct own {}
    [GoBoxViews] internal partial struct rec {}
    internal partial struct row {}
    [GoBoxViews] internal partial struct sliceHeader {}
    [GoBoxViews] internal partial struct small {}
    [GoBoxViews] [GoValueClone("arr")] internal partial struct st {}
    [GoBoxViews] internal partial struct st_in {}
    internal partial struct stringHeader {}
    [GoBoxViews] [GoValueClone("rows", "text")] internal partial struct table {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunique() => builtin.initPackage(typeof(unique_package));
    [GoInit] internal static void initᴛᴛimportꓸweak() => builtin.initPackage(typeof(weak_package));
    // </ImportInitializers>
}
