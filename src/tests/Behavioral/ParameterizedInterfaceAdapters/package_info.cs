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
[assembly: GoDynamicTypeLift("67656e6572696320696e74657266616365206174207061727469616c2e676f3a37373a32", "inPlaceOver_R0")]
[assembly: GoDynamicTypeLift("696e746572666163657b4b6579282920737472696e677d", "localPartial_u")]
[assembly: GoDynamicTypeLift("696e746572666163657b54657874282920737472696e677d", "inPlace_R0")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Cnt), typeof(Getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(Fn<>), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(Fn<>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(One), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(One), typeof(Limited<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(One), typeof(go.ParameterizedInterfaceAdapters.lib_package.Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(Some<>), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(Some<>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(Some<>), typeof(go.ParameterizedInterfaceAdapters.lib_package.Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(Vals<>), typeof(Getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(slice<go.golib.GoTypeParameter0>) })]
[assembly: GoImplement(typeof(Vals<>), typeof(Option<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(Vals<>), typeof(Shown<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(slice<go.golib.GoTypeParameter0>) })]
[assembly: GoImplement(typeof(bare), typeof(Option<>))]
[assembly: GoImplement(typeof(call), typeof(faces_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(cell), typeof(faces_getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(conv<,>), typeof(texter), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(counted<,>), typeof(Option<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]
[assembly: GoImplement(typeof(duo<,>), typeof(go.ParameterizedInterfaceAdapters.lib_package.Texter), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(duo<,>), typeof(headed<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(duo<,>), typeof(inPlaceOver_R0<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(duo<,>), typeof(inPlace_R0), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(duo<,>), typeof(labeled<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2), typeof(go.golib.GoTypeParameter0) }, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(duo<,>), typeof(labeled<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2), typeof(go.golib.GoTypeParameter0) }, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(duo<,>), typeof(putter<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(duo<,>), typeof(rest<>), InterfaceArguments = new[] { 1 })]
[assembly: GoImplement(typeof(duo<,>), typeof(textSetter), Pointer = true, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(duo<,>), typeof(texter), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(embeds_iwrap<,>), typeof(keyed<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(embeds_pwrap<,>), typeof(setter<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(embeds_pwrap<,>), typeof(tagged))]
[assembly: GoImplement(typeof(embeds_vwrap<,>), typeof(setter<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(embeds_wrap<,>), typeof(keyed<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(embeds_wrap<,>), typeof(keyed<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(faces_cmp<,>), typeof(faces_getter<,>))]
[assembly: GoImplement(typeof(gen<>), typeof(faces_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Conv<,>), typeof(go.ParameterizedInterfaceAdapters.lib_package.Texter), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Duo<,>), typeof(go.ParameterizedInterfaceAdapters.lib_package.Headed<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Duo<,>), typeof(go.ParameterizedInterfaceAdapters.lib_package.Setter), Pointer = true, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Duo<,>), typeof(go.ParameterizedInterfaceAdapters.lib_package.Texter), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Duo<,>), typeof(labeled<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2), typeof(go.golib.GoTypeParameter0) }, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Duo<,>), typeof(texter), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.One), typeof(go.ParameterizedInterfaceAdapters.lib_package.Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Ptr<>), typeof(Getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(slice<go.golib.GoTypeParameter0>) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Ptr<>), typeof(go.ParameterizedInterfaceAdapters.lib_package.Getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(slice<go.golib.GoTypeParameter0>) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Some<>), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Some<>), typeof(go.ParameterizedInterfaceAdapters.lib_package.Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(go.ParameterizedInterfaceAdapters.lib_package.Some<>), typeof(go.ParameterizedInterfaceAdapters.lib_package.Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(holder<>), typeof(adder<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(nint) }, StructTypeArguments = new[] { typeof(nint) })]
[assembly: GoImplement(typeof(holder<>), typeof(lister<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(list<>), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(inner), typeof(faces_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(inner), typeof(faces_getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(literal_wrap<,>), typeof(keyed<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(localPartial_held<,>), typeof(textSetter), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(localPartial_wrap<,>), typeof(localPartial_u), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(localPartial_wrap<,>), typeof(words), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(method_wrap<,>), typeof(keyed<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(none), typeof(Sized<>))]
[assembly: GoImplement(typeof(none), typeof(SizedGet<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(none), typeof(nine<,,,,,,,,>))]
[assembly: GoImplement(typeof(none), typeof(nineGet<,,,,,,,,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter2), typeof(go.golib.GoTypeParameter3), typeof(go.golib.GoTypeParameter4), typeof(go.golib.GoTypeParameter5), typeof(go.golib.GoTypeParameter6), typeof(go.golib.GoTypeParameter7), typeof(nint) })]
[assembly: GoImplement(typeof(number), typeof(faces_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(number), typeof(literal_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(number), typeof(returned_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(pair<,>), typeof(Named<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]
[assembly: GoImplement(typeof(pbase<>), typeof(faces_taker<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(quad<,>), typeof(Getter<,>))]
[assembly: GoImplement(typeof(quad<,>), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2), typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(quad<,>), typeof(Option<>), InterfaceArguments = new[] { 0 })]
[assembly: GoImplement(typeof(quad<,>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]
[assembly: GoImplement(typeof(single<>), typeof(Option<>))]
[assembly: GoImplement(typeof(single<>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(sized<,>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]
[assembly: GoImplement(typeof(sizedPtr<,>), typeof(Option<>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]
[assembly: GoImplement(typeof(str), typeof(faces_both<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(strings_package.Reader), typeof(faces_lener<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(sum<>), typeof(totaler<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(swap<,>), typeof(sameSwap<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(time_package.Duration), typeof(faces_secs<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(float64) })]
[assembly: GoImplement(typeof(unit), typeof(faces_cmp<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(unit), typeof(faces_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(unit), typeof(faces_getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(unit), typeof(faces_little<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(unit), typeof(method_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(unit), typeof(returned_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(unit), typeof(withSizer_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(vpair<,>), typeof(Named<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]
[assembly: GoImplement(typeof(withSizer_wrap<,>), typeof(keyed<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement<S, I<SжI>>(ConstraintProxy = true)]
[assembly: GoImplement<S, W<ж<S>>>(Pointer = true)]
[assembly: GoImplement<S, both>(Pointer = true)]
[assembly: GoImplement<S, go.ParameterizedInterfaceAdapters.lib_package.J<go.ParameterizedInterfaceAdapters.lib_package.жJ<S>>>(ConstraintProxy = true)]
[assembly: GoImplement<anys, go.ParameterizedInterfaceAdapters.lib_package.Pick<any>>]
[assembly: GoImplement<bare, Option<@string>>]
[assembly: GoImplement<byPointer, sizer>(ConstraintProxy = true)]
[assembly: GoImplement<byValue, sizer>]
[assembly: GoImplement<duo<nint, @string>, texter>(Closed = true)]
[assembly: GoImplement<funcs, go.ParameterizedInterfaceAdapters.lib_package.Pick<Action>>]
[assembly: GoImplement<go.ParameterizedInterfaceAdapters.lib_package.Duo<nint, @string>, go.ParameterizedInterfaceAdapters.lib_package.Texter>]
[assembly: GoImplement<id, fmt_package.Stringer>]
[assembly: GoImplement<node, chain<nodeжchain>>(ConstraintProxy = true)]
[assembly: GoImplement<nodeEmbeds, chain<nodeжchain>>(Promoted = true)]
[assembly: GoImplement<nodeOuter, chain<nodeжchain>>(Promoted = true)]
[assembly: GoImplement<picker, go.ParameterizedInterfaceAdapters.lib_package.Pick<ж<S>>>]
[assembly: GoImplement<single<nint>, Option<nint>>]
[assembly: GoImplement<slices, go.ParameterizedInterfaceAdapters.lib_package.Pick<slice<nint>>>]
[assembly: GoImplement<wrapped, I<SжI>>(Promoted = true)]
[assembly: GoImplement<wrapped, I<SжI>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Cnt))]
[assembly: GoFieldAccess(typeof(cell))]
[assembly: GoFieldAccess(typeof(counted<,>))]
[assembly: GoFieldAccess(typeof(duo<,>))]
[assembly: GoFieldAccess(typeof(embeds_vwrap<,>))]
[assembly: GoFieldAccess(typeof(go.ParameterizedInterfaceAdapters.lib_package.Duo<,>))]
[assembly: GoFieldAccess(typeof(node))]
[assembly: GoFieldAccess(typeof(nodeEmbeds))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("constrained.go", "constrained.cs", "ABEYkAAKDJCUkAAOFpCCgoKQAAkMuPiQ+JCUgoKQgpAADhCClJCCkAAJBMKGgpQACg6UlIKCgoKCgpSCgoKClA==")]
[assembly: GoPositionMap("constraint.go", "constraint.cs", "AAsaoKLYgIDooOiUwKKQgqKCprKCgoKCpoKCgoKCpqKmgoKmgoKCgoKSgpSCgoKCgoKC")]
[assembly: GoPositionMap("local.go", "local.cs", "AA0W2IIADxYAGwqCAAAegoKCgpSCgoKClIKClIKCgqSCgoKC6rjYgIDouAAkCqIAABaCgpSUoqKikqKiooKigpSCgoKClIKClLSkgoLqgtSChIKUlIKCAA8KgqyCggALBqKCrIKCuIKCuIKCAAgCgoKC", "111-111:1;129-129:2;155-160:1;181-191:1", "", "276=Invoke/1/1/10")]
[assembly: GoPositionMap("main.go", "main.cs", "ACc6gtiSgIDY2ICAyIK4lIKCgoKClIKCgoKCgoKQgpCUgoKCgoKCgtjYlIKCgpSCgpSCgoKUgoIADQKClIKUgoKCgoKmgoKCgoKCgg==", "59-59:1;67-67:1")]
[assembly: GoPositionMap("methodvalue.go", "methodvalue.cs", "AA4WkNiCgpSmgpKgAA4QgICkxIKAkoKmgoKCkoKCkoKigpLiooKUgoKSkpKSgrCSgpKgooKQkJKQopCQgIKCgICSgICSooLSgtKSgqKCkoKUlJQ=", "37-37:1;65-65:1;68-68:2;70-70:3;71-71:4;72-72:5;74-74:6;75-75:7;83-88:8", "", "171=Invoke/1/1/5", "101:17,105:23,107:23,117:21,139:27,169:23", "62:44,63:9,120:48,121:9")]
[assembly: GoPositionMap("nilarg.go", "nilarg.cs", "ABUagoKU2qKClKSgosiSoKLIkqCiyJKgotiggPj4oICikAAKDJCUgoKCgoKCgpKCgoKQkqSCgoKCgpSCgoKCgoKCgoI=", "79-79:1", "", "", "153:23", "149:90,150:9")]
[assembly: GoPositionMap("partial.go", "partial.cs", "AA0igoKCgoKCAAsMsMgAIjSCgoKCgoKCgoKUgoLU5IimgoKCgoKCABIIggAAEIKCgqaCgoKmgoKCgoKCgoKSkoKCooKClIKCAAkCgpSCgoI=", "61-61:1;87-87:1")]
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
    internal partial interface adder<K, N> {}
    internal partial interface both {}
    internal partial interface chain<T> {}
    internal partial interface digits<ΔT> {}
    [GoLocalName("both", Enclosing = 1)] internal partial interface faces_both<T, E> {}
    [GoLocalName("cmp", Enclosing = 1)] internal partial interface faces_cmp<T, E> {}
    [GoLocalName("getter", Enclosing = 1)] internal partial interface faces_getter<T, E> {}
    [GoLocalName("lener", Enclosing = 1)] internal partial interface faces_lener<T, E> {}
    [GoLocalName("little", Enclosing = 1)] internal partial interface faces_little<T, E> {}
    [GoLocalName("secs", Enclosing = 1)] internal partial interface faces_secs<T, E> {}
    [GoLocalName("taker", Enclosing = 1)] internal partial interface faces_taker<T, E> {}
    internal partial interface headed<K> {}
    internal partial interface inPlaceOver_R0<T> {}
    internal partial interface inPlace_R0 {}
    internal partial interface keyed<K> {}
    internal partial interface labeled<T, V> {}
    internal partial interface lister<K, L> {}
    [GoLocalName("getter", Enclosing = 1)] internal partial interface literal_getter<T, E> {}
    internal partial interface localPartial_u {}
    [GoLocalName("getter", Enclosing = 1)] internal partial interface method_getter<T, E> {}
    internal partial interface nine<A, B, C, D, E, F, G, H, I> {}
    internal partial interface nineGet<A, B, C, D, E, F, G, H, V> {}
    internal partial interface putter<X> {}
    internal partial interface rest<K> {}
    [GoLocalName("getter", Enclosing = 1)] internal partial interface returned_getter<T, E> {}
    internal partial interface sameSwap<X> {}
    internal partial interface setter<K> {}
    internal partial interface tagged {}
    internal partial interface textSetter {}
    internal partial interface texter {}
    internal partial interface totaler<K, N> {}
    [GoLocalName("getter", Enclosing = 1)] internal partial interface withSizer_getter<T, E> {}
    internal partial interface words {}
    [GoValueClone("k")] internal partial struct @base<K> {}
    internal partial struct anys {}
    internal partial struct bare {}
    internal partial struct byPointer {}
    internal partial struct byValue {}
    internal partial struct cell {}
    internal partial struct counted<A, B> {}
    [GoValueClone("a", "b")] internal partial struct duo<A, B> {}
    [GoLocalName("iwrap", Enclosing = 1)] internal partial struct embeds_iwrap<T, K> {}
    [GoLocalName("pwrap", Enclosing = 1)] internal partial struct embeds_pwrap<T, K> {}
    [GoBoxViews] [GoLocalName("vwrap", Enclosing = 1)] [GoValueClone("pbase")] internal partial struct embeds_vwrap<T, K> {}
    [GoLocalName("wrap", Enclosing = 1)] [GoValueClone("@base")] internal partial struct embeds_wrap<T, K> {}
    internal partial struct funcs {}
    [GoValueClone("x")] internal partial struct gen<X> {}
    internal partial struct holder<N> {}
    internal partial struct id {}
    internal partial struct inner {}
    internal partial struct list<N> {}
    [GoLocalName("wrap", Enclosing = 1)] [GoValueClone("@base", "t")] internal partial struct literal_wrap<T, K> {}
    [GoLocalName("held", Enclosing = 1)] internal partial struct localPartial_held<T, K> {}
    [GoLocalName("wrap", Enclosing = 1)] [GoValueClone("@base")] internal partial struct localPartial_wrap<T, K> {}
    [GoLocalName("wrap", Enclosing = 1)] [GoValueClone("@base")] internal partial struct method_wrap<T, K> {}
    internal partial struct node {}
    internal partial struct nodeEmbeds {}
    internal partial struct nodeHolder {}
    internal partial struct nodeOuter {}
    internal partial struct none {}
    internal partial struct number {}
    [GoValueClone("t")] internal partial struct owner<T> {}
    internal partial struct pair<A, B> {}
    [GoValueClone("k")] internal partial struct pbase<K> {}
    internal partial struct picker {}
    [GoValueClone("a", "b")] internal partial struct quad<A, B> {}
    [GoTypeArgs("T")] internal partial struct set<T, TΔW> {}
    [GoValueClone("e")] internal partial struct single<E> {}
    [GoTypeArgs("T")] [GoValueClone("v")] internal partial struct sized<T, TΔsizer> {}
    [GoTypeArgs("T")] [GoValueClone("v")] internal partial struct sizedPtr<T, TΔsizer> {}
    internal partial struct slices {}
    [GoValueClone("v")] internal partial struct slot<T> {}
    internal partial struct str {}
    internal partial struct sum<N> {}
    [GoValueClone("a")] internal partial struct swap<A, B> {}
    internal partial struct tag {}
    internal partial struct unit {}
    internal partial struct vpair<A, B> {}
    [GoLocalName("wrap", Enclosing = 1)] [GoValueClone("@base")] internal partial struct withSizer_wrap<T, K> {}
    internal partial struct wrapped {}
    public partial interface Getter<K, V> {}
    public partial interface I<T> {}
    public partial interface Limited<T, V> {}
    public partial interface Named<K> {}
    public partial interface Num<ΔT> {}
    public partial interface Option<T> {}
    public partial interface Shown<T, V> {}
    public partial interface Sized<T> {}
    public partial interface SizedGet<T, V> {}
    public partial interface W<T> {}
    public partial interface sizer {}
    public partial struct Cnt {}
    public partial struct One {}
    public partial struct S {}
    [GoValueClone("v")] public partial struct Some<T> {}
    public partial struct Vals<T> {}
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
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal readonly partial struct byPointerжsizerΔshape : sizerΔshape<ж<byPointer>> { public static nint Size(ж<byPointer> self) => self.Size(); }
    public interface OptionΔshape<TΔself, T> { static abstract @string Name(TΔself self); }
    public interface WΔshape<TΔself, T> { static abstract bool Alike(TΔself self, T p0); }
    public interface sizerΔshape<T> { static abstract nint Size(T self); }
    public readonly partial struct OptionΔshapeDyn<TΔself, T> : OptionΔshape<TΔself, T> { static global::System.Func<TΔself, @string> ᴛName; public static @string Name(TΔself self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(TΔself), "Name")(self); }
    public readonly partial struct OptionΔshapeOf<TΔself, T> : OptionΔshape<TΔself, T> where TΔself : Option<T> { public static @string Name(TΔself self) => self.Name(); }
    public readonly partial struct SжWΔshape : WΔshape<ж<S>, ж<S>> { public static bool Alike(ж<S> self, ж<S> p0) => self.Alike(p0); }
    public readonly partial struct WΔshapeOf<TΔself, T> : WΔshape<TΔself, T> where TΔself : W<T> { public static bool Alike(TΔself self, T p0) => self.Alike(p0); }
    public readonly partial struct sizerΔshapeOf<T> : sizerΔshape<T> where T : sizer { public static nint Size(T self) => self.Size(); }
    // </ShapeWitnesses>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.pair<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛpair;
[GoMethodHost(typeof(main_package.vpair<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛvpair;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛpair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Named<A, B>(this ref pair<A, B> p) => main_package.Named⁔<A, B>(ref p);
}
partial class mainᴛvpair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Named<A, B>(this vpair<A, B> p) => main_package.Named⁔<A, B>(p);
}
// </MethodForwarders>
