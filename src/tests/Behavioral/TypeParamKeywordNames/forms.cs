namespace go;

using cmp = cmp_package;
using errors = errors_package;
using fmt = fmt_package;
using sort = sort_package;
using strings = strings_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial Δout conv<Δin, Δout>(Δin x, Func<Δin, Δout> f) { return f(x); }

internal static (Δobject, T) pick<Δobject, T>(Δobject o, T t) {
    o = o.ΔCopy();
    t = t.ΔCopy();

    return (o, t);
}

partial struct pair<string_, Δevent> {
    internal string_ a;
    internal Δevent b;
}

internal static pair<Δevent, string_> swap⁔<string_, Δevent>(/*this*/ pair<string_, Δevent> p) { return new pair<Δevent, string_>(p.b.ΔCopy(), p.a.ΔCopy()); }

internal static ж<pair<string_, Δevent>> set⁔<string_, Δevent>(/*this*/ ж<pair<string_, Δevent>> Ꮡp, string_ a, Δevent b) {
    ref var p = ref Ꮡp.DerefOrNull();

    ref var pᴛ1 = ref p.a;
    ref var pᴛ3 = ref p.b;
    (var pᴛ2, var pᴛ4) = (a.ΔCopy(), b.ΔCopy());
    assign(ref pᴛ1, pᴛ2);
    assign(ref pᴛ3, pᴛ4);
    return Ꮡp;
}

internal static partial (slice<Δout> res, map<Δin, ж<Δout>> m, error err) all<Δin, Δout, Δparams>(Δparams xs, Func<Δin, (Δout, error)> f)
    where Δparams : /* interface{~[]Δin} */ ISlice<Δin>, ISupportMake<Δparams>, ISliceWrap<Δparams, Δin>, new()
{
    slice<Δout> res = default;
    map<Δin, ж<Δout>> m = default;

    Δout zero = builtin.GoZero<Δout>();
    var seen = new map<Δin, bool>(len(xs));
    m = new map<Δin, ж<Δout>>{};
    var queue = new channel<Δin>(len(xs));
    var zeroʗ1 = zero;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("all[...].func1")] (Δout y, error) add(Δin x) {
        Δout y = builtin.GoZero<Δout>();
        (y, var errΔ1) = f(x);
        if (errΔ1 != nil) {
            return (zeroʗ1.ΔCopy(), errΔ1);
        }
        return (y, default);
    }
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        if (seen[x]) {
            continue;
        }
        seen[x] = true;
        queue.ᐸꟷ(x.ΔCopy());
        var (y, errΔ2) = add(x);
        if (errΔ2 != nil) {
            return (default, default, fmt.Errorf("%v: %w"u8, (x.ΔCopy()).OrTypedNilOf(), errΔ2));
        }
        var p = Ꮡ(y.ΔCopy());
        m[x] = p;
        res = append(res, y.ΔCopy());
    }
    if (len(res) == 0) {
        res = append(res, zero.ΔCopy());
    }
    close(queue);
    return (res, m, default);
}

internal static partial @string kinds<Δobject>(any v) {
    switch (v.type()) {
    case {} Δx when Δx._<Δobject>(out var x, []): {
        x = x.ΔCopy();
        return fmt.Sprintf("object %v"u8, (x).OrTypedNilOf());
    }
    case {} Δx when Δx._<slice<Δobject>>(out var x, []): {
        return fmt.Sprintf("objects %d"u8, len(x));
    }
    case {} Δx when Δx._ᶠ<Func<Δobject>>(out var x, ""): {
        return fmt.Sprintf("func %v"u8, (x()).OrTypedNilOf());
    }}
    var (_, ok) = v._<map<@string, Δobject>>(ᐧ, []); if (ok) {
        return "map";
    }
    return "other";
}

partial interface number<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int64 | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

internal static Δparams /*total*/ sum<Δparams>(params variadic<Δparams> xsʗp)
    where Δparams : /* number */ IAdditionOperators<Δparams, Δparams, Δparams>, ISubtractionOperators<Δparams, Δparams, Δparams>, IMultiplyOperators<Δparams, Δparams, Δparams>, IDivisionOperators<Δparams, Δparams, Δparams>, IIncrementOperators<Δparams>, IDecrementOperators<Δparams>, IUnaryNegationOperators<Δparams, Δparams>, IEqualityOperators<Δparams, Δparams, bool>, IComparisonOperators<Δparams, Δparams, bool>, new()
{
    Δparams total = builtin.GoZero<Δparams>();
    var xs = xsʗp.sslice();

    foreach (var (_, x) in range(xs)) {
        total += x;
    }
    return total + builtin.ConvertToType<Δparams>(1);
}

partial interface stringer {
    @string String();
}

partial struct id /*num:nint*/;

internal static @string String(this id i) { return fmt.Sprintf("#%d"u8, (nint)i); }

internal static partial @string join<Δevent>(slice<Δevent> es)
    where Δevent : stringer
{
    var parts = new slice<@string>(0, len(es));
    foreach (var (_, e) in range(es)) {
        parts = append(parts, e.String());
    }
    return strings.Join(parts, ",");
}

partial interface setter<Δbase> {
    //  Type constraints: *Δbase
    // Derived operators: none
    void Set(@string _);
}

partial struct conf {
    internal @string v;
}

internal static void Set(this ref conf c, @string s) { c.v = s; }

internal static partial Δbase build<Δbase, ΔrefΔsetter>(@string s)
    /* where Δref : setter[Δbase] (erased: Δref renders as ж<Δbase>) */
    where ΔrefΔsetter : struct, setterΔshape<ж<Δbase>, Δbase>
{
    ref var b = ref heap(builtin.GoZero<Δbase>(), out var Ꮡb);
    ΔrefΔsetter.Set(Ꮡb, s);
    return b.ΔCopy();
}

partial interface ordered<Δlock> {
    bool Less(Δlock _);
}

internal static bool Less(this id i, id o) { return i < o; }

internal static partial Δlock smallest<Δlock>(params variadic<Δlock> xsʗp)
    where Δlock : ordered<Δlock>
{
    var xs = xsʗp.slice();

    var best = xs[0].ΔCopy();
    foreach (var (_, vᴛ1) in range(xs[1..])) {
        var x = vᴛ1.ΔCopy();

        if (x.Less(best)) {
            best = x;
        }
    }
    return best;
}

partial struct list<Δobject> {
    internal ж<node<Δobject>> head;
    internal nint size;
}

partial struct node<Δobject> {
    internal Δobject value;
    internal ж<node<Δobject>> next;
}

internal static void push<Δobject>(this ref list<Δobject> l, Δobject v) { (l.head, l.size) = (Ꮡ(new node<Δobject>(v.ΔCopy(), l.head)), l.size + 1); }

internal static partial void each<Δobject>(this ref list<Δobject> l, Func<nint, Δobject, bool> yield) {
    nint i = 0;
    for (var n = l.head; n != nil; n = n.next) {
        if (!yield(i, n.value)) {
            return;
        }
        i++;
    }
}

partial struct named<Δis, Δoperator>
    where Δis : /* cmp.Ordered */ IAdditionOperators<Δis, Δis, Δis>, IEqualityOperators<Δis, Δis, bool>, IComparisonOperators<Δis, Δis, bool>, new()
{
    /*embed*/ internal list<Δoperator> list;
    internal map<Δis, Δoperator> names;
}

internal static void put<Δis, Δoperator>(this ref named<Δis, Δoperator> n, Δis k, Δoperator v)
    where Δis : /* cmp.Ordered */ IAdditionOperators<Δis, Δis, Δis>, IEqualityOperators<Δis, Δis, bool>, IComparisonOperators<Δis, Δis, bool>, new()
{
    v = v.ΔCopy();

    if (n.names == nil) {
        n.names = new map<Δis, Δoperator>();
    }
    n.names[k] = v.ΔCopy();
    n.list.push(v);
}

internal static slice<Δis> keys<Δis, Δoperator>(this ref named<Δis, Δoperator> n)
    where Δis : /* cmp.Ordered */ IAdditionOperators<Δis, Δis, Δis>, IEqualityOperators<Δis, Δis, bool>, IComparisonOperators<Δis, Δis, bool>, new()
{
    var keys = slice<Δis>([]);
    foreach (var (k, _) in n.names) {
        keys = append(keys, k);
    }
    var keysʗ1 = keys;
    sort.Slice(keys, [GoFunc("(*named[...]).keys.func1")] (nint i, nint j) => cmp.Less(keysʗ1[i], keysʗ1[j]));
    return keys;
}

internal delegate Δout fn<Δin, Δout>(Δin _);
internal static fn<Δin, Δout> then<Δin, Δout>(this fn<Δin, Δout> f, fn<Δout, Δout> g) { return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("fn[...].then.func1")] (Δin x) => g(f(x)); }

partial interface source<Δout> {
    (Δout, bool) next();
}

partial struct counter {
    internal nint n;
}

internal static (nint, bool) next(this ref counter c) {
    c.n++;
    return (c.n, c.n < 4);
}

internal static partial slice<Δout> /*all*/ drain<Δout>(source<Δout> s) {
    slice<Δout> all = default;

    for (var (v, ok) = s.next(); ok; (v, ok) = s.next()) {
        all = append(all, v.ΔCopy());
    }
    return all;
}

internal static partial void forms() {
    fmt.Println(conv(3, [GoFunc("forms.func1")] @string (nint i) => fmt.Sprint(i, "!")), conv<@string, nint>((@string)"abc", [GoFunc("forms.func2")] (@string s) => len(s)));
    var (ᴛ1, ᴛ2) = pick((@string)"o", 2.5D);
    fmt.Println(ᴛ1, ᴛ2);
    ref var p = ref heap<pair<nint, @string>>(new pair<nint, @string>(1, "b"), out var Ꮡp);
    fmt.Printf("%v %+v %T\n"u8, p.swap(), Ꮡp.set(2, (@string)"c").OrTypedNil(), p);
    var (res, m, err) = all(slice<nint>([3, 1, 3]), [GoFunc("forms.func3")] (@string, error) (nint i) => (strings.Repeat("x", i), default));
    fmt.Println(res, len(m), m[3].Value, err);
    (_, _, err) = all(slice<@string>(["q"]), [GoFunc("forms.func4")] (nint, error) (@string _Δp0) => (0, errors.New("no")));
    fmt.Println(err);
    fmt.Println(kinds<nint>((nint)1), kinds<nint>(slice<nint>([1])), kinds<@string>([GoFunc("forms.func5")] @string () => "f"), kinds<nint>(new map<@string, nint>{}), kinds<nint>((@string)"s"));
    fmt.Println(sum<nint>(1, 2), sum(1.5D), sum<int64>(), join(slice<id>([1, 2])), build<conf, confжsetterΔshape>("set").v, smallest((id)3, (id)1, (id)2));
    list<@string> l = default;
    l.push((@string)"a");
    l.push((@string)"b");
    // for i, v := range l.each
    var rangeᴛ1 = new golib.RangeFuncState();
    l.each([GoFunc("forms-range1")] (nint i, @string v) => {
        rangeᴛ1.Enter();
        fmt.Print(i, v, " ");
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    named<@string, float64> n = new(nil);
    n.put((@string)"z", (float64)1D);
    n.put((@string)"a", (float64)2D);
    fmt.Println(n.keys(), n.size, n.head.value, n.names);
    var f = new fn<nint, @string>([GoFunc("forms.func6")] (nint i) => fmt.Sprint(i)).then(new fn<@string, @string>(strings.ToUpper)).then([GoFunc("forms.func7")] (@string s) => s + s);
    fmt.Println(f(7), drain<nint>(new counterжsource(Ꮡ(new counter()))));
    fmt.Printf("%T %T %T\n"u8, l, n, (f).OrTypedNilFunc());
}

} // end main_package
