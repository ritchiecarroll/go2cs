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
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 187, 9, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAsSlIKCgqaC6qKCgoKmooKCpqKCkoKmlqKAkoKCpoKClJaCgoKmooKCgoKCAAkMgoKCgoKUgoKCgpSCgoKClIKCgoCSgoKCgoKUgoKCgoKUgqKCgpSCkoKClIKCgoKClIKCgoKClIKCgoKCgoKUgoKCgoKUgoKCgoKCgoKUgoKUgoKCkJKCgoKCgoKUgoKCgoKClIKCgoKClIKSgoKUgrKCgJKCgoKUgoKCgpSklIKClIKCgoKCgoKmgoKCgpSCgoKClIKClIKCgoKClICSgJKAkoKCgoKUgJKCgpQ=", "12-16:1;25-25:1;32-32:1;38-42:1;47-47:1;48-52:2;62-62:1;69-69:1;79-84:1;82-82:1.1;85-90:2;88-88:2.1;91-96:3;94-94:3.1;97-107:4;100-100:4.1;108-114:5;111-111:5.1;115-120:6;118-118:6.1;121-126:7;124-124:7.1;127-133:8;130-130:8.1;134-140:9;137-137:9.1;141-149:10;144-144:10.1;150-156:11;152-152:11.1;157-170:12;162-167:12.1;171-175:13;174-174:13.1;176-182:14;179-179:14.1;179-179:14.1.1;183-190:15;186-186:15.1;191-197:16;194-194:16.1;198-203:17;201-201:17.1;204-212:18;207-207:18.1;213-226:19;216-222:19.1;227-236:20;231-231:20.1;237-242:21;240-240:21.1;243-248:22;246-246:22.1;249-252:23;253-259:24;256-256:24.1;260-260:25;261-261:26;262-262:27;263-268:28;269-269:29;270-273:30", "", "", "", "15:39,16:9,50:41,51:9,63:44,64:9,200:47,201:13")]
[assembly: GoPositionMap("more.go", "more.cs", "AAgQlJSCgJKClqKCgoKUgqaCgoKQkoLugoKCgoKmgoKCgoKAkoKUgoKCgoKQkoKCgoKClIKCgpKippSCgoKCgqKktpSCkoKUlIKCgrSCgoKClIKCgoKUgoKCgpSCgoKCgoKUlJSCgoKClIKCgJKAkoKC", "13-13:1;19-19:1;31-31:1;43-43:1;49-56:1;53-53:1.1;57-69:2;62-62:2.1;70-79:3;73-77:3.1;80-92:4;85-90:4.1;93-99:5;94-97:5.1;96-96:5.1.1;100-104:6;105-110:7;108-108:7.1;111-116:8;114-114:8.1;117-122:9;120-120:9.1;123-134:10;126-132:10.1;135-140:11;141-147:12;143-143:12.1;144-144:12.2", "", "", "", "14:45,15:9,36:61,37:9,168:47,169:13")]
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
    [GoBoxViews] internal partial struct main_s {}
    internal partial struct node {}
    internal partial struct ptr {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
