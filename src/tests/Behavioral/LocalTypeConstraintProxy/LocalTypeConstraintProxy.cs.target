namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Namer {
    @string Name();
}

partial struct @base {
    internal @string n;
}

internal static @string Name(this ref @base b) { return b.n; }

internal static partial @string one<T>(T x)
    where T : Namer
{ return x.Name(); }

partial interface Lesser<T> {
    bool Less(T _);
}

partial struct node<T> {
    internal nint rank;
}

internal static partial bool Less<T>(this ref node<T> n, ж<T> other) {
    var evalᴛ1 = rankOf(other.OrTypedNil());
    return n.rank < evalᴛ1;
}

internal static Func<any, nint> rankOf;

internal static partial T smaller<T>(T a, T b)
    where T : Lesser<T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (a.Less(b)) {
        return a;
    }
    return b;
}

internal partial struct first_item /*dyn*/ {
    /*embed*/ internal ж<@base> @base;
}

internal static partial @string first() {
    var f = global::go.golib.GoFuncValue.Of<Func<ж<first_item>, @string>>("go2cs/LocalTypeConstraintProxy.one[*go2cs/LocalTypeConstraintProxy.item] ж<first_item>", [GoWrapper("one[...]")] (ж<first_item> ᴛ0) => one<first_itemжNamerᴾ>(ᴛ0));
    return f(Ꮡ(new first_item(Ꮡ(new @base("first value"))))) + " / "u8 + one<first_itemжNamerᴾ>(Ꮡ(new first_item(Ꮡ(new @base("first call")))));
}

internal partial struct second_item /*dyn*/ {
    /*embed*/ internal ж<@base> @base;
}

internal static partial @string second() {
    var f = global::go.golib.GoFuncValue.Of<Func<ж<second_item>, @string>>("go2cs/LocalTypeConstraintProxy.one[*go2cs/LocalTypeConstraintProxy.item] ж<second_item>", [GoWrapper("one[...]")] (ж<second_item> ᴛ0) => one<second_itemжNamerᴾ>(ᴛ0));
    return f(Ꮡ(new second_item(Ꮡ(new @base("second value"))))) + " / "u8 + one<second_itemжNamerᴾ>(Ꮡ(new second_item(Ꮡ(new @base("second call")))));
}

internal partial struct third_ranked /*dyn*/ {
    /*embed*/ internal ж<node<third_ranked>> node;
    internal @string label;
}

internal static partial @string third() {
    rankOf = [GoFunc("third.func1")] (any x) => x._<ж<third_ranked>>().rank;
    var a = Ꮡ(new third_ranked(Ꮡ(new node<third_ranked>(2)), "two"));
    var b = Ꮡ(new third_ranked(Ꮡ(new node<third_ranked>(1)), "one"));
    var pick = global::go.golib.GoFuncValue.Of<Func<ж<third_ranked>, ж<third_ranked>, ж<third_ranked>>>("go2cs/LocalTypeConstraintProxy.smaller[*go2cs/LocalTypeConstraintProxy.ranked] ж<third_ranked>", [GoWrapper("smaller[...]")] (ж<third_ranked> ᴛ0, ж<third_ranked> ᴛ1) => ((ж<third_ranked>)(smaller<third_rankedжLesser>(ᴛ0, ᴛ1))));
    var evalᴛ1 = ((ж<third_ranked>)(smaller<third_rankedжLesser>(a, b)));
    var evalᴛ2 = pick(b, a);
    return evalᴛ1.label + " "u8 + evalᴛ2.label;
}

partial struct val /*num:nint*/;

internal static bool Less(this val v, val other) { return v < other; }

internal static partial @string fourth() {
    var pick = smaller<val>;
    return fmt.Sprint(pick(9, 4), smaller<val>(3, 8));
}

internal static void main() {
    fmt.Println(first());
    fmt.Println(second());
    fmt.Println(third());
    fmt.Println(fourth());
}

} // end main_package
