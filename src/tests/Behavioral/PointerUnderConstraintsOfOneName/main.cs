global using main_item = go.main_package.box<bool>;

namespace go;

using fmt = fmt_package;
using api = PointerUnderConstraintsOfOneName.api_package;
using gen = PointerUnderConstraintsOfOneName.gen_package;
using meta = PointerUnderConstraintsOfOneName.meta_package;
using v1 = PointerUnderConstraintsOfOneName.v1.api_package;
using PointerUnderConstraintsOfOneName;
using PointerUnderConstraintsOfOneName.v1;

partial class main_package {

partial interface Object {
    @string ΔMain();
}

partial struct item {
    internal @string s;
}

internal static @string Name(this ref item i) {
    i.s += "."u8;
    return "name "u8 + i.s;
}

internal static @string Kind(this ref item i) { return "kind "u8 + i.s; }
internal static @string ΔMain(this ref item i) { return "main "u8 + i.s; }
internal static nint Version(this ref item i) { return len(i.s); }
internal static float64 Get(this ref item i) { return 1.5D; }

partial struct box<T> {
    internal T v;
}

internal static @string Name<T>(this ref box<T> b) { return fmt.Sprint("box ", (b.v.ΔCopy()).OrTypedNilOf()); }
internal static @string Kind<T>(this ref box<T> b) { return fmt.Sprintf("kind %T"u8, (b.v.ΔCopy()).OrTypedNilOf()); }
internal static T Get<T>(this ref box<T> b) { return b.v.ΔCopy(); }

internal static partial @string one<T>(T t)
    where T : api.Object
{ return t.Name(); }
internal static partial @string two<T>(T t)
    where T : meta.Object
{ return t.Kind(); }
internal static partial @string own<T>(T t)
    where T : Object
{ return t.ΔMain(); }
internal static partial nint three<T>(T t)
    where T : v1.Object
{ return t.Version(); }

internal static (T, @string) same<T>(T a, T b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    return (b, fmt.Sprintf("%T"u8, (a).OrTypedNilOf()));
}

internal static partial V getA<V, T>(T t)
    where T : api.Closed<V>
{ return t.Get(); }
internal static partial V getM<V, T>(T t)
    where T : meta.Closed<V>
{ return t.Get(); }
internal static partial @string ptr<T, TΔObject>(ref T p)
    where TΔObject : struct, metaꓸObjectΔshape<T>
{ return TΔObject.Kind((p)); }

internal static (any, bool) @as<T>(T t) {
    t = t.ΔCopy();

    var (_, ok) = ((any)(t.ΔCopy()).OrTypedNilOf())._<meta.Object>(ᐧ);
    return ((t).OrTypedNilOf(), ok);
}

internal partial interface eq_T /*dyn*/ :
    api.Object
{
}

internal static bool eq<T>(T a, T b) {
    return AreEqual(a, b);
}

internal static partial void main() { GoFrame ᒐ = default; try {
    ref var i = ref heap<ж<item>>(Ꮡ(new item("x")), out var Ꮡi);
    fmt.Println(one<itemжPointerUnderConstraintsOfOneName_apiꓸObjectᴾ>(i), two<itemжmetaꓸObjectᴾ>(i), own<itemжObjectᴾ>(i), three<itemжPointerUnderConstraintsOfOneName_v1_apiꓸObjectᴾ>(i));
    fmt.Println(gen.Both<itemжPointerUnderConstraintsOfOneName_apiꓸObjectᴾ, itemжmetaꓸObjectᴾ>(i, i), api.Own<itemжPointerUnderConstraintsOfOneName_apiꓸObjectᴾ>(i), meta.Own<itemжmetaꓸObjectᴾ>(i), v1.Own<itemжPointerUnderConstraintsOfOneName_v1_apiꓸObjectᴾ>(i));
    var (j, name) = same(i, Ꮡ(new item("y")));
    fmt.Println(j.s, name, i.s);
    var (a, m) = (Ꮡ(new api.Node()), Ꮡ(new meta.Node(S: "s")));
    var evalᴛ1 = one<apiꓸNodeжapiꓸObjectᴾ>(a);
    var evalᴛ2 = two<apiꓸNodeжmetaꓸObjectᴾ>(a);
    var evalᴛ3 = one<metaꓸNodeжapiꓸObjectᴾ>(m);
    var evalᴛ4 = two<metaꓸNodeжmetaꓸObjectᴾ>(m);
    var evalᴛ5 = api.Own<metaꓸNodeжapiꓸObjectᴾ>(m);
    var evalᴛ6 = meta.Own<apiꓸNodeжmetaꓸObjectᴾ>(a);
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4, a.N, evalᴛ5, evalᴛ6);
    fmt.Println(getA<nint, apiꓸNodeжapiꓸClosedᴾ>(a), getM<@string, metaꓸNodeжmetaꓸClosedᴾ>(m), getA<float64, itemжapiꓸClosedᴾ>(i), getM<float64, itemжmetaꓸClosedᴾ>(i), getA<@string, metaꓸNodeжapiꓸClosedᴾ>(m), getM<nint, apiꓸNodeжmetaꓸClosedᴾ>(a));
    var b = Ꮡ(new box<nint>(3));
    fmt.Println(one<boxжapiꓸObjectᴾ<nint>>(b), two<boxжmetaꓸObjectᴾ<nint>>(b), one<boxжapiꓸObjectᴾ<@string>>(Ꮡ(new box<@string>("q"))), getA<nint, boxжapiꓸClosedᴾ<nint>>(b), getM<nint, boxжmetaꓸClosedᴾ<nint>>(b));
    var p = gen.NewPod("p");
    fmt.Println(gen.Here(p), one<genꓸPodжapiꓸObjectᴾ>(p), two<genꓸPodжmetaꓸObjectᴾ>(p), gen.Both<genꓸPodжapiꓸObjectᴾ, itemжmetaꓸObjectᴾ>(p, i));
    fmt.Println(ptr<ж<item>, itemжmetaꓸObjectΔshape>(ref i), eq(i, i), eq(i, j));
    var (v, ok) = @as(i);
    fmt.Printf("%T %v %v\n"u8, v, ok, AreEqual(v, ((any)i.OrTypedNil())));
    func([GoFunc("main.func1")] () => {
        var x = Ꮡ(new main_item(true));
        fmt.Println(one<boxжapiꓸObjectᴾ<bool>>(x), two<boxжmetaꓸObjectᴾ<bool>>(x));
    })();
    var f = global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("PointerUnderConstraintsOfOneName.one[*PointerUnderConstraintsOfOneName.item]", [GoWrapper("one[...]")] (ж<item> ᴛ0) => one<itemжPointerUnderConstraintsOfOneName_apiꓸObjectᴾ>(ᴛ0));
    var g = global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("PointerUnderConstraintsOfOneName.two[*PointerUnderConstraintsOfOneName.item]", [GoWrapper("two[...]")] (ж<item> ᴛ0) => two<itemжmetaꓸObjectᴾ>(ᴛ0));
    fmt.Println(f(j), g(j));
    defer([GoFunc("main.func2")] () => {
        fmt.Println(recover() != nil);
    }, ref ᒐ);
    fmt.Println(two<itemжmetaꓸObjectᴾ>((ж<item>)(nil)));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
