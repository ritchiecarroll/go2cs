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
using pb = go.github.com.google.go_cmp.cmp.@internal.testprotos_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.google.go_cmp.cmp.@internal.teststructs_package;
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
[assembly: GoDynamicTypeLift("7374727563747b4120696e747d", "Equal_y")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<FakeMutex, sync_package.Locker>(Promoted = true)]
[assembly: GoImplement<MockTable, Table>(Pointer = true)]
[assembly: GoImplement<StructC, InterfaceA>(Pointer = true)]
[assembly: GoImplement<StructC, InterfaceA>]
[assembly: GoImplement<StructC1, InterfaceA>]
[assembly: GoImplement<StructC2, InterfaceA>]
[assembly: GoImplement<StructD, InterfaceA>(Pointer = true)]
[assembly: GoImplement<StructD1, InterfaceA>(Pointer = true)]
[assembly: GoImplement<StructD2, InterfaceA>(Pointer = true)]
[assembly: GoImplement<StructD2, InterfaceA>]
[assembly: GoImplement<StructE, InterfaceA>(Pointer = true)]
[assembly: GoImplement<StructE, InterfaceA>]
[assembly: GoImplement<StructE1, InterfaceA>]
[assembly: GoImplement<StructE2, InterfaceA>]
[assembly: GoImplement<StructF, InterfaceA>(Pointer = true)]
[assembly: GoImplement<StructF1, InterfaceA>(Pointer = true)]
[assembly: GoImplement<StructF2, InterfaceA>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("github.com/google/go-cmp/cmp")]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(ParentStructA))]
[assembly: GoFieldAccess(typeof(ParentStructC))]
[assembly: GoFieldAccess(typeof(ParentStructE))]
[assembly: GoFieldAccess(typeof(ParentStructF))]
[assembly: GoFieldAccess(typeof(ParentStructJ))]
[assembly: GoFieldAccess(typeof(StructB1))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/internal/teststructs/project1.go", "project1.cs", "AIoBjgSCgoKC")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/internal/teststructs/project2.go", "project2.cs", "AByCAYKmgoKU")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/internal/teststructs/project3.go", "project3.cs", "ACB8goKCggALGIKCgoI=")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/internal/teststructs/project4.go", "project4.cs", "ABWIAYKCgoKUgoKCggASJoKCgoKCgoKCgoKCgoKUgoKCgoKCgoKCgoKCggAIEoKCgpSCgoI=")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/internal/teststructs/structs.go", "structs.cs", "AG6eAYKCgoKCgoKCgoKUwoKClAAIDIKCgoKClIKCgoKClIKCgoKClIKCgoKCAEBWgpSClIKUgriCgoKCgoKCgoKCgoI=")]
// </GoSourcePositionMaps>

namespace go.github.com.google.go_cmp.cmp.@internal;

using static go.github.com.google.go_cmp.cmp.@internal.teststructs_package;
using pb = go.github.com.google.go_cmp.cmp.@internal.testprotos_package;
using time = go.time_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("teststructs", ImportPath = "github.com/google/go-cmp/cmp/internal/teststructs")]
public static partial class teststructs_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface InterfaceA {}
    public partial interface Table {}
    public partial struct AssignB {}
    public partial struct AssignC {}
    public partial struct AssignD {}
    public partial struct Cartel {}
    public partial struct Dirt {}
    public partial struct DiscordState {}
    public partial struct Dish {}
    public partial struct Donkey {}
    public partial struct DonkeyImmutable {}
    public partial struct Dreamer {}
    public partial struct DreamerImmutable {}
    public partial struct Eagle {}
    public partial struct EagleImmutable {}
    public partial struct Equal_y {}
    public partial struct FakeMutex {}
    public partial struct GermBatch {}
    public partial struct Goat {}
    public partial struct GoatImmutable {}
    public partial struct Headquarter {}
    public partial struct LoveRadius {}
    public partial struct MockTable {}
    [GoBoxViews] public partial struct ParentStructA {}
    public partial struct ParentStructB {}
    [GoBoxViews] public partial struct ParentStructC {}
    public partial struct ParentStructD {}
    [GoBoxViews] public partial struct ParentStructE {}
    [GoBoxViews] public partial struct ParentStructF {}
    public partial struct ParentStructG {}
    public partial struct ParentStructH {}
    public partial struct ParentStructI {}
    [GoBoxViews] public partial struct ParentStructJ {}
    public partial struct Poison {}
    public partial struct PublicStruct {}
    public partial struct Slap {}
    public partial struct SlapImmutable {}
    public partial struct StructA {}
    public partial struct StructA1 {}
    public partial struct StructA2 {}
    public partial struct StructB {}
    [GoBoxViews] public partial struct StructB1 {}
    public partial struct StructB2 {}
    public partial struct StructC {}
    public partial struct StructC1 {}
    public partial struct StructC2 {}
    public partial struct StructD {}
    [GoBoxViews] public partial struct StructD1 {}
    public partial struct StructD2 {}
    public partial struct StructE {}
    public partial struct StructE1 {}
    public partial struct StructE2 {}
    public partial struct StructF {}
    public partial struct StructF1 {}
    public partial struct StructF2 {}
    public partial struct StructNo {}
    public partial struct SummerLove {}
    public partial struct SummerLoveSummary {}
    public partial struct Timestamp {}
    public partial struct privateStruct {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(teststructs_package.AssignA)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛAssignA;
[GoMethodHost(typeof(teststructs_package.AssignB)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛAssignB;
[GoMethodHost(typeof(teststructs_package.AssignC)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛAssignC;
[GoMethodHost(typeof(teststructs_package.AssignD)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛAssignD;
[GoMethodHost(typeof(teststructs_package.Cartel)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛCartel;
[GoMethodHost(typeof(teststructs_package.Dirt)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛDirt;
[GoMethodHost(typeof(teststructs_package.Dish)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛDish;
[GoMethodHost(typeof(teststructs_package.DonkeyImmutable)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛDonkeyImmutable;
[GoMethodHost(typeof(teststructs_package.DreamerImmutable)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛDreamerImmutable;
[GoMethodHost(typeof(teststructs_package.EagleImmutable)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛEagleImmutable;
[GoMethodHost(typeof(teststructs_package.GoatImmutable)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛGoatImmutable;
[GoMethodHost(typeof(teststructs_package.Headquarter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛHeadquarter;
[GoMethodHost(typeof(teststructs_package.MockTable)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛMockTable;
[GoMethodHost(typeof(teststructs_package.ParentStructA)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛParentStructA;
[GoMethodHost(typeof(teststructs_package.ParentStructC)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛParentStructC;
[GoMethodHost(typeof(teststructs_package.ParentStructD)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛParentStructD;
[GoMethodHost(typeof(teststructs_package.ParentStructE)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛParentStructE;
[GoMethodHost(typeof(teststructs_package.ParentStructF)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛParentStructF;
[GoMethodHost(typeof(teststructs_package.ParentStructG)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛParentStructG;
[GoMethodHost(typeof(teststructs_package.ParentStructI)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛParentStructI;
[GoMethodHost(typeof(teststructs_package.ParentStructJ)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛParentStructJ;
[GoMethodHost(typeof(teststructs_package.Poison)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛPoison;
[GoMethodHost(typeof(teststructs_package.PublicStruct)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛPublicStruct;
[GoMethodHost(typeof(teststructs_package.SlapImmutable)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛSlapImmutable;
[GoMethodHost(typeof(teststructs_package.StructA)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛStructA;
[GoMethodHost(typeof(teststructs_package.StructB)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛStructB;
[GoMethodHost(typeof(teststructs_package.StructC)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛStructC;
[GoMethodHost(typeof(teststructs_package.StructD)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛStructD;
[GoMethodHost(typeof(teststructs_package.StructE)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛStructE;
[GoMethodHost(typeof(teststructs_package.StructF)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛStructF;
[GoMethodHost(typeof(teststructs_package.StructNo)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛStructNo;
[GoMethodHost(typeof(teststructs_package.privateStruct)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class teststructsᴛprivateStruct;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class teststructsᴛAssignA {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this AssignA x, Func<nint> y) => teststructs_package.Equal⁔(x, y);
}
partial class teststructsᴛAssignB {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this AssignB x, Equal_y y) => teststructs_package.Equal⁔(x, y);
}
partial class teststructsᴛAssignC {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this AssignC x, channel<bool> y) => teststructs_package.Equal⁔(x, y);
}
partial class teststructsᴛAssignD {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this AssignD x, /*<-*/channel<bool> y) => teststructs_package.Equal⁔(x, y);
}
partial class teststructsᴛCartel {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Source(this Cartel p) => teststructs_package.Source⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Time CreationDate(this Cartel p) => teststructs_package.CreationDate⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Boss(this Cartel p) => teststructs_package.Boss⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Time LastCrimeDate(this Cartel p) => teststructs_package.LastCrimeDate⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<ж<Poison>> Poisons(this Cartel p) => teststructs_package.Poisons⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetSource(this ref Cartel p, @string x) => teststructs_package.SetSource⁔(ref p, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetCreationDate(this ref Cartel p, time.Time x) => teststructs_package.SetCreationDate⁔(ref p, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetBoss(this ref Cartel p, @string x) => teststructs_package.SetBoss⁔(ref p, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetLastCrimeDate(this ref Cartel p, time.Time x) => teststructs_package.SetLastCrimeDate⁔(ref p, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPoisons(this ref Cartel p, slice<ж<Poison>> x) => teststructs_package.SetPoisons⁔(ref p, x);
}
partial class teststructsᴛDirt {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetTable(this ref Dirt d, Table t) => teststructs_package.SetTable⁔(ref d, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetTimestamp(this ref Dirt d, Timestamp t) => teststructs_package.SetTimestamp⁔(ref d, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetWizard(this ref Dirt d, map<@string, ж<pb.Wizard>> m) => teststructs_package.SetWizard⁔(ref d, m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetSadistic(this ref Dirt d, map<@string, ж<pb.Sadistic>> m) => teststructs_package.SetSadistic⁔(ref d, m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetLastTime(this ref Dirt d, int64 t) => teststructs_package.SetLastTime⁔(ref d, t);
}
partial class teststructsᴛDish {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<pb.Dish>, error) Proto(this ref Dish d) => teststructs_package.Proto⁔(ref d);
}
partial class teststructsᴛDonkeyImmutable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<pb.Donkey> Proto(this DonkeyImmutable _) => teststructs_package.Proto⁔(_);
}
partial class teststructsᴛDreamerImmutable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<pb.Dreamer> Proto(this DreamerImmutable _) => teststructs_package.Proto⁔(_);
}
partial class teststructsᴛEagleImmutable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<pb.Eagle> Proto(this EagleImmutable _) => teststructs_package.Proto⁔(_);
}
partial class teststructsᴛGoatImmutable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<pb.Goat> Proto(this GoatImmutable _) => teststructs_package.Proto⁔(_);
}
partial class teststructsᴛHeadquarter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 ID(this Headquarter hq) => teststructs_package.ID⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Location(this Headquarter hq) => teststructs_package.Location⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> SubDivisions(this Headquarter hq) => teststructs_package.SubDivisions⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Time IncorporatedDate(this Headquarter hq) => teststructs_package.IncorporatedDate⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<pb.MetaData> MetaData(this Headquarter hq) => teststructs_package.MetaData⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> PrivateMessage(this Headquarter hq) => teststructs_package.PrivateMessage⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> PublicMessage(this Headquarter hq) => teststructs_package.PublicMessage⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string HorseBack(this Headquarter hq) => teststructs_package.HorseBack⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Rattle(this Headquarter hq) => teststructs_package.Rattle⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Convulsion(this Headquarter hq) => teststructs_package.Convulsion⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Expansion(this Headquarter hq) => teststructs_package.Expansion⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static pb.HoneyStatus Status(this Headquarter hq) => teststructs_package.Status⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static pb.Restrictions Restrictions(this Headquarter hq) => teststructs_package.Restrictions⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Time CreationTime(this Headquarter hq) => teststructs_package.CreationTime⁔(hq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetID(this ref Headquarter hq, uint64 x) => teststructs_package.SetID⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetLocation(this ref Headquarter hq, @string x) => teststructs_package.SetLocation⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetSubDivisions(this ref Headquarter hq, slice<@string> x) => teststructs_package.SetSubDivisions⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetIncorporatedDate(this ref Headquarter hq, time.Time x) => teststructs_package.SetIncorporatedDate⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetMetaData(this ref Headquarter hq, ж<pb.MetaData> Ꮡx) => teststructs_package.SetMetaData⁔(ref hq, Ꮡx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPrivateMessage(this ref Headquarter hq, slice<byte> x) => teststructs_package.SetPrivateMessage⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPublicMessage(this ref Headquarter hq, slice<byte> x) => teststructs_package.SetPublicMessage⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetHorseBack(this ref Headquarter hq, @string x) => teststructs_package.SetHorseBack⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetRattle(this ref Headquarter hq, @string x) => teststructs_package.SetRattle⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetConvulsion(this ref Headquarter hq, bool x) => teststructs_package.SetConvulsion⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetExpansion(this ref Headquarter hq, uint64 x) => teststructs_package.SetExpansion⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetStatus(this ref Headquarter hq, pb.HoneyStatus x) => teststructs_package.SetStatus⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetRestrictions(this ref Headquarter hq, pb.Restrictions x) => teststructs_package.SetRestrictions⁔(ref hq, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetCreationTime(this ref Headquarter hq, time.Time x) => teststructs_package.SetCreationTime⁔(ref hq, x);
}
partial class teststructsᴛMockTable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Operation1(this ref MockTable mt) => teststructs_package.Operation1⁔(ref mt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Operation2(this ref MockTable mt) => teststructs_package.Operation2⁔(ref mt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Operation3(this ref MockTable mt) => teststructs_package.Operation3⁔(ref mt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> State(this ref MockTable mt) => teststructs_package.State⁔(ref mt);
}
partial class teststructsᴛParentStructA {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<privateStruct> PrivateStruct(this ж<ParentStructA> Ꮡs) => teststructs_package.PrivateStruct⁔(Ꮡs);
}
partial class teststructsᴛParentStructC {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPrivate(this ref ParentStructC s, nint i) => teststructs_package.SetPrivate⁔(ref s, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<privateStruct> PrivateStruct(this ж<ParentStructC> Ꮡs) => teststructs_package.PrivateStruct⁔(Ꮡs);
}
partial class teststructsᴛParentStructD {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPrivate(this ref ParentStructD s, nint i) => teststructs_package.SetPrivate⁔(ref s, i);
}
partial class teststructsᴛParentStructE {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<privateStruct> PrivateStruct(this ж<ParentStructE> Ꮡs) => teststructs_package.PrivateStruct⁔(Ꮡs);
}
partial class teststructsᴛParentStructF {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPrivate(this ref ParentStructF s, nint i) => teststructs_package.SetPrivate⁔(ref s, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<privateStruct> PrivateStruct(this ж<ParentStructF> Ꮡs) => teststructs_package.PrivateStruct⁔(Ꮡs);
}
partial class teststructsᴛParentStructG {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<privateStruct> PrivateStruct(this ref ParentStructG s) => teststructs_package.PrivateStruct⁔(ref s);
}
partial class teststructsᴛParentStructI {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<privateStruct> PrivateStruct(this ref ParentStructI s) => teststructs_package.PrivateStruct⁔(ref s);
}
partial class teststructsᴛParentStructJ {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<privateStruct> PrivateStruct(this ref ParentStructJ s) => teststructs_package.PrivateStruct⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<privateStruct> Private(this ж<ParentStructJ> Ꮡs) => teststructs_package.Private⁔(Ꮡs);
}
partial class teststructsᴛPoison {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static pb.PoisonType PoisonType(this Poison p) => teststructs_package.PoisonType⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Time Expiration(this Poison p) => teststructs_package.Expiration⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Manufacturer(this Poison p) => teststructs_package.Manufacturer⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Potency(this Poison p) => teststructs_package.Potency⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPoisonType(this ref Poison p, pb.PoisonType x) => teststructs_package.SetPoisonType⁔(ref p, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetExpiration(this ref Poison p, time.Time x) => teststructs_package.SetExpiration⁔(ref p, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetManufacturer(this ref Poison p, @string x) => teststructs_package.SetManufacturer⁔(ref p, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPotency(this ref Poison p, nint x) => teststructs_package.SetPotency⁔(ref p, x);
}
partial class teststructsᴛPublicStruct {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPrivate(this ref PublicStruct s, nint i) => teststructs_package.SetPrivate⁔(ref s, i);
}
partial class teststructsᴛSlapImmutable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<pb.Slap> Proto(this SlapImmutable _) => teststructs_package.Proto⁔(_);
}
partial class teststructsᴛStructA {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this StructA x, StructA y) => teststructs_package.Equal⁔(x, y);
}
partial class teststructsᴛStructB {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this ref StructB x, ж<StructB> Ꮡy) => teststructs_package.Equal⁔(ref x, Ꮡy);
}
partial class teststructsᴛStructC {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this StructC x, InterfaceA y) => teststructs_package.Equal⁔(x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InterfaceA(this StructC x) => teststructs_package.InterfaceA⁔(x);
}
partial class teststructsᴛStructD {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this ref StructD x, InterfaceA y) => teststructs_package.Equal⁔(ref x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InterfaceA(this ref StructD x) => teststructs_package.InterfaceA⁔(ref x);
}
partial class teststructsᴛStructE {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this ref StructE x, InterfaceA y) => teststructs_package.Equal⁔(ref x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InterfaceA(this StructE x) => teststructs_package.InterfaceA⁔(x);
}
partial class teststructsᴛStructF {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this StructF x, InterfaceA y) => teststructs_package.Equal⁔(x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InterfaceA(this ref StructF x) => teststructs_package.InterfaceA⁔(ref x);
}
partial class teststructsᴛStructNo {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this StructNo x, InterfaceA y) => teststructs_package.Equal⁔(x, y);
}
partial class teststructsᴛprivateStruct {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPrivate(this ref privateStruct s, nint i) => teststructs_package.SetPrivate⁔(ref s, i);
}
// </MethodForwarders>
