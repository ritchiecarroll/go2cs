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
global using innerꓸEvents = go.ChannelDirectionInTypes.@internal.inner_package.Pair<go.@string, go.ChannelDirectionInTypes.@internal.inner_package.Event>;
global using libꓸIntBox = go.ChannelDirectionInTypes.lib_package.Box<nint>;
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
[assembly: GoDynamicTypeLift("7374727563747b41742074696d652e54696d657d", "board_unnamed")]
[assembly: GoDynamicTypeLift("7374727563747b51205b5d4368616e6e656c446972656374696f6e496e54797065732e416e797d", "SS_N")]
[assembly: GoTypeAlias("Any", "object")]
[assembly: GoTypeAlias("Else", "object")]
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
[assembly: GoFieldAccess(typeof(go.ChannelDirectionInTypes.lib_package.Hub))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("ChannelDirectionInTypes.go", "ChannelDirectionInTypes.cs", "ABQqgoKCpoKUgoLUgoKCgqKCgraUgoKCgoKUgoKCgoKCgoKCgoKUtLS0goKCgoKCgoKigoKQkJKCgoKigpSQgJKSlJKCgpSSkpSCkpSCgoKCgrKCkJLSgqCSoJKCgoKCgoKCoICSoJKgkoKCgqCSgoKCgoKCgqKUgoKQkoKCgoKCgoKCgoI=", "22-26:1;42-42:1;42-42:2;83-83:3;84-84:4;87-90:5;91-91:6;92-94:7;95-99:8;100-103:9;101-101:9.1;104-107:10;105-105:10.1;105-105:10.2;115-115:11;118-118:12;119-119:13;127-127:14;128-128:15;129-129:16;133-133:17;141-143:18;146-146:19", "", "", "", "22:39,23:9")]
[assembly: GoPositionMap("Defined.go", "Defined.cs", "ACVCgqaCgoKCgoKmgoKUgoKCgoKCgoKCgoKCgoKCgoKC0oKCgoKCgoKCgoKCgoKCkoKCgoKCgoKCgoKCgoKCgoKCgoKCgg==", "46-46:1;46-46:2;55-55:3;56-56:4;57-57:5;83-83:6")]
[assembly: GoPositionMap("Foreign.go", "Foreign.cs", "ADhigoKUgoKCpoKClIKCgqKCgoKCgoKCgpS0")]
[assembly: GoPositionMap("Plain.go", "Plain.cs", "ABMogoKCgoKUtLS0gqaCgqaAgKKgoqCkgoKigoKCgoKCgoKCgoKCgoKCgoKUgoKCgoKUgoKCgoKCgoKCgoKCgoKClIKCgpSCgoKClIKCgoKUgoKUgoKCgoKUgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoI=", "132-132:1;134-134:2")]
[assembly: GoPositionMap("Pointers.go", "Pointers.cs", "AAwagoKCgoKUtLS0poKCoqKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCkoKCgoKSgoKCgoKCgoKCgoI=", "58-58:1;58-58:2;63-63:3;71-71:4")]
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
    [GoValueClone("ticks", "inner")] [GoMemberRecord("list", GoMemberFact.Descriptor, typeof(slice<global::go.golib.SendChanᴅ<os_package.Signal>>))] [GoMemberRecord("by", GoMemberFact.Descriptor, typeof(map<global::go.golib.RecvChanᴅ<os_package.Signal>, nint>))] [GoMemberRecord("ticks", GoMemberFact.Descriptor, typeof(array<global::go.golib.RecvChanᴅ<time_package.Time>>))] [GoMemberRecord("files", GoMemberFact.Descriptor, typeof(ж<slice<global::go.golib.SendChanᴅ<io.fs_package.FileInfo>>>))] [GoMemberRecord("run", GoMemberFact.Descriptor, typeof(Func<global::go.golib.RecvChanᴅ<time_package.Duration>, slice<global::go.golib.SendChanᴅ<os_package.Signal>>>))] [GoMemberRecord("deep", GoMemberFact.Descriptor, typeof(map<time_package.Month, slice<global::go.golib.SendChanᴅ<map<@string, ж<os_package.File>>>>>))] [GoMemberRecord("twice", GoMemberFact.Descriptor, typeof(slice<global::go.golib.RecvChanᴅ<global::go.golib.RecvChanᴅ<time_package.Time>>>))] [GoMemberRecord("raw", GoMemberFact.Descriptor, typeof(slice<global::go.golib.SendChanᴅ<unsafe_package.Pointer>>))] [GoMemberRecord("unnamed", GoMemberFact.Descriptor, typeof(slice<global::go.golib.RecvChanᴅ<board_unnamed>>))] [GoMemberRecord("own", GoMemberFact.Descriptor, typeof(slice<global::go.golib.SendChanᴅ<boardKey>>))] [GoMemberRecord("mail", GoMemberFact.Descriptor, typeof(map<@string, global::go.golib.SendChanᴅ<ChannelDirectionInTypes.lib_package.Msg>>))] [GoMemberRecord("boxes", GoMemberFact.Descriptor, typeof(slice<global::go.golib.SendChanᴅ<ChannelDirectionInTypes.lib_package.Box<time_package.Time>>>))] [GoMemberRecord("ints", GoMemberFact.Descriptor, typeof(map<global::go.golib.RecvChanᴅ<libꓸIntBox>, global::go.golib.SendChanᴅ<ж<ChannelDirectionInTypes.lib_package.Box<ChannelDirectionInTypes.@internal.inner_package.Event>>>>))] [GoMemberRecord("inner", GoMemberFact.Descriptor, typeof(array<global::go.golib.SendChanᴅ<ChannelDirectionInTypes.@internal.inner_package.Event>>))] [GoMemberRecord("pairs", GoMemberFact.Descriptor, typeof(ж<slice<global::go.golib.RecvChanᴅ<ChannelDirectionInTypes.@internal.inner_package.Pair<os_package.Signal, ж<libꓸIntBox>>>>>))] [GoMemberRecord("events", GoMemberFact.Descriptor, typeof(Funcꓸꓸꓸ<slice<global::go.golib.RecvChanᴅ<innerꓸEvents>>, (map<@string, global::go.golib.SendChanᴅ<io.fs_package.FileMode>>, error)>))] internal partial struct board {}
    internal partial struct boardKey {}
    internal partial struct board_unnamed {}
    [GoValueClone("board")] internal partial struct boards {}
    internal partial struct hub {}
    [GoMemberRecord("X", GoMemberFact.Descriptor, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] internal partial struct main_type {}
    [GoMemberRecord("P", GoMemberFact.Descriptor, typeof(ж<global::go.golib.RecvChanᴅ<nint>>))] [GoMemberRecord("Q", GoMemberFact.Descriptor, typeof(ж<ж<global::go.golib.SendChanᴅ<nint>>>))] internal partial struct ptrs {}
    [GoLocalName("Any", Stored = typeof(object))] public partial interface Anyᴅ {}
    [GoLocalName("Else", Stored = typeof(object))] public partial interface Elseᴅ {}
    [GoDescriptorType(Self = typeof(array<Anyᴅ>))] public partial struct AA {}
    [GoDescriptorType(Self = typeof(array<global::go.golib.RecvChanᴅ<nint>>))] public partial struct AR {}
    [GoDescriptorType(Self = typeof(ж<slice<global::go.golib.RecvChanᴅ<libꓸIntBox>>>))] public partial struct Boxes {}
    [GoDescriptorType(Self = typeof(channel<Anyᴅ>))] public partial struct CA {}
    [GoDescriptorType(Self = typeof(/*<-*/channel<slice<global::go.golib.RecvChanᴅ<nint>>>))] public partial struct CR {}
    [GoDescriptorType(Self = typeof(map<global::go.golib.RecvChanᴅ<ChannelDirectionInTypes.@internal.inner_package.Event>, slice<global::go.golib.SendChanᴅ<ChannelDirectionInTypes.lib_package.Box<ChannelDirectionInTypes.@internal.inner_package.Pair<libꓸIntBox, os_package.Signal>>>>>))] public partial struct Inner {}
    [GoDescriptorType(Self = typeof(map<@string, Anyᴅ>))] public partial struct MA {}
    [GoDescriptorType(Self = typeof(map<global::go.golib.RecvChanᴅ<nint>, Anyᴅ>))] public partial struct MK {}
    [GoDescriptorType(Self = typeof(map<@string, global::go.golib.SendChanᴅ<nint>>))] public partial struct MS {}
    public partial struct NC {}
    [GoDescriptorType(Self = typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] public partial struct Named {}
    [GoDescriptorType(Self = typeof(ж<slice<Anyᴅ>>))] public partial struct PA {}
    [GoDescriptorType(Self = typeof(ж<slice<global::go.golib.RecvChanᴅ<nint>>>))] public partial struct PR {}
    [GoDescriptorType(Self = typeof(array<global::go.golib.SendChanᴅ<ж<os_package.File>>>))] public partial struct Pairs {}
    [GoValueClone("N")] [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] [GoMemberRecord("B", GoMemberFact.Descriptor, typeof(map<@string, global::go.golib.SendChanᴅ<nint>>))] [GoMemberRecord("P", GoMemberFact.Descriptor, typeof(ж<global::go.golib.RecvChanᴅ<nint>>))] [GoMemberRecord("F", GoMemberFact.Descriptor, typeof(Func<global::go.golib.RecvChanᴅ<nint>, global::go.golib.SendChanᴅ<nint>>))] [GoMemberRecord("N", GoMemberFact.Descriptor, typeof(array<slice<global::go.golib.RecvChanᴅ<nint>>>))] public partial struct S {}
    [GoDescriptorType(Self = typeof(slice<Anyᴅ>))] public partial struct SA {}
    [GoDescriptorType(Self = typeof(slice<Anyᴅ>))] public partial struct SA2 {}
    [GoDescriptorType(Self = typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] public partial struct SR {}
    [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))] public partial struct SS {}
    [GoMemberRecord("Q", GoMemberFact.Descriptor, typeof(slice<Anyᴅ>))] public partial struct SS_N {}
    [GoDescriptorType(Self = typeof(slice<global::go.golib.RecvChanᴅ<os_package.Signal>>))] public partial struct Signals {}
    [GoDescriptorType(Self = typeof(map<time_package.Weekday, global::go.golib.SendChanᴅ<time_package.Time>>))] public partial struct Ticks {}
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
    [GoInit] internal static void initᴛᴛimportꓸChannelDirectionInTypesꓸlib() => builtin.initPackage(typeof(ChannelDirectionInTypes.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸChannelDirectionInTypesꓸtypefor() => builtin.initPackage(typeof(ChannelDirectionInTypes.typefor_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
