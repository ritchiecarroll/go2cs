namespace go;

using fmt = fmt_package;
using lib = ParameterizedInterfaceAdapters.lib_package;
using ParameterizedInterfaceAdapters;

partial class main_package {

partial struct duo<A, B> {
    internal A a;
    internal B b;
}

internal static A First<A, B>(this duo<A, B> d) { return d.a.ΔCopy(); }
internal static B Text<A, B>(this duo<A, B> d) { return d.b.ΔCopy(); }
internal static slice<B> Rest<A, B>(this duo<A, B> d) { return [d.b.ΔCopy()]; }
internal static void Set<A, B>(this ref duo<A, B> d, B v) { assign(ref d.b, v); }
internal static void Put<A, B>(this ref duo<A, B> d, map<A, slice<B>> m) {
    foreach (var (a, b) in m) {
        ref var dᴛ1 = ref d.a;
        ref var dᴛ3 = ref d.b;
        (var dᴛ2, var dᴛ4) = (a.ΔCopy(), b[0].ΔCopy());
        assign(ref dᴛ1, dᴛ2);
        assign(ref dᴛ3, dᴛ4);
    }
}

partial struct swap<A, B> {
    internal A a;
}

internal static (B, A) Swap<A, B>(this swap<A, B> _, A a, B b) {
    a = a.ΔCopy();
    b = b.ΔCopy();

    return (b, a);
}

internal delegate B conv<A, B>(A _);

internal static partial B Text<A, B>(this conv<A, B> f) { return f(@new<A>().ValueSlot); }

partial interface texter {
    @string Text();
}

partial interface textSetter :
    texter
{
    void Set(@string _);
}

partial interface headed<K> :
    lib.Texter
{
    K First();
}

partial interface rest<K> {
    slice<K> Rest();
}

partial interface sameSwap<X> {
    (X, X) Swap(X a, X b);
}

partial interface putter<X> {
    void Put(map<X, slice<@string>> _);
}

partial interface labeled<T, V> :
    headed<V>
{
}

internal static texter text<T>(T v) { return new duoᴠtexter<T>(new duo<T, @string>(v.ΔCopy(), "text")); }
internal static textSetter textSet<T>(T v) { return new duoжtextSetter<T>(Ꮡ(new duo<T, @string>(v.ΔCopy(), "set"))); }
internal static texter textConv<T>(@string s) { return new convᴠtexter<T>(new conv<T, @string>([GoFunc("textConv[...].func1")] (T _) => s)); }
internal static texter textArray<T>(T v) { return new duoᴠtexter<array<T>>(new duo<array<T>, @string>(array<T>(2, [v.ΔCopy()]), "array")); }
internal static headed<T> head<T>(T v) { return new duoᴠheaded<T>(new duo<T, @string>(v.ΔCopy(), "head")); }
internal static headed<array<T>> headArray<T>(T v) { return new duoᴠheaded<array<T>>(new duo<array<T>, @string>(array<T>([v.ΔCopy()]), "head array")); }
internal static rest<T> rests<T>(T v) { return new duo<bool, T>(true, v.ΔCopy()); }
internal static sameSwap<T> swapT<T>(T v) { return new swapᴠsameSwap<T>(new swap<T, T>(v.ΔCopy())); }
internal static sameSwap<slice<T>> swapSlice<T>(T v) { return new swapᴠsameSwap<slice<T>>(new swap<slice<T>, slice<T>>([v.ΔCopy()])); }
internal static putter<T> put<T>(T v) { return new duoжputter<T>(Ꮡ(new duo<T, @string>(v.ΔCopy(), "p"))); }

internal static labeled<T, V> label<T, V>(V v) { return new duoᴠlabeled<V, T>(new duo<V, @string>(v.ΔCopy(), "label")); }
internal static labeled<T, nint> labelInt<T>() { return new duoᴠlabeled<nint, T>(new duo<nint, @string>(4, "label int")); }
internal static labeled<T, nint> labelPtr<T>() { return new duoжlabeled<nint, T>(Ꮡ(new duo<nint, @string>(5, "label ptr"))); }

internal partial interface inPlace_R0 /*dyn*/ {
    @string Text();
}

internal static inPlace_R0 inPlace<T>(T v) { return new duoᴠinPlace_R0<T>(new duo<T, @string>(v.ΔCopy(), "in place")); }

internal partial interface inPlaceOver_R0<T> /*dyn*/ {
    T First();
    @string Text();
}

internal static inPlaceOver_R0<T> inPlaceOver<T>(T v) {
    return new duoᴠinPlaceOver_R0<T>(new duo<T, @string>(v.ΔCopy(), "in place over T"));
}

internal static lib.Texter farText<T>(T v) { return new lib_DuoᴠTexter<T>(new lib.Duo<T, @string>(ΔA: v.ΔCopy(), ΔB: "far")); }
internal static lib.Setter farSet<T>(T v) { return new lib_DuoжSetter<T>(Ꮡ(new lib.Duo<T, @string>(ΔA: v.ΔCopy(), ΔB: "far"))); }
internal static lib.Headed<T> farHead<T>(T v) { return new lib_DuoᴠHeaded<T>(new lib.Duo<T, @string>(ΔA: v.ΔCopy(), ΔB: "far head")); }
internal static labeled<T, bool> farLabel<T>() { return new lib_Duoᴠlabeled<bool, T>(new lib.Duo<bool, @string>(ΔA: true, ΔB: "far label")); }
internal static lib.Texter farConv<T>(@string s) { return new lib_ConvᴠTexter<T>(new lib.Conv<T, @string>([GoFunc("farConv[...].func1")] (T _) => s)); }
internal static texter farMine<T>(T v) { return new lib_Duoᴠtexter<T>(new lib.Duo<T, @string>(ΔA: v.ΔCopy(), ΔB: "far mine")); }
internal static lib.Texter mineFar<T>(T v) { return new duoᴠTexter<T>(new duo<T, @string>(v.ΔCopy(), "mine far")); }

partial interface words {
    @string Key();
}

internal partial struct localPartial_wrap<T, K> /*dyn*/ {
    /*embed*/ internal @base<K> @base;
    internal nint n;
}

internal partial struct localPartial_held<T, K> /*dyn*/ {
    /*embed*/ internal ж<duo<T, K>> duo;
}

internal partial interface localPartial_u /*dyn*/ {
    @string Key();
}

internal static partial words localPartial<T>(T v) {
    textSetter s = new localPartial_heldᴠtextSetter<T>(new localPartial_held<T, @string>(Ꮡ(new duo<T, @string>(v.ΔCopy(), "held"))));
    s.Set("held again");
    localPartial_u u = new localPartial_wrapᴠlocalPartial_u<T>(new localPartial_wrap<T, @string>(new @base<@string>("unnamed"), 2));
    fmt.Println(s.Text(), u.Key());
    return new localPartial_wrapᴠwords<T>(new localPartial_wrap<T, @string>(new @base<@string>("wrap"), 1));
}

internal static partial (@string, bool, bool) asserted<T>(T v) {
    var (t, ok) = ((any)new duo<T, @string>(v.ΔCopy(), "asserted"))._<texter>(ᐧ);
    var (_, bad) = ((any)new duo<bool, slice<T>>())._<texter>(ᐧ);
    return (t.Text(), ok, bad);
}

internal static partial void partials() {
    var t = text<nint>(1);
    fmt.Println(t.Text(), AreEqual(t, text<nint>(1)), AreEqual(t, text((@string)"1")), AreEqual(t, ((texter)new duoᴠtexter(new duo<nint, @string>(1, "text")))));
    fmt.Printf("%T %T %T\n"u8, t, text(true), textConv<nint>("c"));
    var s = textSet(2.5D);
    s.Set("set again");
    fmt.Println(s.Text(), s._<textSetter, ж<duo<float64, @string>>>().b);
    fmt.Println(textConv<nint>("conv").Text(), textArray<nint>(1).Text(), head<@string>((@string)"h").First(), headArray<nint>(3).First(), rests<@string>((@string)"r").Rest());
    var (ᴛ1, ᴛ2) = swapT<@string>((@string)"").Swap((@string)"a", (@string)"b");
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = swapSlice<nint>(1).Swap(slice<nint>([1]), slice<nint>([2]));
    fmt.Println(ᴛ3, ᴛ4);
    var p = put<nint>(3);
    p.Put(new map<nint, slice<@string>>{[9] = ["nine"]});
    var evalᴛ1 = p._<putter<nint>, headed<nint>>();
    var evalᴛ2 = evalᴛ1.Text();
    fmt.Println(p._<putter<nint>, ж<duo<nint, @string>>>().a, evalᴛ2);
    fmt.Println(label<bool, float64>(1.5D).First(), label<nint, @string>((@string)"v").Text(), labelInt<@string>().First(), labelPtr<@string>().First());
    fmt.Printf("%T %T\n"u8, label<bool, float64>(1.5D), labelPtr<@string>());
    fmt.Println(inPlace<nint>(1).Text(), inPlaceOver<nint>(2).First(), inPlaceOver((@string)"o").Text(), AreEqual(inPlaceOver<nint>(1), inPlaceOver<nint>(1)));

    var f = farSet<nint>(3);
    f.Set("far set");
    var evalᴛ3 = farText<nint>(1);
    var evalᴛ4 = evalᴛ3.Text();
    var evalᴛ5 = f.Text();
    var evalᴛ6 = farHead<nint>(2);
    var evalᴛ7 = evalᴛ6.First();
    var evalᴛ8 = farLabel<nint>();
    var evalᴛ9 = evalᴛ8.First();
    var evalᴛ10 = farConv<nint>("far conv");
    var evalᴛ11 = evalᴛ10.Text();
    fmt.Println(evalᴛ4, evalᴛ5, f._<lib.Setter, ж<lib.Duo<nint, @string>>>().ΔB, evalᴛ7, evalᴛ9, evalᴛ11);
    fmt.Println(farMine((@string)"m").Text(), mineFar<nint>(1).Text(), AreEqual(farText<nint>(1), farText<nint>(1)), AreEqual(farText<nint>(1), ((lib.Texter)new lib_DuoᴠTexter(new lib.Duo<nint, @string>(ΔA: 1, ΔB: "far")))));
    fmt.Printf("%T %T\n"u8, farText<nint>(1), farMine(true));

    var l = localPartial<nint>(1);
    fmt.Println(l.Key(), AreEqual(l, localPartial<nint>(1)), AreEqual(l, localPartial((@string)"1")));
    fmt.Printf("%T %T\n"u8, l, localPartial(true));
    var (ᴛ5, ᴛ6, ᴛ7) = asserted<nint>(1);
    fmt.Println(ᴛ5, ᴛ6, ᴛ7);
}

} // end main_package
