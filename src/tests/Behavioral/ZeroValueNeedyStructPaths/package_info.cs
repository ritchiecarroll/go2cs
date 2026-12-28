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
[assembly: GoImplement<rec, namer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Cache<,>))]
[assembly: GoFieldAccess(typeof(cell<>))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 86, 9, 0)]
[assembly: GoBoundedGoroutine("main.cs", 96, 9, 1)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("constrained.go", "constrained.cs", "AA8coAAQGKCApKCApNCkkJSQlJCUoICkoICApKCAgICkoIDkgoTmgICkgoLSgoKCgg==")]
[assembly: GoPositionMap("main.go", "main.cs", "AA0mgoKmoqaCqoKCkqaCgoKmgoKCpoKUgoKCgpSCgpSCgpSCgpSCgpSCgpSCgoKClIKCkoKUgpSCgpKClIKUgoKClII=", "36-36:1;47-51:1;56-60:1;61-64:2;65-68:3;69-72:4;73-76:5;77-80:6;81-86:7;87-95:8;89-92:8.1;96-104:9;98-101:9.1;105-109:10", "", "", "", "43:39,44:9")]
[assembly: GoPositionMap("typearg.go", "typearg.cs", "ADVwgoKSgICigoKCkoCAooCAooKCgpKAgICAooCAgKSCgoKmgpSAgAALFoKmgoKmgoKmsoKmgoKmgoKCpoKCpoKUgqTIgoKQgKSgoqKgoqKgoqCioKKiorSCoKKQgJKgopKCgpKCgt6CgpCApKCioqCioqCioKKixoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKAgJKAgICSgICSgICSgoKCgoCAkoCAkoKCgICSgoCAkoKCgICSgICSgoKCgoKAgICSgg==", "74-78:1;140-140:1;142-142:2;143-143:3;144-144:4;145-145:5;146-146:6;147-147:7;148-148:8;149-149:9;150-150:10;151-151:11;154-154:12;155-155:13;156-156:14;157-157:15;158-164:16;172-172:1;174-174:2;175-175:3;176-176:4;177-177:5;178-178:6;179-179:7;180-180:8;181-181:9;185-185:1;186-186:2;187-187:3;188-188:4;189-189:5;190-190:6;191-191:7;192-192:8;193-193:9;194-194:10;195-195:11;196-196:12;197-197:13;198-198:14;199-199:15;200-200:16;201-201:17;202-202:18;203-203:19;204-204:20;205-205:21;206-206:22;207-207:23;208-208:24;209-209:25;210-210:26;211-211:27;212-212:28;213-213:29;214-214:30;215-215:31;216-216:32;217-217:33;218-218:34;219-219:35;220-220:36;221-221:37;222-222:38;223-223:39;224-224:40;225-225:41;226-226:42;227-227:43;228-228:44;229-229:45;230-230:46;231-231:47;232-232:48;233-233:49", "", "", "", "97:39,98:9")]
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
    internal partial interface namer {}
    [GoValueClone("v")] internal partial struct cell<T> {}
    [GoValueClone("vals")] internal partial struct counts {}
    [GoValueClone("Box")] internal partial struct embed<T> {}
    [GoValueClone("c")] internal partial struct level<T> {}
    [GoLocalName("loc")] [GoValueClone("v")] internal partial struct localVar_loc<T> {}
    [GoValueClone("Pub", "pri")] internal partial struct mixed<T> {}
    internal partial struct named {}
    [GoValueClone("@in", "arr")] internal partial struct nest<T> {}
    [GoValueClone("b")] internal partial struct outer {}
    internal partial struct plain {}
    [GoValueClone("A")] internal partial struct rec {}
    [GoValueClone("v")] internal partial struct row {}
    internal partial struct rowArray {}
    [GoValueClone("V")] internal partial struct unnamedVar_s<T> {}
    [GoValueClone("Value")] internal partial struct wrap {}
    [GoValueClone("v")] public partial struct Box<T> {}
    public partial struct Cache<K, V> {}
    [GoValueClone("k", "v")] public partial struct Pair<K, V> {}
    [GoValueClone("id")] public partial struct S {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
