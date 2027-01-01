namespace go;

using fmt = fmt_package;
using sort = sort_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal partial struct mix_key<T> /*dyn*/ {
    internal nint n;
}

internal partial struct mix_keys<T> /*[]mix_key<T>*/;

internal partial struct mix_table<T> /*map[mix_key<T>, @string]*/;

[GoLocalName("visit")] internal delegate bool mix_visit<T>(mix_key<T> _Δp0);

internal partial interface mix_seen<T> /*dyn*/ {
    bool Seen(mix_key<T> _Δp0);
}

internal partial struct mix_anon<T> /*dyn*/ {
    internal mix_key<T> k;
    internal nint n;
}

internal partial struct mix_func_r<T> /*dyn*/ {
    internal mix_key<T> k;
}

internal static partial slice<any> mix<T>(T v) {
    v = v.ΔCopy();

    // type alias = key
    // type tees = []T
    // type ptr = *key

    var anon = new mix_anon<T>(new mix_key<T>(1), 2);
    var list = slice<mix_key<T>>([new(3), new(1), new(2)]);
    var byKey = new map<mix_key<T>, nint>{[new(1)] = 1, [new(2)] = 2};
    var t = new mix_table<T>(new map<mix_key<T>, @string>{[new(1)] = "one"});
    var listʗ1 = list;
    sort.Slice(list, [GoFunc("mix[...].func1")] (nint i, nint j) => listʗ1[i].n < listʗ1[j].n);

    mix_visit<T> f = [GoFunc("mix[...].func2")] (mix_key<T> k) => k == (new mix_key<T>(1));
    var ptrs = slice<ж<mix_key<T>>>([Ꮡ(list, 0), Ꮡ(new mix_key<T>(9))]);
    mix_seen<T> iface = default;
    [GoFunc("mix[...].func3")] mix_func_r<T> /*r*/ pick(mix_key<T> k) {
        mix_func_r<T> r = default;
        r.k = k;
        return r;
    }
    var arr = array<mix_key<T>>([new(5), new(6)]);
    var ch = new channel<mix_key<T>>(2);
    ch.ᐸꟷ(new mix_key<T>(7));
    ch.ᐸꟷ(new mix_key<T>(8));
    close(ch);
    nint sum = 0;
    foreach (var k in ch) {
        sum += k.n;
    }
    var tt = slice<T>([v.ΔCopy(), v.ΔCopy()]);
    ж<mix_key<T>> pk = Ꮡ(new mix_key<T>(3));
    tt = appendꓸꓸꓸ(tt, ((slice<T>)default));
    any x = ((mix_keys<T>)list);
    var (_, isKeys) = x._<mix_keys<T>>(ᐧ);
    var (_, isSlice) = x._<slice<mix_key<T>>>(ᐧ);
    var evalᴛ1 = len(list);
    var evalᴛ2 = f(new mix_key<T>(1));
    var evalᴛ3 = f(list[1]);
    var evalᴛ4 = iface == nil;
    var evalᴛ5 = pick(new mix_key<T>(4));
    return slice<any>([anon.k, anon.n, evalᴛ1, list[0], byKey[new mix_key<T>(2)], t[new mix_key<T>(1)], evalᴛ2, evalᴛ3, ptrs[1].n, evalᴛ4,
        evalᴛ5.k == new mix_key<T>(4), arr[1], len(arr), sum, isKeys, isSlice, anon, @new<mix_key<T>>().n, new mix_key<T>(1) == new mix_key<T>(1), len(tt), pk.n]);
}

partial struct op<T> {
    internal Func<T, @string> run;
}

internal partial struct all_result<T> /*dyn*/ {
    internal @string text;
    internal error err;
}

internal static partial slice<@string> /*out*/ all<T>(this op<T> o, params variadic<T> vsʗp) {
    slice<@string> @out = default;
    var vs = vsʗp.sslice();

    var results = new slice<all_result<T>>(0, len(vs));
    var oʗ1 = o;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("op[...].all.func1")] all_result<T> /*res*/ work(T v) { all_result<T> res = default; GoFrame ᒐ = default; try {
        v = v.ΔCopy();
        defer([GoFunc("op[...].all.func1.1")] () => {
            var r = recover(); if (r != nil) {
                res = new all_result<T>(err: fmt.Errorf("failed: %v"u8, r));
            }
        }, ref ᒐ);
        res = new all_result<T>(text: oʗ1.run(v)); goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return res; }
    foreach (var (_, v) in range(vs)) {
        results = append(results, work(v));
    }
    foreach (var i in range(len(results))) {
        var r = Ꮡ(results, i); if (r.err != nil) {
            @out = append(@out, r.err.Error());
        } else {
            @out = append(@out, r.text);
        }
    }
    return @out;
}

internal static void usesMain() {
    fmt.Println(mix<nint>(1).ꓸꓸꓸ);
    var evalᴛ1 = mix((@string)"a");
    var evalᴛ2 = mix((@string)"b");
    var evalᴛ3 = AreEqual(evalᴛ1[0], evalᴛ2[0]);
    var evalᴛ4 = mix((@string)"a");
    var evalᴛ5 = mix<nint>(1);
    var evalᴛ6 = AreEqual(evalᴛ4[0], evalᴛ5[0]);
    var evalᴛ7 = mix((@string)"a");
    var evalᴛ8 = mix((@string)"a");
    var evalᴛ9 = AreEqual(evalᴛ7[16], evalᴛ8[16]);
    var evalᴛ10 = mix((@string)"a");
    var evalᴛ11 = mix<nint>(1);
    fmt.Println(evalᴛ3, evalᴛ6, evalᴛ9, AreEqual(evalᴛ10[16], evalᴛ11[16]));
    var evalᴛ12 = mix<nint>(1);
    var evalᴛ13 = mix((@string)"a");
    fmt.Printf("%T %T\n"u8, evalᴛ12[0], evalᴛ13[16]);
    fmt.Println(new op<nint>([GoFunc("usesMain.func1")] (nint i) => fmt.Sprint(10 / i)).all(1, 0, 5));
}

} // end main_package
