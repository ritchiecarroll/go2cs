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
[assembly: GoDynamicTypeLift("696e746572666163657b73756d282920696e747d", "inline_T")]
[assembly: GoInlineConstraintLift("Describe", 1, "Describe_PT")]
[assembly: GoInlineConstraintLift("FromStrings", 1, "inlineSet_PT")]
[assembly: GoInlineConstraintLift("InlineForward", 1, "inlineSet_PT")]
[assembly: GoInlineConstraintLift("Tagged", 1, "inlineSet_PT")]
[assembly: GoInlineConstraintLift("ViaInlineAlias", 1, "inlineSet_PT")]
[assembly: GoInlineConstraintLift("inline", 0, "inline_T")]
[assembly: GoInlineConstraintLift("inline", 1, "inline_P")]
[assembly: GoInlineConstraintLift("inlineSet", 1, "inlineSet_PT")]
[assembly: GoInlineConstraintLift("only", 0, "inline_T")]
[assembly: GoInlineConstraintLift("sumOf", 0, "inline_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Count, Resetter>(Pointer = true)]
[assembly: GoImplement<level, counter<level>>]
[assembly: GoImplement<level, inline_T>]
[assembly: GoImplement<level, named>]
[assembly: GoImplement<tally, counter<tally>>]
[assembly: GoImplement<tally, inline_T>]
[assembly: GoImplement<tally, named>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Tagged<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("forwards.go", "forwards.cs", "AAwQuKa4goKqsoKC6oCAgKIADhrSgqbSgoKmgoKC")]
[assembly: GoPositionMap("helpers.go", "helpers.cs", "AAoWggAIErKCguyClLKmoJaygoKCqLKSgoKCgoKCqLKClIKmsoKUgoIAChiygqa4poKCgoKCgoKSkqKCgg==", "73-73:1", "", "", "41:21")]
[assembly: GoPositionMap("ifaces.go", "ifaces.cs", "AAoY/pSygoKUgoKCgoKClJSCgoKC", "", "", "", "25:23")]
[assembly: GoPositionMap("main.go", "main.cs", "AAwa2Ja4goKClAAIErKCguyUAAgS0oKCgpQADRaU0oIACQyygoKolrKClIKmgoKCgoKCgoKCgoKCgoKCgoKC")]
[assembly: GoPositionMap("onward.go", "onward.cs", "ABcogICigpKAgMiCgpKAgKTCgoKUpOCApuKCppCC4oKk4KTCgoKm0oKUggALEMKCggAMBuiUkJaQktCi8gAIDJCC4oKmgpKSgpKSgoKCgoKCgg==")]
[assembly: GoPositionMap("shapes.go", "shapes.cs", "AAgYsoKCqLKCgoKCqNKCgoKCgoKqsoKCkJKCqrKCgoKooJSygoKCgoKUgpQACQyygpSCqKCW0oKWsoKCgoKCgoKC7IIACQS6goKCzoCAAAgSkJSQlIKikpKCgoKCgoKCgoKCgg==", "43-43:1;98-101:1", "", "", "119:23")]
[assembly: GoPositionMap("typenames.go", "typenames.cs", "7oKCgoKCgoKCgoKCgoKCqsKCggAsNAAIDoKCgoKCgoKCAAoS+JCUgoKC", "63-63:1")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial interface adder<T> {}
    internal partial interface counter<T> {}
    internal partial interface inline_P<T> {}
    internal partial interface inline_T {}
    internal partial interface named {}
    [GoTypeArgs("T")] [GoValueClone("v")] internal partial struct kept<T, TΔcounter> {}
    internal partial struct level {}
    internal partial struct pod {}
    [GoValueClone("last")] internal partial struct store<T, TΔcounter, PΔadder> {}
    internal partial struct tally {}
    public partial interface Adder<T> {}
    public partial interface Agent {}
    public partial interface AliasSetter<T> {}
    public partial interface Describe_PT<T> {}
    public partial interface IntSetter<T> {}
    public partial interface Keeper<T> {}
    public partial interface ResetPtr<T> {}
    public partial interface Resetter {}
    public partial interface SetGetter<T> {}
    public partial interface Setter<T> {}
    public partial interface Stamper<T> {}
    public partial interface inlineSet_PT<T> {}
    [GoTypeArgs("T", "*T")] public partial struct ArrayOf<T> {}
    [GoTypeArgs("U", "T", "*T")] [GoValueClone("u", "v")] public partial struct Beside<U, T> {}
    [GoTypeArgs("T", "*T")] public partial struct Box<T, PTΔSetter> {}
    public partial struct Cell {}
    [GoTypeArgs("T", "*T")] public partial struct ChanOf<T> {}
    public partial struct Count {}
    [GoTypeArgs("T")] [GoValueClone("v")] public partial struct Funcs<T, TΔAgent> {}
    [GoTypeArgs("T", "*T")] public partial struct Holder<T, PTΔSetter> {}
    public partial struct Label {}
    [GoTypeArgs("T", "*T")] public partial struct MapOf<T> {}
    [GoTypeArgs("T", "*T", "U")] [GoValueClone("v", "u")] public partial struct Mixed<T, U> {}
    public partial struct Named {}
    public partial struct Num {}
    [GoTypeArgs("T", "*T")] public partial struct OverBox<T, PTΔSetter> {}
    [GoTypeArgs("T", "*T")] [GoValueClone("Value")] public partial struct OverTagged<T> {}
    [GoTypeArgs("Δrecord", "*Δrecord")] [GoValueClone("v")] public partial struct Rec<Δrecord> {}
    public partial struct Ref {}
    public partial struct Signal {}
    [GoTypeArgs("T", "*T")] public partial struct SliceOf<T> {}
    public partial struct Stamp {}
    public partial struct Tag {}
    [GoBoxViews] [GoTypeArgs("T", "*T")] [GoValueClone("v")] public partial struct Tagged<T> {}
    public partial struct Tally {}
    [GoTypeArgs("A", "*A", "B", "*B")] [GoValueClone("a", "b")] public partial struct Two<A, B> {}
    [GoTypeArgs("Δunion", "*Δunion")] [GoValueClone("v")] public partial struct Uni<Δunion> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface adderΔshape<TΔself, T> { static abstract nint add(TΔself self, nint p0); }
    internal interface counterΔshape<TΔself, T> { static abstract T plus(TΔself self, nint p0); static abstract nint sum(TΔself self); }
    internal interface inline_PΔshape<TΔself, T> { static abstract nint add(TΔself self, nint p0); }
    internal interface inline_TΔshape<T> { static abstract nint sum(T self); }
    internal interface namedΔshape<T> { static abstract @string name(T self); }
    internal readonly partial struct adderΔshapeOf<TΔself, T> : adderΔshape<TΔself, T> where TΔself : adder<T> { public static nint add(TΔself self, nint p0) => self.add(p0); }
    internal readonly partial struct counterΔshapeOf<TΔself, T> : counterΔshape<TΔself, T> where TΔself : counter<T> { public static T plus(TΔself self, nint p0) => self.plus(p0); public static nint sum(TΔself self) => self.sum(); }
    internal readonly partial struct inline_PΔshapeOf<TΔself, T> : inline_PΔshape<TΔself, T> where TΔself : inline_P<T> { public static nint add(TΔself self, nint p0) => self.add(p0); }
    internal readonly partial struct inline_TΔshapeOf<T> : inline_TΔshape<T> where T : inline_T { public static nint sum(T self) => self.sum(); }
    internal readonly partial struct levelжadderΔshape : adderΔshape<ж<level>, level> { public static nint add(ж<level> self, nint p0) => self.add(p0); }
    internal readonly partial struct levelжinline_PΔshape : inline_PΔshape<ж<level>, level> { public static nint add(ж<level> self, nint p0) => self.add(p0); }
    internal readonly partial struct namedΔshapeOf<T> : namedΔshape<T> where T : named { public static @string name(T self) => self.name(); }
    internal readonly partial struct podжAgentΔshape : AgentΔshape<ж<pod>> { public static @string ID(ж<pod> self) => self.ID(); }
    internal readonly partial struct tallyжadderΔshape : adderΔshape<ж<tally>, tally> { public static nint add(ж<tally> self, nint p0) => self.add(p0); }
    internal readonly partial struct tallyжinline_PΔshape : inline_PΔshape<ж<tally>, tally> { public static nint add(ж<tally> self, nint p0) => self.add(p0); }
    public interface AdderΔshape<TΔself, T> { static abstract void Add(TΔself self, nint p0); static abstract nint Get(TΔself self); }
    public interface AgentΔshape<T> { static abstract @string ID(T self); }
    public interface AliasSetterΔshape<TΔself, T> { static abstract @string Get(TΔself self); static abstract void Set(TΔself self, @string p0); }
    public interface Describe_PTΔshape<TΔself, T> { static abstract void Set(TΔself self, @string p0); static abstract @string String(TΔself self); }
    public interface IntSetterΔshape<TΔself, T> { static abstract void Set(TΔself self, nint p0); }
    public interface KeeperΔshape<TΔself, T> { static abstract T Keep(TΔself self, T p0); }
    public interface ResetPtrΔshape<TΔself, T> : ResetterΔshape<TΔself> {  }
    public interface ResetterΔshape<T> { static abstract void Reset(T self); }
    public interface SetGetterΔshape<TΔself, T> { static abstract @string Get(TΔself self); static abstract void Set(TΔself self, @string p0); }
    public interface SetterΔshape<TΔself, T> { static abstract void Set(TΔself self, @string p0); }
    public interface StamperΔshape<TΔself, T> { static abstract T Keep(TΔself self, T p0); static abstract void Set(TΔself self, @string p0); }
    public interface inlineSet_PTΔshape<TΔself, T> { static abstract void Set(TΔself self, @string p0); }
    public readonly partial struct AdderΔshapeOf<TΔself, T> : AdderΔshape<TΔself, T> where TΔself : Adder<T> { public static void Add(TΔself self, nint p0) => self.Add(p0); public static nint Get(TΔself self) => self.Get(); }
    public readonly partial struct AgentΔshapeOf<T> : AgentΔshape<T> where T : Agent { public static @string ID(T self) => self.ID(); }
    public readonly partial struct AliasSetterΔshapeOf<TΔself, T> : AliasSetterΔshape<TΔself, T> where TΔself : AliasSetter<T> { public static @string Get(TΔself self) => self.Get(); public static void Set(TΔself self, @string p0) => self.Set(p0); }
    public readonly partial struct CellжIntSetterΔshape : IntSetterΔshape<ж<Cell>, Cell> { public static void Set(ж<Cell> self, nint p0) => self.Set(p0); }
    public readonly partial struct CountжAdderΔshape : AdderΔshape<ж<Count>, Count> { public static void Add(ж<Count> self, nint p0) => self.Add(p0); public static nint Get(ж<Count> self) => global::go.GoReflect.ValueMethodRecv(self, "Get").Get(); }
    public readonly partial struct CountжResetPtrΔshape : ResetPtrΔshape<ж<Count>, Count> { public static void Reset(ж<Count> self) => self.Reset(); }
    public readonly partial struct Describe_PTΔshapeOf<TΔself, T> : Describe_PTΔshape<TΔself, T> where TΔself : Describe_PT<T> { public static void Set(TΔself self, @string p0) => self.Set(p0); public static @string String(TΔself self) => self.String(); }
    public readonly partial struct IntSetterΔshapeOf<TΔself, T> : IntSetterΔshape<TΔself, T> where TΔself : IntSetter<T> { public static void Set(TΔself self, nint p0) => self.Set(p0); }
    public readonly partial struct KeeperΔshapeOf<TΔself, T> : KeeperΔshape<TΔself, T> where TΔself : Keeper<T> { public static T Keep(TΔself self, T p0) => self.Keep(p0); }
    public readonly partial struct KeeperΔshapeViaStamper<TΔself, T, W> : KeeperΔshape<TΔself, T> where W : struct, StamperΔshape<TΔself, T> { public static T Keep(TΔself self, T p0) => W.Keep(self, p0); }
    public readonly partial struct LabelжSetterΔshape : SetterΔshape<ж<Label>, Label> { public static void Set(ж<Label> self, @string p0) => self.Set(p0); }
    public readonly partial struct LabelжinlineSet_PTΔshape : inlineSet_PTΔshape<ж<Label>, Label> { public static void Set(ж<Label> self, @string p0) => self.Set(p0); }
    public readonly partial struct NamedжDescribe_PTΔshape : Describe_PTΔshape<ж<Named>, Named> { public static void Set(ж<Named> self, @string p0) => self.Set(p0); public static @string String(ж<Named> self) => self.String(); }
    public readonly partial struct NumжSetterΔshape : SetterΔshape<ж<Num>, Num> { public static void Set(ж<Num> self, @string p0) => self.Set(p0); }
    public readonly partial struct RefжSetterΔshape : SetterΔshape<ж<Ref>, Ref> { public static void Set(ж<Ref> self, @string p0) => self.Set(p0); }
    public readonly partial struct RefжinlineSet_PTΔshape : inlineSet_PTΔshape<ж<Ref>, Ref> { public static void Set(ж<Ref> self, @string p0) => self.Set(p0); }
    public readonly partial struct ResetPtrΔshapeOf<TΔself, T> : ResetPtrΔshape<TΔself, T> where TΔself : ResetPtr<T> { public static void Reset(TΔself self) => self.Reset(); }
    public readonly partial struct ResetterΔshapeOf<T> : ResetterΔshape<T> where T : Resetter { public static void Reset(T self) => self.Reset(); }
    public readonly partial struct SetGetterΔshapeOf<TΔself, T> : SetGetterΔshape<TΔself, T> where TΔself : SetGetter<T> { public static @string Get(TΔself self) => self.Get(); public static void Set(TΔself self, @string p0) => self.Set(p0); }
    public readonly partial struct SetterΔshapeOf<TΔself, T> : SetterΔshape<TΔself, T> where TΔself : Setter<T> { public static void Set(TΔself self, @string p0) => self.Set(p0); }
    public readonly partial struct SetterΔshapeViaSetGetter<TΔself, T, W> : SetterΔshape<TΔself, T> where W : struct, SetGetterΔshape<TΔself, T> { public static void Set(TΔself self, @string p0) => W.Set(self, p0); }
    public readonly partial struct SignalжSetGetterΔshape : SetGetterΔshape<ж<Signal>, Signal> { public static @string Get(ж<Signal> self) => self.Get(); public static void Set(ж<Signal> self, @string p0) => self.Set(p0); }
    public readonly partial struct StamperΔshapeOf<TΔself, T> : StamperΔshape<TΔself, T> where TΔself : Stamper<T> { public static T Keep(TΔself self, T p0) => self.Keep(p0); public static void Set(TΔself self, @string p0) => self.Set(p0); }
    public readonly partial struct StampжStamperΔshape : StamperΔshape<ж<Stamp>, Stamp> { public static Stamp Keep(ж<Stamp> self, Stamp p0) => self.Keep(p0); public static void Set(ж<Stamp> self, @string p0) => self.Set(p0); }
    public readonly partial struct TallyжAliasSetterΔshape : AliasSetterΔshape<ж<Tally>, Tally> { public static @string Get(ж<Tally> self) => self.Get(); public static void Set(ж<Tally> self, @string p0) => self.Set(p0); }
    public readonly partial struct TallyжSetGetterΔshape : SetGetterΔshape<ж<Tally>, Tally> { public static @string Get(ж<Tally> self) => self.Get(); public static void Set(ж<Tally> self, @string p0) => self.Set(p0); }
    public readonly partial struct TallyжSetterΔshape : SetterΔshape<ж<Tally>, Tally> { public static void Set(ж<Tally> self, @string p0) => self.Set(p0); }
    public readonly partial struct TallyжinlineSet_PTΔshape : inlineSet_PTΔshape<ж<Tally>, Tally> { public static void Set(ж<Tally> self, @string p0) => self.Set(p0); }
    public readonly partial struct inlineSet_PTΔshapeOf<TΔself, T> : inlineSet_PTΔshape<TΔself, T> where TΔself : inlineSet_PT<T> { public static void Set(TΔself self, @string p0) => self.Set(p0); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.Tagged<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛTagged;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛTagged {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Size<T>(this Tagged<T> t) /* where PT : inlineSet_PT<T> (erased: PT renders as ж<T>) */ => main_package.Size⁔<T>(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<T> Ptr<T>(this ж<Tagged<T>> Ꮡt) /* where PT : inlineSet_PT<T> (erased: PT renders as ж<T>) */ => main_package.Ptr⁔<T>(Ꮡt);
}
// </MethodForwarders>
