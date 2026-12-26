global using set = go.map<go.array<byte>, bool>;

namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using lib = ReflectGenericTypeFor.lib_package;
using ReflectGenericTypeFor;
using encoding;

partial class main_package {

partial struct quad /*[4]nint*/;

/*key[2]*/ /*[3]*/ partial struct board /*map[array<nint>, array<@string>]*/;

internal static @string lengths(reflect.Type t) {
    switch (t.Kind()) {
    case var ᴛ when ᴛ == reflect.Array: {
        return fmt.Sprintf("[%d]%s"u8, t.Len(), lengths(t.Elem()));
    }
    case var ᴛ when ᴛ == reflect.Pointer: {
        return "*"u8 + lengths(t.Elem());
    }
    case var ᴛ when ᴛ == reflect.Slice: {
        return "[]"u8 + lengths(t.Elem());
    }
    case var ᴛ when ᴛ == reflect.Chan: {
        return t.ChanDir().String() + " "u8 + lengths(t.Elem());
    }
    case var ᴛ when ᴛ == reflect.Map: {
        return "map["u8 + lengths(t.Key()) + "]"u8 + lengths(t.Elem());
    }}

    return t.String();
}

internal static reflect.Type typeFor<T, Tᴺ, Tᴀ>()
    where Tᴀ : IGoArrayDims
{ return reflect.TypeFor<Tᴺ, Tᴀ>(); }

internal static partial reflect.Type typeNil<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{ return reflect.TypeOf(ж<T>.NilBoxOfArg<Tᴀ>()).Elem(); }

internal static reflect.Type forward<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{ return typeFor<T, T, Tᴀ>(); }

internal static reflect.Type infer<T, Tᴺ, Tᴀ>(T _)
    where Tᴀ : IGoArrayDims
{ return reflect.TypeFor<Tᴺ, Tᴀ>(); }

internal static reflect.Type second<A, B, Bᴺ, Bᴀ>(A _)
    where Bᴀ : IGoArrayDims
{ return reflect.TypeFor<Bᴺ, Bᴀ>(); }

internal static reflect.Type closure<T, Tᴺ, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    [GoFunc("closure[...].func1")] reflect.Type f() => reflect.TypeFor<Tᴺ, Tᴀ>();
    return f();
}

internal static partial (nint, bool) zero<T, Tᴺ, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T v = GoArrayZero.Of<T, Tᴀ>();
    return (reflect.TypeOf((v.ΔCopy()).OrTypedNilOf<T, Tᴀ>()).Len(), AreEqual(reflect.TypeOf((v).OrTypedNilOf<T, Tᴀ>()), reflect.TypeFor<Tᴺ, Tᴀ>()));
}

private sealed class ᴀ2_3 : IGoArrayDims { public static nint[] Dims { get; } = [2, 3]; }
private sealed class ᴀ6 : IGoArrayDims { public static nint[] Dims { get; } = [6]; }

internal static any box<T, Tᴀ>(T v)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    return (v).OrTypedNilOf<T, Tᴀ>();
}

internal static bool same<T, Tᴺ, Tᴀ>(T v)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    return AreEqual(reflect.TypeOf((v).OrTypedNilOf<T, Tᴀ>()), reflect.TypeFor<Tᴺ, Tᴀ>());
}

internal static partial void values<T, Tᴺ, Tᴀ>(@string name, T vʗp)
    where Tᴀ : IGoArrayDims
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    var want = reflect.TypeFor<Tᴺ, Tᴀ>();
    any a = (v.ΔCopy()).OrTypedNilOf<T, Tᴀ>();
    var p = Ꮡv;

    fmt.Println(name, lengths(want), same<T, T, Tᴀ>(v), AreEqual(reflect.TypeOf(Ꮡv.OrTypedNilOfArg<T, Tᴀ>()).Elem(), want), AreEqual(reflect.TypeOf(p.OrTypedNilOfArg<T, Tᴀ>()), reflect.TypeFor<ж<T>, golib.ᴀelem<Tᴀ>>()),
        AreEqual(reflect.ValueOf((v.ΔCopy()).OrTypedNilOf<T, Tᴀ>()).Type(), want), AreEqual(reflect.TypeOf(a), want), AreEqual(reflect.TypeOf(box<T, Tᴀ>(v)), want), AreEqual(reflect.TypeOf(GoArrayZero.New<T, Tᴀ>().OrTypedNilOfArg<T, Tᴀ>()).Elem(), want),
        AreEqual(reflect.TypeOf((slice<T>([v.ΔCopy()])).OrTypedNilOf<slice<T>, golib.ᴀelem<Tᴀ>>()), reflect.TypeFor<slice<T>, golib.ᴀelem<Tᴀ>>()), AreEqual(reflect.TypeOf((new map<@string, T>{}).OrTypedNilOf<map<@string, T>, golib.ᴀvalue<Tᴀ>>()), reflect.TypeFor<map<@string, T>, golib.ᴀvalue<Tᴀ>>()),
        AreEqual(reflect.TypeOf((slice<T>(default)).OrTypedNilOf<slice<T>, golib.ᴀelem<Tᴀ>>()).Elem(), want), AreEqual(typeFor<slice<ж<T>>, slice<ж<T>>, golib.ᴀelem<Tᴀ>>(), reflect.TypeFor<slice<ж<T>>, golib.ᴀelem<Tᴀ>>()), AreEqual(reflect.TypeOf(ж<slice<T>>.NilBoxOfArg<golib.ᴀelem<Tᴀ>>()).Elem(), reflect.TypeFor<slice<T>, golib.ᴀelem<Tᴀ>>()),
        names<T, T, Tᴀ>(v), lib.Is<T, T, Tᴀ>(v), fmt.Sprintf("%T"u8, (v.ΔCopy()).OrTypedNilOf<T, Tᴀ>()) == fmt.Sprint(want));

    ref var made = ref heap<map<@string, T>>(new map<@string, T>(1), out var Ꮡmade);
    fmt.Println(AreEqual(reflect.TypeOf((slice<T>([])).OrTypedNilOf<slice<T>, golib.ᴀelem<Tᴀ>>()), reflect.TypeFor<slice<T>, golib.ᴀelem<Tᴀ>>()), AreEqual(reflect.TypeOf((new slice<T>(0, () => GoArrayZero.Of<T, Tᴀ>(), 2)).OrTypedNilOf<slice<T>, golib.ᴀelem<Tᴀ>>()), reflect.TypeFor<slice<T>, golib.ᴀelem<Tᴀ>>()),
        AreEqual(reflect.TypeOf(made.OrTypedNilOf<map<@string, T>, golib.ᴀvalue<Tᴀ>>()), reflect.TypeFor<map<@string, T>, golib.ᴀvalue<Tᴀ>>()), AreEqual(reflect.TypeOf(Ꮡmade.OrTypedNilOfArg<map<@string, T>, golib.ᴀvalue<Tᴀ>>()).Elem(), reflect.TypeFor<map<@string, T>, golib.ᴀvalue<Tᴀ>>()),
        AreEqual(reflect.TypeOf((new channel<T>(1)).OrTypedNilOf<channel<T>, golib.ᴀelem<Tᴀ>>()), reflect.TypeFor<channel<T>, golib.ᴀelem<Tᴀ>>()), AreEqual(reflect.TypeOf((new map<@string, slice<T>>()).OrTypedNilOf<map<@string, slice<T>>, golib.ᴀvalue<Tᴀ>>()), reflect.TypeFor<map<@string, slice<T>>, golib.ᴀvalue<Tᴀ>>()));
}

private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }
private sealed class ᴀe2k7 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [2]; public static nint[] KeyDims { get; } = [7]; }
private sealed class ᴀe3 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [3]; }
private sealed class ᴀe4 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [4]; }
private sealed class ᴀk16 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] KeyDims { get; } = [16]; }

internal static @string names<T, Tᴺ, Tᴀ>(T v)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    var filed = new map<reflect.Type, @string>{[reflect.TypeFor<Tᴺ, Tᴀ>()] = "found"};
    return filed[reflect.TypeOf((v).OrTypedNilOf<T, Tᴀ>())];
}

internal static T decode<T, Tᴀ>(@string doc)
    where Tᴀ : IGoArrayDims
{
    ref var v = ref heap(GoArrayZero.Of<T, Tᴀ>(), out var Ꮡv);
    var err = json.Unmarshal(slice<byte>(doc), Ꮡv.OrTypedNilOfArg<T, Tᴀ>()); if (err != nil) {
        fmt.Println(err);
    }
    return v.ΔCopy();
}

private sealed class ᴀe2 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [2]; }

internal static void check<T, Tᴀ>(@string name, T v)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    var want = reflect.TypeOf((v.ΔCopy()).OrTypedNilOf<T, Tᴀ>());
    var (k, e) = lib.Pair<@string, T, @string, ᴀnone, Tᴀ>();
    fmt.Println(name, lengths(want), AreEqual(typeFor<T, T, Tᴀ>(), want), AreEqual(typeNil<T, Tᴀ>(), want), AreEqual(forward<T, Tᴀ>(), want), AreEqual(infer<T, T, Tᴀ>(v), want),
        AreEqual(second<nint, T, T, Tᴀ>(0), want), AreEqual(closure<T, T, Tᴀ>(), want), AreEqual(k, reflect.TypeOf("")), AreEqual(e, want));
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }
private sealed class ᴀe3k2 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [3]; public static nint[] KeyDims { get; } = [2]; }
private sealed class ᴀe5 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [5]; }
private sealed class ᴀk7 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] KeyDims { get; } = [7]; }

internal static void main() { GoFrame ᒐ = default; try {
    check<array<nint>, ᴀ3>("array", new nint[]{}.array(3));
    check<array<array<nint>>, ᴀ2_3>("two arrays", new array<nint>[]{}.array(2, () => new(3)));
    check<slice<array<nint>>, ᴀe3>("slice", GoReflect.WithElemDims(new array<nint>[]{}.slice(), 3));
    check<slice<array<nint>>, ᴀe3>("filled slice", GoReflect.WithElemDims(new array<nint>[]{array<nint>(3, [1])}.slice(), 3));
    check<slice<slice<array<bool>>>, ᴀe5>("nested slice", GoReflect.WithElemDims(slice<slice<array<bool>>>([]), 5));
    check<ж<array<nint>>, ᴀe3>("pointer", Ꮡ(new array<nint>(3)));
    check<channel<array<nint>>, ᴀe3>("channel", new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 3 })));
    check<map<@string, array<nint>>, ᴀe4>("map value", GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 4));
    check<map<array<byte>, bool>, ᴀk16>("map key", GoReflect.WithMapKeyDims(new map<array<byte>, bool>{}, 16));
    check<set, ᴀk16>("alias", GoReflect.WithMapKeyDims(new set{}, 16));
    check<set, ᴀk16>("made alias", GoReflect.WithMapKeyDims(new set(), 16));
    check<map<array<nint>, slice<array<@string>>>, ᴀe3k2>("key and value", GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<nint>, slice<array<@string>>>{}, 3), 2));
    check<slice<map<array<nint>, bool>>, ᴀk7>("slice of maps", GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 7));
    check<quad, ᴀnone>("named array", new quad(new nint[4].array()));
    check<array<quad>, ᴀ2>("array of named", new quad[]{}.array(2));
    check<board, ᴀnone>("named map", new board(new map<array<nint>, array<@string>>{}));
    check<map<@string, nint>, ᴀnone>("no array", new map<@string, nint>{});

    var (ᴛ1, ᴛ2) = zero<array<byte>, array<byte>, ᴀ6>();
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = zero<array<array<byte>>, array<array<byte>>, ᴀ2_3>();
    fmt.Println(ᴛ3, ᴛ4);

    values<slice<array<nint>>, slice<array<nint>>, ᴀe3>("nil slice", slice<array<nint>>(default));
    values<slice<array<nint>>, slice<array<nint>>, ᴀe3>("empty slice", GoReflect.WithElemDims(new array<nint>[]{}.slice(), 3));
    values<slice<slice<array<nint>>>, slice<slice<array<nint>>>, ᴀe3>("nil nested slice", slice<slice<array<nint>>>(default));
    values<slice<ж<array<nint>>>, slice<ж<array<nint>>>, ᴀe3>("nil slice of pointers", slice<ж<array<nint>>>(default));
    values<ж<array<nint>>, ж<array<nint>>, ᴀe3>("nil pointer", ж<array<nint>>.NilBoxOfDims(3L));
    values<ж<slice<array<nint>>>, ж<slice<array<nint>>>, ᴀe3>("pointer to nil slice", @newOfDims<slice<array<nint>>>(3L));
    values<ж<ж<array<nint>>>, ж<ж<array<nint>>>, ᴀe3>("pointer to nil pointer", @new<ж<array<nint>>>());
    values<map<@string, array<nint>>, map<@string, array<nint>>, ᴀe4>("nil map value", (map<@string, array<nint>>)default);
    values<map<array<byte>, bool>, map<array<byte>, bool>, ᴀk16>("nil map key", (map<array<byte>, bool>)default);
    values<set, set, ᴀk16>("nil alias", (set)default);
    values<set, set, ᴀk16>("empty alias", GoReflect.WithMapKeyDims(new set{}, 16));
    values<channel<array<nint>>, channel<array<nint>>, ᴀe3>("nil channel", channel<array<nint>>.Nil(ChanCargo.Of(null, new nint[] { 3 })));
    values<slice<map<array<nint>, array<bool>>>, slice<map<array<nint>, array<bool>>>, ᴀe2k7>("nil slice of maps", slice<map<array<nint>, array<bool>>>(default));
    values<array<nint>, array<nint>, ᴀ3>("array", array<nint>(3, [1]));
    values<board, board, ᴀnone>("named map", (board)default);
    values<slice<nint>, slice<nint>, ᴀnone>("no array", slice<nint>(default));

    fmt.Println((decode<slice<array<nint>>, ᴀe2>("[[1,2],[3,4]]")).OrTypedNil(2L), (decode<map<@string, array<nint>>, ᴀe2>(@"{""a"":[5,6]}")).OrTypedNil(2L), decode<array<array<nint>>, ᴀ2_3>("[[1,2,3]]"), (lib.Decode<slice<array<nint>>, ᴀe2>("[[7,8]]")).OrTypedNil(2L));

    lib.Register<set, set, ᴀk16>("set");
    lib.Register<map<array<byte>, bool>, map<array<byte>, bool>, ᴀk20>("sha1 set");
    lib.Register<array<nint>, array<nint>, ᴀ3>("three");
    lib.Register<array<nint>, array<nint>, ᴀ4>("four");
    lib.Register<slice<array<nint>>, slice<array<nint>>, ᴀe3>("threes");
    lib.Register<@string, @string>("string");
    fmt.Println(lib.Lookup<set, ᴀk16>(), lib.Lookup<map<array<byte>, bool>, ᴀk20>(), lib.Lookup<array<nint>, ᴀ3>(), lib.Lookup<array<nint>, ᴀ4>(), lib.Lookup<slice<array<nint>>, ᴀe3>(), lib.Lookup<@string>());
    fmt.Println(lib.Of(GoReflect.WithMapKeyDims(new set{}, 16)), lib.Of(GoReflect.WithMapKeyDims(new map<array<byte>, bool>{}, 20)), lib.Of(new nint[]{}.array(3)), lib.Of(new nint[]{}.array(4)), lib.Of(GoReflect.WithElemDims(new array<nint>[]{}.slice(), 3)), lib.Of(""));
    fmt.Printf("%q %q\n"u8, lib.Lookup<array<nint>, ᴀ5>(), lib.Of(GoReflect.WithMapKeyDims(new map<array<byte>, bool>{}, 21)));

    var f = reflect.TypeFor<array<nint>, ᴀ9>;
    fmt.Println(lengths(f()), AreEqual(f(), reflect.TypeOf(new nint[]{}.array(9))));
    defer(() => reflect.TypeOf(ж<array<nint>>.NilBoxOfDims(8L)).Elem(), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

private sealed class ᴀ4 : IGoArrayDims { public static nint[] Dims { get; } = [4]; }
private sealed class ᴀ5 : IGoArrayDims { public static nint[] Dims { get; } = [5]; }
private sealed class ᴀ8 : IGoArrayDims { public static nint[] Dims { get; } = [8]; }
private sealed class ᴀ9 : IGoArrayDims { public static nint[] Dims { get; } = [9]; }
private sealed class ᴀk20 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] KeyDims { get; } = [20]; }

} // end main_package
