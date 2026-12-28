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
[assembly: GoDynamicTypeLift("696e746572666163657b4d757374507265666978282920737472696e673b20676f3263732f50726f6d6f7465644e696c456d6265646465642e6b696e6465723b20676f3263732f50726f6d6f7465644e696c456d6265646465642e656e61626c65727d", "init_b")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<one, kinder>(Pointer = true)]
[assembly: GoImplement<one, kinder>]
[assembly: GoImplement<pair, init_b>]
[assembly: GoImplement<pair, kinder>(Pointer = true)]
[assembly: GoImplement<service, enabler>(Pointer = true)]
[assembly: GoImplement<tree, quieter>]
[assembly: GoImplement<tree, selfer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(below))]
[assembly: GoFieldAccess(typeof(branch))]
[assembly: GoFieldAccess(typeof(gen<>))]
[assembly: GoFieldAccess(typeof(outer))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 345, 9, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("binds.go", "binds.cs", "AA8ggpKAgKKCABckgICkopKCggAKDpSigqaCgJKClIKSgICigqKSlJKAgLaClIKCgoKCgoKUkLCAkpCAgJKQgLCAkpCwkpDwgKKQkpCikNCAopCAgJKQgICSkICAkpCAgJKQgICSkICAkpCAgJKQgICSkoCytpCSkoKmkJKQkpCwgJKQkpCAgJKQopCSkJKQkICSkJKAkoCQgJKAkpCAgIKQgJKQkICCgICigICQgJKAgJKAgLCAkoCAoICCgICgkoCggIKAsoDCkICggICCgJKAgLCAkoCAsICSkJCAppCgkpCgpoKygoKCsoKCgoKClIKCooKCgoKCgoKSgoKCgpKCgoI=", "59-59:1;87-87:1;88-88:2;89-89:3;90-90:4;91-91:5;92-92:6;93-93:7;94-94:8;95-95:9;96-96:10;97-97:11;98-98:12;99-99:13;100-100:14;101-101:15;102-102:16;103-107:17;108-108:18;109-113:19;114-114:20;115-115:21;116-116:22;117-117:23;118-118:24;119-119:25;120-120:26;121-121:27;122-122:28;123-123:29;124-124:30;125-125:31;126-126:32;127-127:33;128-128:34;129-129:35;130-130:36;131-131:37;132-132:38;133-133:39;134-134:40;135-135:41;136-136:42;137-137:43;138-138:44;139-139:45;140-140:46;141-141:47;142-142:48;143-143:49;146-146:50;147-147:51", "119=main.part.v", "", "", "82:40,83:9")]
[assembly: GoPositionMap("main.go", "main.cs", "AA8gkqCigoKCggAJDIIAKSaCgoKmgsSCgoCAkoKAgICSgICAkoKAgICSgoCAgJKCgoKCgoKCgoCApICAkoCAkoKAgJCSgoKAgJCkgoCAkoKCgoCAkoKUAA4SgoCAkoCAkoCAkoCAkoCAkoKKuJKgpIKCgoKCAAcQgoKCADY+lIKCgoKCgoKCgoKCgoKCgoKAgJKAgJKAgJKAgJKAgJKCgJCSgICAkoCAkoKCgJCSkpCQkpKQkJKQkJKSkJCSkpKSkpCQpoKCgJCSgICSgICQ", "49-53:1;58-58:1;59-59:2;60-60:3;61-61:4;62-62:5;63-63:6;64-64:7;65-65:8;66-66:9;67-67:10;68-68:11;69-69:12;70-70:13;71-71:14;72-72:15;73-73:16;74-74:17;75-75:18;77-77:19;78-78:20;79-79:21;80-80:22;81-81:23;82-82:24;83-83:25;85-85:26;86-86:27;87-87:28;88-88:29;89-89:30;90-90:31;91-91:32;92-92:33;104-104:1;105-105:2;106-106:3;107-107:4;108-108:5;109-116:6;123-123:1;124-124:2;125-128:3;179-179:1;180-180:2;181-181:3;182-182:4;183-183:5;184-184:6;185-185:7;186-186:8;187-187:9;188-188:10;189-189:11;190-190:12;191-191:13;192-192:14;193-193:15;194-194:16;195-195:17;196-196:18;197-197:19;198-198:20;199-199:21;200-200:22;201-201:23;202-202:24;203-203:25;204-204:26;205-205:27;206-206:28;207-207:29;208-208:30;209-209:31;210-210:32;214-214:33;215-215:34;216-216:35;217-217:36", "", "", "340:21,341:21,345:19,368:21,408:21", "82:39,83:9")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;
using ꓸꓸꓸnint = variadic<nint>;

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
    internal partial interface enabler {}
    internal partial interface init_b {}
    internal partial interface kinder {}
    internal partial interface quieter {}
    internal partial interface selfer {}
    [GoBoxViews] internal partial struct atStart {}
    [GoBoxViews] internal partial struct below {}
    [GoValueClone("v")] internal partial struct box<T> {}
    [GoBoxViews] internal partial struct branch {}
    internal partial struct deep {}
    internal partial struct forest {}
    internal partial struct garden<T> {}
    [GoBoxViews] [GoValueClone("t")] internal partial struct gen<T> {}
    internal partial struct generic {}
    internal partial struct grove {}
    internal partial struct hold {}
    [GoBoxViews] internal partial struct inner {}
    internal partial struct leaf {}
    internal partial struct node {}
    internal partial struct one {}
    [GoBoxViews] internal partial struct outer {}
    internal partial struct pair {}
    internal partial struct park {}
    internal partial struct part {}
    [GoBoxViews] [GoValueClone("pad")] internal partial struct plant<T> {}
    internal partial struct service {}
    internal partial struct three {}
    [GoBoxViews] internal partial struct tree {}
    internal partial struct treeAtStart {}
    internal partial struct two {}
    internal partial struct viaBase {}
    internal partial struct viaLib {}
    internal partial struct viaPtr {}
    internal partial struct viaTwo {}
    internal partial struct viaWrap {}
    [GoBoxViews] internal partial struct wraps {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸPromotedNilEmbeddedꓸlib() => builtin.initPackage(typeof(PromotedNilEmbedded.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.box<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛbox;
[GoMethodHost(typeof(main_package.node)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛnode;
[GoMethodHost(typeof(main_package.service)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛservice;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛbox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string tag<T>(this ref box<T> b) => main_package.tag⁔<T>(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T get<T>(this ref box<T> b) => main_package.get⁔<T>(ref b);
}
partial class mainᴛnode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string kind(this ref node n) => main_package.kind⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint sum(this ref node n, params ꓸꓸꓸnint aʗp) => main_package.sum⁔(ref n, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, @string) pair(this ref node n) => main_package.pair⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void nop(this ref node n) => main_package.nop⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string label(this ref node n) => main_package.label⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void set(this ref node n, @string s) => main_package.set⁔(ref n, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string byValue(this node n) => main_package.byValue⁔(n);
}
partial class mainᴛservice {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool through(this ref service s) => main_package.through⁔(ref s);
}
// </MethodForwarders>
