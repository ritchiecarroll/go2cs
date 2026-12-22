namespace go;

using errors = errors_package;
using fmt = fmt_package;
using strings = strings_package;
using time = time_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct num /*num:nint*/;

internal static nint twice(this num n) { return (nint)n * 2; }

internal static nint add(this ref num n, nint d) {
    n += ((num)d);
    return (nint)(n);
}

internal static @string join(this num n, params ꓸꓸꓸstring sʗp) {
    var s = sʗp.slice();

    return fmt.Sprint((nint)n, strings.Join(s, "+"));
}

partial struct box {
    internal nint n;
}

internal static nint twice(this ref box b) {
    b.n *= 2;
    return b.n;
}

partial struct inner {
    internal @string s;
}

internal static @string text(this inner i) { return i.s; }

partial struct outer {
    /*embed*/ internal ж<inner> inner;
}

partial interface doubler {
    nint twice();
}

partial struct getter<T> {
    internal T v;
}

internal static T Get<T>(this getter<T> g) { return g.v.ΔCopy(); }

internal partial interface get_type<T> /*dyn*/ {
    T Get();
}

internal static (T r, error err) get<T>(any x) { T r = builtin.GoZero<T>(); error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("get[...].func1")] () => {
        var (e, ok) = recover()._<error>(ᐧ); if (ok) {
            err = e;
        }
    }, ref ᒐ);
    var f = ((Func<get_type<T>, T>)((p0) => builtin.wrapperRecv(p0).Get()));
    if (x == nil) {
        (r, err) = (f(default), default); goto ᒐdone;
    }
    (r, err) = (f(x._<get_type<T>>()), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (r, err); }

internal static partial R apply<A, R>(Func<A, R> f, A a) { return f(a); }

internal partial interface interfaces_type /*dyn*/ {
    nint twice();
}

internal partial interface interfaces_typeᴛ1 /*dyn*/ :
    doubler
{
}

internal partial interface interfaces_typeᴛ2 /*dyn*/ {
    @string join(params ꓸꓸꓸstring ʗp);
}

internal partial interface interfaces_typeᴛ3 /*dyn*/ {
    @string Error();
}

internal static partial void interfaces() {
    var f = ((Func<interfaces_type, nint>)((p0) => builtin.wrapperRecv(p0).twice()));
    var b = Ꮡ(new box(4));
    var evalᴛ1 = f((num)3);
    var evalᴛ2 = f(new boxжinterfaces_type(b));
    var evalᴛ3 = ((Func<interfaces_type, nint>)((p0) => builtin.wrapperRecv(p0).twice()))((num)5);
    fmt.Println(evalᴛ1, evalᴛ2, b.n, evalᴛ3);
    var g = ((Func<interfaces_typeᴛ1, nint>)((p0) => builtin.wrapperRecv(p0).twice()));
    fmt.Println(g((num)6), g(new boxжinterfaces_typeᴛ1(b)), apply(g, (interfaces_typeᴛ1)((num)7)));
    fmt.Println(((Funcꓸꓸꓸ<interfaces_typeᴛ2, @string, @string>)((p0, p1) => builtin.wrapperRecv(p0).join(p1)))((num)8, "a", "b"));
    fmt.Println(((Func<interfaces_typeᴛ3, @string>)((p0) => builtin.wrapperRecv(p0).Error()))(errorᴠinterfaces_typeᴛ3.ᐧFrom(errors.New("oops"))));
    var fs = slice<Func<interfaces_type, nint>>([((Func<interfaces_type, nint>)((p0) => builtin.wrapperRecv(p0).twice())), f]);
    fmt.Println(fs[0]((num)1), fs[1]((num)2));
    var (ᴛ1, ᴛ2) = get<nint>(new getter<nint>(9));
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = get<@string>(new getter<@string>("g"));
    fmt.Println(ᴛ3, ᴛ4);
    var (_, err) = get<bool>(default);
    fmt.Println(err);
}

internal partial struct structs_type /*dyn*/ {
    /*embed*/ internal num num;
}

internal partial struct structs_typeᴛ1 /*dyn*/ {
    /*embed*/ internal ж<num> num;
}

internal partial struct structs_i /*dyn*/ {
    /*embed*/ internal outer outer;
}

internal partial struct structs_d /*dyn*/ {
    /*embed*/ public time_package.Duration Duration;
}

internal partial struct structs_sb /*dyn*/ {
    /*embed*/ public strings_package.Builder Builder;
}

internal partial struct structs_typeᴛ2 /*dyn*/ {
    /*embed*/ internal doubler doubler;
}

internal static partial void structs() {
    var f = ((Func<structs_type, nint>)((p0) => p0.twice()));
    fmt.Println(f(new structs_type(4)), ((Func<structs_type, nint>)((p0) => p0.twice()))(new structs_type(5)));
    var p = ((Func<ж<structs_type>, nint, nint>)((p0, p1) => builtin.wrapperRecv(p0).add(p1)));
    var s = Ꮡ(new structs_type(6));
    var evalᴛ1 = p(s, 1);
    var evalᴛ2 = ((Func<ж<structs_type>, nint>)((p0) => builtin.wrapperRecv(p0).twice()))(s);
    fmt.Println(evalᴛ1, (~s).num, evalᴛ2);
    ref var n = ref heap<num>((num)1, out var Ꮡn);
    var q = ((Func<structs_typeᴛ1, nint, nint>)((p0, p1) => p0.add(p1)));
    fmt.Println(q(new structs_typeᴛ1(Ꮡn), 4), n);
    fmt.Println(((Func<structs_i, @string>)((p0) => p0.text()))(new structs_i(new outer(Ꮡ(new inner("deep"))))));
    var h = ((Func<ж<outer>, @string>)([GoWrapper("(*outer).text")] (p0) => builtin.wrapperRecv(p0).text()));
    fmt.Println(h(Ꮡ(new outer(Ꮡ(new inner("in"))))));
    fmt.Println(((Func<structs_d, @string>)((p0) => p0.Duration.String()))(new structs_d(time.Second)));
    var sb = Ꮡ(new structs_sb());
    ((Func<ж<structs_sb>, byte, error>)((p0, p1) => builtin.wrapperRecv(p0).of(structs_sb.ᏑBuilder).WriteByte(p1)))(sb, (byte)'x');
    var w = ((Func<ж<structs_sb>, @string, (nint, error)>)((p0, p1) => builtin.wrapperRecv(p0).of(structs_sb.ᏑBuilder).WriteString(p1)));
    w(sb, "yz");
    fmt.Println(sb.of(structs_sb.ᏑBuilder).String());
    fmt.Println(((Func<structs_typeᴛ2, nint>)((p0) => p0.doubler.twice()))(new structs_typeᴛ2((num)8)));
}

internal static void main() {
    interfaces();
    structs();
}

} // end main_package
