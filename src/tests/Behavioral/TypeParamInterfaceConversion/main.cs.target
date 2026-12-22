namespace go;

using errors = errors_package;
using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

partial interface namer {
    @string Name();
}

partial interface namer2 {
    @string Name();
    nint Extra();
}

partial interface embeds :
    namer
{
    nint Extra();
}

partial struct V {
    internal nint n;
}

public static @string Name(this V v) { return fmt.Sprint("v", v.n); }
public static nint Extra(this V v) { return v.n; }

partial struct P {
    internal nint n;
}

public static @string Name(this ж<P> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return "nil-p";
    }
    return fmt.Sprint("p", p.n);
}
public static nint Extra(this ref P p) { return 9; }

partial struct N /*num:nint*/;

public static @string String(this N n) { return fmt.Sprint("n", (nint)n); }

partial struct S {
    internal @string s;
}

public static @string String(this S s) { return "s:"u8 + s.s; }

public static void Set(this ref S s, @string v) { s.s = v; }

partial struct E {
    internal @string msg;
}

public static @string Error(this E e) { return "e:"u8 + e.msg; }

internal partial interface show_T /*dyn*/ {
    @string String();
}

internal static partial @string show<T>(T v)
    where T : show_T
{
    v = v.ΔCopy();

    fmt.Stringer s = ((any)(v).OrTypedNilOf())?._<fmt.Stringer>();
    return s.String();
}

internal partial interface join_T /*dyn*/ {
    @string String();
}

internal static @string join<T>(slice<T> vs)
    where T : join_T
{
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    foreach (var (_, vᴛ1) in range(vs)) {
        var v = vᴛ1.ΔCopy();

        Ꮡb.WriteString(((fmt.Stringer)((any)(v).OrTypedNilOf())?._<fmt.Stringer>()).String());
        Ꮡb.WriteString(";");
    }
    return b.String();
}

internal partial interface many_T /*dyn*/ {
    @string String();
}

internal static slice<fmt.Stringer> many<T>(params variadic<T> vsʗp)
    where T : many_T
{
    var vs = vsʗp.sslice();

    var @out = slice<fmt.Stringer>([]);
    foreach (var (_, v) in range(vs)) {
        @out = append(@out, (fmt.Stringer)(((any)(v.ΔCopy()).OrTypedNilOf())?._<fmt.Stringer>()));
    }
    return @out;
}

internal static partial @string assign<T>(T v)
    where T : namer2
{
    v = v.ΔCopy();

    namer n = ((any)(v).OrTypedNilOf())?._<namer>();
    return n.Name();
}

internal static partial @string @explicit<T>(T v)
    where T : namer2
{
    v = v.ΔCopy();

    return ((namer)((any)(v).OrTypedNilOf())?._<namer>()).Name();
}

internal static namer ret<T>(T v)
    where T : namer2
{
    v = v.ΔCopy();

    return ((any)(v).OrTypedNilOf())?._<namer>();
}

internal static partial @string take(namer n) { return n.Name(); }

internal static partial @string arg<T>(T v)
    where T : namer2
{
    v = v.ΔCopy();

    return take(((any)(v).OrTypedNilOf())?._<namer>());
}

internal partial struct elems_holder<T> /*dyn*/ {
    internal namer n;
}

internal static partial @string elems<T>(T v)
    where T : namer2
{
    v = v.ΔCopy();

    var s = slice<namer>([((any)(v.ΔCopy()).OrTypedNilOf())?._<namer>(), ((any)(v.ΔCopy()).OrTypedNilOf())?._<namer>()]);
    var m = new map<@string, namer>{["k"] = ((any)(v.ΔCopy()).OrTypedNilOf())?._<namer>()};
    var c = new channel<namer>(1);
    c.ᐸꟷ(((any)(v.ΔCopy()).OrTypedNilOf())?._<namer>());
    var h = new elems_holder<T>(n: ((any)(v.ΔCopy()).OrTypedNilOf())?._<namer>());
    return s[1].Name() + m["k"].Name() + (ᐸꟷ(c)).Name() + h.n.Name();
}

internal static partial (namer, nint) multi<T>(T v)
    where T : namer2
{
    v = v.ΔCopy();

    return (((any)(v.ΔCopy()).OrTypedNilOf())?._<namer>(), v.Extra());
}

partial struct box<T>
    where T : namer2
{
    internal T v;
}

internal static namer get<T>(this box<T> b)
    where T : namer2
{ return ((any)(b.v.ΔCopy()).OrTypedNilOf())?._<namer>(); }

internal partial interface asErr_T /*dyn*/ {
    @string Error();
}

internal static error asErr<T>(T v)
    where T : asErr_T
{
    v = v.ΔCopy();

    return ((any)(v).OrTypedNilOf())?._<error>();
}

internal static namer toNamer<T>(T v)
    where T : namer2
{
    v = v.ΔCopy();

    return ((namer)((any)(v).OrTypedNilOf())?._<namer>());
}

internal static partial void ifaceArg() {
    namer2 b = default;
    fmt.Println(ret(b) == nil, toNamer(b) == nil);
    b = new V(14);
    fmt.Println(ret(b).Name(), toNamer(b).Name());
}

partial struct Mode /*@string*/;

public static @string String(this Mode m) { return "mode:"u8 + ((@string)m); }

partial interface stringer<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string String();
}

internal static partial @string termAssign<T>(T t)
    where T : stringer<T>, IByteSeq<T, byte>, new()
{
    fmt.Stringer s = ((any)(t).OrTypedNilOf())?._<fmt.Stringer>();
    return s.String();
}

internal static fmt.Stringer termReturn<T>(T t)
    where T : stringer<T>, IByteSeq<T, byte>, new()
{ return ((any)(t).OrTypedNilOf())?._<fmt.Stringer>(); }

internal static partial @string termExplicit<T>(T t)
    where T : stringer<T>, IByteSeq<T, byte>, new()
{ return ((fmt.Stringer)((any)(t).OrTypedNilOf())?._<fmt.Stringer>()).String(); }

internal static namer control<T>(T v)
    where T : embeds
{
    v = v.ΔCopy();

    return v;
}

partial interface setter :
    fmt.Stringer
{
    void Set(@string _);
}

internal static partial fmt.Stringer reset<T>(T v)
    where T : setter
{
    v = v.ΔCopy();

    v.Set("z");
    return v;
}

internal static void main() {
    fmt.Println(show((N)1), show(new S("a")));
    fmt.Println(join(slice<N>([2, 3])));
    foreach (var (_, s) in range(many(new S("b"), new S("c")))) {
        fmt.Print(s.String(), " ");
    }
    fmt.Println();
    fmt.Println(assign(new V(1)), assign<Pжnamer2ᴾ>(Ꮡ(new P(2))), @explicit(new V(3)), @explicit<Pжnamer2ᴾ>(Ꮡ(new P(4))));
    fmt.Println(ret(new V(5)).Name(), ret<Pжnamer2ᴾ>(Ꮡ(new P(6))).Name());
    ж<P> np = default;
    fmt.Println(ret<Pжnamer2ᴾ>(np).Name(), ret<Pжnamer2ᴾ>(np) == nil, arg<Pжnamer2ᴾ>(np));
    fmt.Println(arg(new V(7)), arg<Pжnamer2ᴾ>(Ꮡ(new P(8))));
    fmt.Println(elems(new V(9)), elems<Pжnamer2ᴾ>(Ꮡ(new P(10))));
    var (n, x) = multi(new V(11));
    fmt.Println(n.Name(), x);
    fmt.Println(new box<V>(new V(12)).get().Name());
    var err = asErr(new E("x"));
    fmt.Println(err, errors.Is(err, err));
    fmt.Println(control(new V(13)).Name(), control<Pжembedsᴾ>(np).Name());
    fmt.Println(reset<Sжsetterᴾ>(Ꮡ(new S("y"))).String());
    ifaceArg();
    fmt.Println(termAssign((Mode)(@string)"a"), termReturn((Mode)(@string)"b").String(), termExplicit((Mode)(@string)"c"));
}

} // end main_package
