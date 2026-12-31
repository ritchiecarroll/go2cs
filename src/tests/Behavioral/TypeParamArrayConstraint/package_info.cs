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
[assembly: GoDynamicTypeLift("7374727563747b41205b325d696e747d", "exactArms_type")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e743b205920696e747d", "exactArms_typeᴛ1")]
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
[assembly: GoFieldAccess(typeof(@out))]
[assembly: GoFieldAccess(typeof(localExact_state<>))]
[assembly: GoFieldAccess(typeof(words<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("asserts.go", "asserts.cs", "AAwSoICk0JCkooCSgpaipKS0pKSklKaggKSggKSggKSggKSggKSwgMSygpS4ooKUgoKCgoKCgoLKgoKCkpI=", "14-14:1", "", "", "", "34:51,35:9")]
[assembly: GoPositionMap("exact.go", "exact.cs", "AB4soICkoICkoIAACxCQAA8OooqCgoKCgoIACRCQlKCApLCAgICAAAwEgoKCkpCikKKCgoKSgoKCgoKCgpKCkoKCgoKCgoKCkoKCgoKCgg==", "71-71:1;72-72:2")]
[assembly: GoPositionMap("main.go", "main.cs", "xoKCgoKC")]
[assembly: GoPositionMap("methods.go", "methods.cs", "ABEWoICk0JCkkJSggICkoICkoICApJCUwqSkgpSmsoKCAAoCgICSgpCSgoKCgoKCgqawgKSglIKCgpKS", "40-40:1;42-42:2")]
[assembly: GoPositionMap("structs.go", "structs.cs", "AA8YoICk0KSQlJCUkNSihOaggKSChOKCgoKC")]
[assembly: GoPositionMap("tilde.go", "tilde.cs", "ABMYgoKCpoIAHSiwgKTgpKCUoJSwgKSggICksICkoJSwgICksICkkJSQlKCApJCUkJSQlJCUoICkkJSQ5KKK5qCApJCUoJSggICksIDEkJSggICkkJTApKCApJDcooKCgoKCgoKCpKSCuIKEgICSgoKAgJKCgoKCgoKCgoKCgoKCgICSgICSgoKCgoKCgoKAgJKCgoKCgoKAgJKCgoKCgICAkoKCpoKEgICSgoKAgJKCgoKCgoKCgoKCgoKCgICSgICSgoKCgoKCgoKAgJKCgoKCgoKAgJKCgoKCgICA", "13-17:1;134-134:1;135-135:2;136-136:3;137-137:4;138-138:5;139-139:6;140-140:7;141-141:8;142-142:9;143-143:10;144-144:11;145-145:12;146-146:13;147-147:14;148-148:15;149-149:16;150-150:17;151-151:18;152-152:19;153-153:20;154-154:21;155-155:22;156-156:23;157-157:24;158-158:25;159-159:26;160-160:27;161-161:28;162-162:29;163-163:30;164-164:31;165-165:32;166-166:33;167-167:34;168-168:35;169-169:36;170-170:37;171-171:38;172-172:39;173-173:40;174-174:41;182-182:1;183-183:2;184-184:3;185-185:4;186-186:5;187-187:6;188-188:7;189-189:8;190-190:9;191-191:10;192-192:11;193-193:12;194-194:13;195-195:14;196-196:15;197-197:16;198-198:17;199-199:18;200-200:19;201-201:20;202-202:21;203-203:22;204-204:23;205-205:24;206-206:25;207-207:26;208-208:27;209-209:28;210-210:29;211-211:30;212-212:31;213-213:32;214-214:33;215-215:34;216-216:35;217-217:36;218-218:37;219-219:38;220-220:39;221-221:40;222-222:41", "", "", "", "21:39,22:9")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial interface four<ΔT> {}
    internal partial interface holder<ΔT> {}
    internal partial interface mixedHolder<ΔT> {}
    internal partial interface plain<ΔT> {}
    [GoBoxViews] [GoValueClone("w", "k")] internal partial struct @out {}
    internal partial struct addr {}
    [GoValueClone("V")] internal partial struct anon_s<T> {}
    [GoValueClone("v")] internal partial struct asker<T> {}
    [GoLocalName("loc")] [GoValueClone("v")] internal partial struct boxLocal_loc<T> {}
    [GoValueClone("v")] internal partial struct boxOf<T> {}
    [GoValueClone("V")] internal partial struct boxUnnamed_s<T> {}
    [GoValueClone("v")] internal partial struct cell<T> {}
    [GoValueClone("c", "a")] internal partial struct deep<T> {}
    [GoValueClone("cell")] internal partial struct emb<T> {}
    [GoValueClone("A")] internal partial struct exactArms_type {}
    internal partial struct exactArms_typeᴛ1 {}
    [GoValueClone("g")] internal partial struct grid<T> {}
    [GoLocalName("state")] [GoValueClone("cur", "old", "inner")] internal partial struct localExact_state<T> {}
    [GoValueClone("v")] internal partial struct localExact_state_inner<T> {}
    [GoLocalName("loc")] [GoValueClone("v")] internal partial struct local_loc<T> {}
    [GoValueClone("A")] internal partial struct namedRec {}
    [GoValueClone("a", "b")] internal partial struct pair<A, B> {}
    internal partial struct square {}
    [GoValueClone("v")] internal partial struct store<T> {}
    [GoBoxViews] [GoValueClone("@class", "@in", "@params")] internal partial struct words<T> {}
    public partial interface Nested<ΔT> {}
    public partial interface Quad<ΔT> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo2csꓸTypeParamArrayConstraintꓸkeylib() => builtin.initPackage(typeof(TypeParamArrayConstraint.keylib_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.asker<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛasker;
[GoMethodHost(typeof(main_package.cell<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛcell;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛasker {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (T, bool) @as<T>(this asker<T> c, any x) where T : /* interface{~[4]byte} */ IArray<byte>, new() => main_package.as⁔<T>(c, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (T v, bool ok) assigned<T>(this asker<T> c, any x) where T : /* interface{~[4]byte} */ IArray<byte>, new() => main_package.assigned⁔<T>(c, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (T r, any err) must<T>(this asker<T> c, any x) where T : /* interface{~[4]byte} */ IArray<byte>, new() => main_package.must⁔<T>(c, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string sw<T>(this asker<T> c, any x) where T : /* interface{~[4]byte} */ IArray<byte>, new() => main_package.sw⁔<T>(c, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, bool) slices<T>(this asker<T> c, any x) where T : /* interface{~[4]byte} */ IArray<byte>, new() => main_package.slices⁔<T>(c, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (/*[2]*/ array<T>, bool) twos<T>(this asker<T> c, any x) where T : /* interface{~[4]byte} */ IArray<byte>, new() => main_package.twos⁔<T>(c, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool maps<T>(this asker<T> c, any x) where T : /* interface{~[4]byte} */ IArray<byte>, new() => main_package.maps⁔<T>(c, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool chans<T>(this asker<T> c, any x) where T : /* interface{~[4]byte} */ IArray<byte>, new() => main_package.chans⁔<T>(c, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool ptrs<T>(this asker<T> c, any x) where T : /* interface{~[4]byte} */ IArray<byte>, new() => main_package.ptrs⁔<T>(c, x);
}
partial class mainᴛcell {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T reset<T>(this ref cell<T> c) where T : /* Quad */ IArray<byte>, new() => main_package.reset⁔<T>(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T get<T>(this cell<T> c) where T : /* Quad */ IArray<byte>, new() => main_package.get⁔<T>(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T /*v*/ named<T>(this ref cell<T> c) where T : /* Quad */ IArray<byte>, new() => main_package.named⁔<T>(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T missed<T>(this ref cell<T> c) where T : /* Quad */ IArray<byte>, new() => main_package.missed⁔<T>(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T lit<T>(this ref cell<T> c) where T : /* Quad */ IArray<byte>, new() => main_package.lit⁔<T>(ref c);
}
// </MethodForwarders>
