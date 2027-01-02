global using box = object;

namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸbool = variadic<bool>;

partial class main_package {

partial struct quad /*[4]nint*/;

partial struct item {
    internal nint n;
    internal array<@string> tags = new(2);
}

internal delegate error named();

partial struct fail {
}

internal static @string Error(this fail _) { return "fail"; }

internal static partial void @catch(@string label, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("catch.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(label, "panics:", r);
        }
    }, ref ᒐ);

    f();
    fmt.Println(label, "returned");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void arrays() {
    var m = new map<@string, any>{["id"] = array<byte>(16, [1]), ["sum"] = array<byte>(32, [2])};
    var (id, isID) = m["sum"]._<array<byte>>(ᐧ, 16);
    fmt.Println(isID, len(id));
    var (sum, isSum) = m["sum"]._<array<byte>>(ᐧ, 32);
    fmt.Println(isSum, sum[0], len(sum));

    any v = array<nint>([1, 2, 3]);

    {
        var (a, okΔ1) = v._<array<nint>>(ᐧ, 4); if (!okΔ1) {
            fmt.Println("not [4]int", a);
        }
    }

    {
        var (a, okΔ2) = v._<array<nint>>(ᐧ, 3); if (okΔ2) {
            a[0] = 9;
            fmt.Println("[3]int", a.Clone(), v);
        }
    }

    var vʗ1 = v;
    @catch("v.([4]int)", [GoFunc("arrays.func1")] () => {
        fmt.Println(vʗ1._<array<nint>>(4));
    });
    var vʗ2 = v;
    @catch("v.([3]int)", [GoFunc("arrays.func2")] () => {
        fmt.Println(vʗ2._<array<nint>>(3));
    });
    var vʗ3 = v;
    @catch("v.(string)", [GoFunc("arrays.func3")] () => {
        fmt.Println(vʗ3._<@string>());
    });

    var (pair, ok) = v.AsGoType(typeof(array<any>))._<array<any>>(ᐧ, 2);
    fmt.Println(pair.Clone(), ok);
    (var grid, ok) = v._<array<array<@string>>>(ᐧ, 2, 3);
    fmt.Printf("%q %v\n"u8, grid, ok);
    (var items, ok) = v._<array<item>>(ᐧ, 2);
    fmt.Printf("%q %v\n"u8, items[1].tags, ok);

    any q = new quad(new nint[]{1, 2, 3, 4}.array());
    var (_, isArray) = q._<array<nint>>(ᐧ, 4);
    var (_, isQuad) = q._<quad>(ᐧ);
    fmt.Println(isArray, isQuad);

    any empty = default;
    (var none, ok) = empty._<array<bool>>(ᐧ, 2);
    fmt.Println(none, ok);
    var emptyʗ1 = empty;
    @catch("nil.([2]bool)", [GoFunc("arrays.func4")] () => {
        fmt.Println(emptyʗ1._<array<bool>>(2));
    });
}

internal partial struct nested_type /*dyn*/ {
    internal array<nint> a = new(3);
}

internal partial struct nested_typeᴛ1 /*dyn*/ {
    internal array<nint> a = new(2);
}

internal static partial void nested() {
    [GoFunc("nested.func1")] void report(@string name, params ꓸꓸꓸbool gotʗp) {
        var got = gotʗp.slice();
        fmt.Println(name, got);
    }

    any g = new array<nint>[]{array<nint>(4, [1]), array<nint>(4, [2])}.array();
    var (_, a) = g._<array<array<nint>>>(ᐧ, 2, 4);
    var (_, b) = g._<array<array<nint>>>(ᐧ, 2, 3);
    var (_, c) = g._<array<array<nint>>>(ᐧ, 3, 4);
    report("[2][4]int", a, b, c);

    any s = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2, 3])}.slice(), 3);
    (_, a) = s._<slice<array<nint>>>(ᐧ, 3);
    (_, b) = s._<slice<array<nint>>>(ᐧ, 2);
    report("[][3]int", a, b);

    s = GoReflect.WithElemDims(new array<nint>[]{}.slice(), 3);
    (_, a) = s._<slice<array<nint>>>(ᐧ, 3);
    (_, b) = s._<slice<array<nint>>>(ᐧ, 2);
    report("empty [][3]int", a, b);

    s = (slice<array<nint>>(default)).OrTypedNil(3L);
    (_, a) = s._<slice<array<nint>>>(ᐧ, 3);
    (_, b) = s._<slice<array<nint>>>(ᐧ, 2);
    report("nil [][3]int", a, b);

    s = (slice<slice<array<nint>>>([GoReflect.WithElemDims(new array<nint>[]{array<nint>(3, [1])}.slice(), 3)])).OrTypedNil(3L);
    (_, a) = s._<slice<slice<array<nint>>>>(ᐧ, 3);
    (_, b) = s._<slice<slice<array<nint>>>>(ᐧ, 2);
    report("[][][3]int", a, b);

    s = slice<slice<nint>>([[1], [2]]);
    (_, a) = s._<slice<slice<nint>>>(ᐧ);
    report("[][]int", a);

    any p = Ꮡ(array<nint>([1, 2, 3]));
    (_, a) = p._<ж<array<nint>>>(ᐧ, 3);
    (_, b) = p._<ж<array<nint>>>(ᐧ, 2);
    report("*[3]int", a, b);

    p = ж<array<nint>>.NilBoxOfDims(3L);
    (_, a) = p._<ж<array<nint>>>(ᐧ, 3);
    (_, b) = p._<ж<array<nint>>>(ᐧ, 2);
    report("nil *[3]int", a, b);

    any mv = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>(3, [1])}, 3);
    (_, a) = mv._<map<@string, array<nint>>>(ᐧ, 3);
    (_, b) = mv._<map<@string, array<nint>>>(ᐧ, 2);
    report("map[string][3]int", a, b);

    mv = GoReflect.WithMapKeyDims(new map<array<nint>, bool>{}, 2);
    (_, a) = mv._<map<array<nint>, bool>>(ᐧ, keyDims: [2]);
    (_, b) = mv._<map<array<nint>, bool>>(ᐧ, keyDims: [3]);
    report("map[[2]int]bool", a, b);

    mv = GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<nint>, array<nint>>{[array<nint>(2, [1])] = array<nint>(3, [2])}, 3), 2);
    (_, a) = mv._<map<array<nint>, array<nint>>>(ᐧ, keyDims: [2], 3);
    (_, b) = mv._<map<array<nint>, array<nint>>>(ᐧ, keyDims: [2], 2);
    (_, c) = mv._<map<array<nint>, array<nint>>>(ᐧ, keyDims: [3], 3);
    report("map[[2]int][3]int", a, b, c);

    any ch = new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 3 }));
    (_, a) = ch._ᶜʰ<channel<array<nint>>>(ᐧ, [GoChanDir.Both], dims: [3]);
    (_, b) = ch._ᶜʰ<channel<array<nint>>>(ᐧ, [GoChanDir.Both], dims: [2]);
    report("chan [3]int", a, b);

    any st = new nested_type(array<nint>([1, 2, 3]));
    (_, a) = st._<nested_type>(ᐧ);
    (_, b) = st._<nested_typeᴛ1>(ᐧ);
    report("struct{ a [3]int }", a, b);

    @catch("[][3]int", [GoFunc("nested.func2")] () => {
        fmt.Println((((any)GoReflect.WithElemDims(new array<nint>[]{array<nint>(3, [1])}.slice(), 3))._<slice<array<nint>>>(2)).OrTypedNil(2L));
    });
    @catch("*[3]int", [GoFunc("nested.func3")] () => {
        fmt.Println(((any)Ꮡ(new array<nint>(3)))._<ж<array<nint>>>(2).OrTypedNil(2L));
    });
    @catch("map[string][3]int", [GoFunc("nested.func4")] () => {
        fmt.Println((((any)GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 3))._<map<@string, array<nint>>>(2)).OrTypedNil(2L));
    });
}

internal static @string switches(any v) {
    switch (v.type()) {
    case array<nint> x when x.Length == 2: {
        x = x.Clone();
        return fmt.Sprint("[2]int ", x);
    }
    case array<nint> x when x.Length == 3: {
        x = x.Clone();
        return fmt.Sprint("[3]int ", x);
    }
    case {} Δx when Δx._<array<array<nint>>>(out var x, 2, 2): {
        x = x.Clone();
        return fmt.Sprint("[2][2]int ", x);
    }
    case {} Δx when Δx._<array<array<nint>>>(out var x, 2, 3): {
        x = x.Clone();
        return fmt.Sprint("[2][3]int ", x);
    }
    case {} Δx when Δx._<slice<array<nint>>>(out var x, 2): {
        return fmt.Sprint("[][2]int ", len(x));
    }
    case {} Δx when Δx._<slice<array<nint>>>(out var x, 3): {
        return fmt.Sprint("[][3]int ", len(x));
    }
    case {} Δx when Δx._<ж<array<nint>>>(out var x, 2): {
        return fmt.Sprint("*[2]int ", x.Value[1]);
    }
    case {} Δx when Δx._<ж<array<nint>>>(out var x, 3): {
        return fmt.Sprint("*[3]int ", x.Value[1]);
    }
    case {} ᴛ0 when ᴛ0._<map<@string, array<nint>>>(out var _, 2):
    case {} ᴛ1 when ᴛ1._<map<@string, array<nint>>>(out var _, 3): {
        var x = v;
        return fmt.Sprintf("map %d"u8, len(x._<map<@string, array<nint>>>(3)));
    }
    case {} Δx when Δx._<map<array<nint>, bool>>(out var x, keyDims: [2]): {
        return "map[[2]int]bool";
    }
    case {} Δx when Δx._<map<array<nint>, bool>>(out var x, keyDims: [3]): {
        return "map[[3]int]bool";
    }}

    return "none";
}

internal static partial void funcs() {
    any f = [GoFunc("funcs.func1")] error () => new fail();
    var (_, a) = f._ᶠ<Func<any>>(ᐧ);
    var (_, b) = f._ᶠ<Func<error>>(ᐧ);
    var (_, c) = f._ᶠ<named>(ᐧ);
    fmt.Println("func() error", a, b, c);

    any g = [GoFunc("funcs.func2")] (any _Δp0) => {
    };
    (_, a) = g._ᶠ<Action<error>>(ᐧ);
    (_, b) = g._ᶠ<Action<any>>(ᐧ);
    fmt.Println("func(any)", a, b);

    any n = new named([GoFunc("funcs.func3")] () => default);
    (_, a) = n._ᶠ<named>(ᐧ);
    (_, b) = n._ᶠ<Func<error>>(ᐧ);
    fmt.Println("named", a, b);

    any s = [GoFunc("funcs.func4")] [return: GoSigDims("func()([2])")] array<bool> ([GoArrayDims(3)] array<nint> _Δp0) => array<bool>(2, [true]);
    (_, a) = s._ᶠ<Func<array<nint>, array<bool>>>(ᐧ, "func([3])([2])");
    (_, b) = s._ᶠ<Func<array<nint>, array<bool>>>(ᐧ, "func([4])([2])");
    (_, c) = s._ᶠ<Func<array<nint>, array<bool>>>(ᐧ, "func([3])([1])");
    fmt.Println("func([3]int) [2]bool", a, b, c);

    switch (s.type()) {
    case {} ΔfΔ1 when ΔfΔ1._ᶠ<Func<array<nint>, array<bool>>>(out var fΔ1, "func([4])([2])"): {
        fmt.Println("func([4]int) [2]bool");
        break;
    }
    case {} ΔfΔ1 when ΔfΔ1._ᶠ<Func<array<nint>, array<bool>>>(out var fΔ1, "func([3])([2])"): {
        fmt.Println("func([3]int) [2]bool", fΔ1(new nint[]{}.array(3)));
        break;
    }}

    var sʗ1 = s;
    @catch("s.(func([4]int) [2]bool)", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("funcs.func5")] () => {
        fmt.Println(sʗ1._ᶠ<Func<array<nint>, array<bool>>>("func([4])([2])")(new nint[]{}.array(4)));
    });
    var fʗ1 = f;
    @catch("f.(func() any)", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("funcs.func6")] () => {
        fmt.Println(fʗ1._ᶠ<Func<any>>()());
    });

    foreach (var (_, v) in range(new any[]{f, g, n, [GoFunc("funcs.func7")] any () => (nint)1, [GoFunc("funcs.func8")] (error _Δp0) => {
    }, ((Func<error>)(default)).OrTypedNilFunc()}.slice())) {
        switch (v.type()) {
        case {} Δx when Δx._ᶠ<Func<any>>(out var x): {
            fmt.Println("func() any", x());
            break;
        }
        case {} Δx when Δx._ᶠ<Action<error>>(out var x): {
            x(default);
            fmt.Println("func(error)");
            break;
        }
        case {} Δx when Δx._ᶠ<Action<any>>(out var x): {
            x(default);
            fmt.Println("func(any)");
            break;
        }
        case {} Δx when Δx._ᶠ<Func<error>>(out var x): {
            fmt.Println("func() error", x == nil);
            break;
        }
        case {} Δx when Δx._ᶠ<named>(out var x): {
            fmt.Println("named", x());
            break;
        }}
    }
}

internal static (T, bool) @as<T, Tᴀ>(any v)
    where Tᴀ : IGoArrayDims
{
    var (t, ok) = v._<T>(ᐧ, Tᴀ.Dims);
    return (t.ΔCopy(), ok);
}

private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }
private sealed class ᴀ4 : IGoArrayDims { public static nint[] Dims { get; } = [4]; }

internal static bool kind<T, Tᴀ>(any v)
    where Tᴀ : IGoArrayDims
{
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<T>(out var _, Tᴀ.Dims): {
        return true;
    }}

    return false;
}

private sealed class ᴀ2_2 : IGoArrayDims { public static nint[] Dims { get; } = [2, 2]; }

internal static void deep() {
    box b = (GoReflect.WithElemKeyDims(slice<slice<map<array<nint>, ж<array<nint>>>>>([default, GoReflect.WithElemKeyDims(slice<map<array<nint>, ж<array<nint>>>>([default, GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<nint>, ж<array<nint>>>{[array<nint>(2, [1])] = Ꮡ(array<nint>([4, 5, 6]))}, 3), 2)]), 2)]), 2)).OrTypedNil(3L);
    var (_, a) = b._<slice<slice<map<array<nint>, ж<array<nint>>>>>>(ᐧ, keyDims: [2], 3);
    var (_, c) = b._<slice<slice<map<array<nint>, ж<array<nint>>>>>>(ᐧ, keyDims: [2], 4);
    var (_, d) = b._<slice<slice<map<array<nint>, ж<array<nint>>>>>>(ᐧ, keyDims: [1], 3);
    fmt.Println("deep", a, c, d);
    any keyed = GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<nint>, array<nint>>{}, 3), 2);
    var keyedʗ1 = keyed;
    @catch("map[[2]int][3]int", [GoFunc("deep.func1")] () => {
        fmt.Println((keyedʗ1._<map<array<nint>, array<nint>>>(keyDims: [1], 3)).OrTypedNilKeyDims([1L], 3L));
    });

    any p = array<ж<array<nint>>>([default, Ꮡ(array<nint>(3, [1]))]);
    (_, a) = p._<array<ж<array<nint>>>>(ᐧ, 2, 3);
    (_, c) = p._<array<ж<array<nint>>>>(ᐧ, 2, 2);
    (var q, d) = p._<array<ж<array<nint>>>>(ᐧ, 3, 3);
    fmt.Println("[2]*[3]int", a, c, d, len(q));

    any n = new quad[]{new nint[]{1}.array(4), new nint[]{2}.array(4)}.array();
    (_, a) = n._<array<quad>>(ᐧ, 2);
    (var m, c) = n._<array<quad>>(ᐧ, 3);
    fmt.Println("[2]quad", a, c, m);
}

internal static void generic() {
    var (_, a) = @as<Func<any>, ᴀnone>([GoFunc("generic.func1")] error () => default);
    var (_, b) = @as<Func<error>, ᴀnone>([GoFunc("generic.func2")] error () => default);
    fmt.Println(a, b, kind<Func<any>, ᴀnone>([GoFunc("generic.func3")] error () => default), kind<Func<error>, ᴀnone>([GoFunc("generic.func4")] error () => default));

    var (x, isFour) = @as<array<nint>, ᴀ4>(array<nint>([1, 2, 3]));
    var (y, isThree) = @as<array<nint>, ᴀ3>(array<nint>([1, 2, 3]));
    fmt.Println(x.Clone(), isFour, y.Clone(), isThree, kind<array<nint>, ᴀ4>(new nint[]{}.array(3)), kind<array<nint>, ᴀ3>(new nint[]{}.array(3)), kind<array<array<nint>>, ᴀ2_2>(new array<nint>[]{}.array(2, () => new(3))));
    var (z, isInt) = @as<nint, ᴀnone>((nint)5);
    var (e, isError) = @as<error, ᴀnone>(new fail());
    fmt.Println(z, isInt, e, isError);
}

partial struct holder<T> {
    internal T v;
}

internal static T get<T>(this holder<T> h) { return h.v.ΔCopy(); }

internal static any first<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{ return (new slice<T>(2, () => GoArrayZero.Of<T, Tᴀ>())[0].ΔCopy()).OrTypedNilOf(); }

internal static any twoOf<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{ return new slice<T>(2, () => GoArrayZero.Of<T, Tᴀ>()); }

internal static partial void zeros() {
    [GoFunc("zeros.func1")] void report(@string name, any vΔ1) {
        var (a, okΔ1) = vΔ1._<array<nint>>(ᐧ, 3);
        fmt.Println(name, a, okΔ1, vΔ1._<array<nint>>(3));
    }

    var ch = new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 3 }));
    close(ch);
    report("closed receive", ᐸꟷ(ch));
    var (v, open) = ᐸꟷ(ch, ꟷ);
    report("comma-ok receive", v.Clone());

    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var w): {
        report("select receive", w.Clone());
        break;
    }}

    report("generic field", new holder<array<nint>>().get());
    report("generic element", first<array<nint>, ᴀ3>());
    var (rows, ok) = twoOf<array<nint>, ᴀ3>()._<slice<array<nint>>>(ᐧ, 3);
    fmt.Println(open, len(rows), ok);
}

internal static any pass<T>(T f) {
    f = f.ΔCopy();

    return (f).OrTypedNilOf();
}

internal static slice<T> each<T>(params variadic<T> fsʗp) {
    var fs = fsʗp.slice();

    return fs;
}

internal static @string funcType(any v) {
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._ᶠ<Func<error>>(out var _): {
        return "func() error";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Func<any>>(out var _): {
        return "func() any";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Func<(nint, error)>>(out var _): {
        return "func() (int, error)";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Func<(any, error)>>(out var _): {
        return "func() (any, error)";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Func<Func<error>>>(out var _): {
        return "func() func() error";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Func<nint>>(out var _): {
        return "func() int";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Func<fail>>(out var _): {
        return "func() fail";
    }}

    return "none";
}

internal static partial void literals() {
    var concrete = [GoFunc("literals.func1")] error () => new fail();
    var pointer = [GoFunc("literals.func2")] error () => new failжerror(Ꮡ(new fail()));
    var wider = [GoFunc("literals.func3")] any () => (error)new fail();
    var constant = [GoFunc("literals.func4")] any () => (nint)5;
    var pair = [GoFunc("literals.func5")] (nint, error) () => (1, new fail());
    var both = [GoFunc("literals.func6")] (any, error) () => ((@string)"x", ((error)new fail()));
    var outer = [GoFunc("literals.func7")] Func<error> () => [GoFunc("literals.func7.1")] () => new failжerror(Ꮡ(new fail()));
    var own = [GoFunc("literals.func8")] () => new fail();

    foreach (var (_, v) in range(slice<any>([(concrete).OrTypedNilFunc(), (pointer).OrTypedNilFunc(), (wider).OrTypedNilFunc(), (constant).OrTypedNilFunc(), (pair).OrTypedNilFunc(), (both).OrTypedNilFunc(), (outer).OrTypedNilFunc(), (outer()).OrTypedNilFunc(), (own).OrTypedNilFunc()]))) {
        fmt.Println(funcType(v));
    }

    var (_, isError) = ((any)(pointer).OrTypedNilFunc())._ᶠ<Func<error>>(ᐧ);
    var (_, isAny) = ((any)(wider).OrTypedNilFunc())._ᶠ<Func<any>>(ᐧ);
    var (_, crossed) = ((any)(wider).OrTypedNilFunc())._ᶠ<Func<error>>(ᐧ);
    fmt.Println(isError, isAny, crossed);

    fmt.Println(funcType(pass([GoFunc("literals.func9")] error () => new failжerror(Ꮡ(new fail())))), funcType(pass([GoFunc("literals.func10")] any () => (error)new fail())));
    fmt.Println(funcType(pass([GoFunc("literals.func11")] nint () => 1)), funcType(pass([GoFunc("literals.func12")] (nint, error) () => (1, new failжerror(Ꮡ(new fail()))))));

    foreach (var (_, f) in range(each([GoFunc("literals.func13")] any () => Ꮡ(new fail()), [GoFunc("literals.func14")] any () => (nint)1))) {
        fmt.Println(funcType((f).OrTypedNilFunc()));
    }

    var field = new holder<Func<error>>(concrete);
    fmt.Println(funcType((field.v).OrTypedNilFunc()), funcType((field.get()).OrTypedNilFunc()));
}

internal static void main() {
    arrays();
    nested();

    foreach (var (_, v) in range(slice<any>([array<nint>(3, [1]), array<nint>(2, [2]), new nint[]{}.array(4), new array<nint>[]{}.array(2, () => new(3)), new array<nint>[]{}.array(2, () => new(2)), new array<nint>[]{}.array(2, () => new(4)), GoReflect.WithElemDims(new array<nint>[]{array<nint>(3, [1])}.slice(), 3), GoReflect.WithElemDims(new array<nint>[]{}.slice(), 2), GoReflect.WithElemDims(new array<nint>[]{array<nint>(4, [1])}.slice(), 4),
        Ꮡ(array<nint>(3, [1, 2])), Ꮡ(array<nint>([1, 3])), GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = new nint[]{}.array(3)}, 3), GoReflect.WithMapKeyDims(new map<array<nint>, bool>{}, 3), GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>(2, [1])] = true}, 2)]))) {
        fmt.Println(switches(v));
    }

    funcs();
    deep();
    generic();
    zeros();
    literals();
    failures();
}

} // end main_package
