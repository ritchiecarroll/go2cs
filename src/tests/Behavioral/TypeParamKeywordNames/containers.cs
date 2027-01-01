namespace go;

using fmt = fmt_package;
using iter = iter_package;
using maps = maps_package;
using slices = slices_package;
using Δsync = sync_package;
using System.Runtime.CompilerServices;

partial class main_package {
// type alias[Δin any] = map[string]Δin
partial interface either<Δin, Δout> {
    (Δin, bool) Left();
    (Δout, bool) Right();
}

partial struct left<Δin, Δout> {
    internal Δin v;
}

internal static (Δin, bool) Left<Δin, Δout>(this left<Δin, Δout> l) { return (l.v.ΔCopy(), true); }

internal static (Δout o, bool) Right<Δin, Δout>(this left<Δin, Δout> l) {
    Δout o = builtin.GoZero<Δout>();

    return (o, default);
}

partial struct tree<Δobject> {
    internal ж<tree<Δobject>> l, r;
    internal Δobject v;
}

internal static iter.Seq<Δobject> walk<Δobject>(this ж<tree<Δobject>> Ꮡt) {
    return [GoFunc("(*tree[...]).walk.func1")] (Func<Δobject, bool> yield) => {
        Ꮡt.push(yield);
    };
}

internal static partial bool push<Δobject>(this ж<tree<Δobject>> Ꮡt, Func<Δobject, bool> yield) {
    ref var t = ref Ꮡt.DerefOrNull();

    return Ꮡt == nil || t.l.push(yield) && yield(t.v) && t.r.push(yield);
}

internal partial struct local_row<Δparams, Δout> /*dyn*/ {
    internal Δparams key;
    internal Δout val;
}

internal partial struct local_cells<Δparams, Δout> /*dyn*/ {
    internal Δparams @in;
    internal Δout @out;
}

internal static partial @string local<Δparams, Δout>(slice<Δparams> xs, Func<Δparams, Δout> f) {
    ref var rows = ref heap<slice<local_row<Δparams, Δout>>>(slice<local_row<Δparams, Δout>>([]), out var Ꮡrows);
    ref var cells = ref heap<slice<local_cells<Δparams, Δout>>>(slice<local_cells<Δparams, Δout>>([]), out var Ꮡcells);
    ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        Ꮡwg.Add(1);
        goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("local[...].func1")] (Δparams xΔ1) => { GoFrame ᒐ = default; try {
            xΔ1 = xΔ1.ΔCopy();
            defer(Ꮡwg.Done, ref ᒐ);
            Ꮡmu.Lock();
            defer(Ꮡmu.Unlock, ref ᒐ);
            var evalᴛ1 = f(xΔ1);
            Ꮡrows.ValueSlot = append(Ꮡrows.ValueSlot, new local_row<Δparams, Δout>(xΔ1.ΔCopy(), evalᴛ1));
            var evalᴛ2 = f(xΔ1);
            Ꮡcells.ValueSlot = append(Ꮡcells.ValueSlot, new local_cells<Δparams, Δout>(xΔ1.ΔCopy(), evalᴛ2));
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, x.ΔCopy());
    }
    Ꮡwg.Wait();
    var xsʗ1 = xs;
    slices.SortFunc(rows, [GoFunc("local[...].func2")] (local_row<Δparams, Δout> a, local_row<Δparams, Δout> b) => {
        b = b.ΔClone();
        return slices.Index(xsʗ1, a.key) - slices.Index(xsʗ1, b.key);
    });
    return fmt.Sprintf("%+v %d %T"u8, rows, len(cells), rows[0].ΔClone());
}

partial struct set<Δlock> /*map[Δlock, EmptyStruct]*/;

internal static set<Δlock> add<Δlock>(this set<Δlock> s, params variadic<Δlock> vsʗp) {
    var vs = vsʗp.sslice();

    foreach (var (_, vᴛ1) in range(vs)) {
        var v = vᴛ1.ΔCopy();

        s[v] = new EmptyStruct();
    }
    return s;
}

internal static slice<Δlock> sorted<Δlock>(this set<Δlock> s, Func<Δlock, Δlock, nint> less) {
    return slices.SortedFunc(maps.Keys<set<Δlock>, Δlock, EmptyStruct>(s), less);
}

partial struct vec<Δfixed> /*[]Δfixed*/
    where Δfixed : /* ~float64 | ~int */ IAdditionOperators<Δfixed, Δfixed, Δfixed>, ISubtractionOperators<Δfixed, Δfixed, Δfixed>, IMultiplyOperators<Δfixed, Δfixed, Δfixed>, IDivisionOperators<Δfixed, Δfixed, Δfixed>, IIncrementOperators<Δfixed>, IDecrementOperators<Δfixed>, IUnaryNegationOperators<Δfixed, Δfixed>, IEqualityOperators<Δfixed, Δfixed, bool>, IComparisonOperators<Δfixed, Δfixed, bool>, new();
internal static Δfixed /*sum*/ dot<Δfixed>(this vec<Δfixed> v, vec<Δfixed> w)
    where Δfixed : /* ~float64 | ~int */ IAdditionOperators<Δfixed, Δfixed, Δfixed>, ISubtractionOperators<Δfixed, Δfixed, Δfixed>, IMultiplyOperators<Δfixed, Δfixed, Δfixed>, IDivisionOperators<Δfixed, Δfixed, Δfixed>, IIncrementOperators<Δfixed>, IDecrementOperators<Δfixed>, IUnaryNegationOperators<Δfixed, Δfixed>, IEqualityOperators<Δfixed, Δfixed, bool>, IComparisonOperators<Δfixed, Δfixed, bool>, new()
{
    Δfixed sum = builtin.GoZero<Δfixed>();

    foreach (var i in range(len(v))) {
        sum += v[i] * w[i];
    }
    return sum;
}

internal static string_ sub<string_, Δobject>(string_ s, Δobject x)
    where string_ : /* ~[]Δobject */ ISlice<Δobject>, ISupportMake<string_>, ISliceWrap<string_, Δobject>, new()
{
    return builtin.subslice<string_, Δobject>(s, slices.Index(s, x));
}

internal static nint text<string_>(string_ s)
    where string_ : /* ~string | ~[]byte */ IByteSeq<string_, byte>, new()
{ return len(s[1..]) + (nint)s[0]; }

internal static void chans<Δevent>(/*<-*/channel<Δevent> @in, channel/*<-*/<Δevent> @out) {
    foreach (var e in @in) {
        @out.ᐸꟷ(e.ΔCopy());
    }
    close(@out);
}

partial struct cache<Δin, Δout> {
    /*embed*/ public sync_package.Mutex Mutex;
    internal map<Δin, Δout> m;
    internal Func<Δin, (Δout, error)> load;
}

internal static partial (Δout v, error err) get<Δin, Δout>(this ж<cache<Δin, Δout>> Ꮡc, Δin k) { Δout v = builtin.GoZero<Δout>(); error err = default; GoFrame ᒐ = default; try {
    k = k.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.of(cache<Δin, Δout>.ᏑMutex).Lock();
    defer(Ꮡc.of(cache<Δin, Δout>.ᏑMutex).Unlock, ref ᒐ);
    var (vΔ1, ok) = c.m[k, ꟷ].ΔCopy(); if (ok) {
        (v, err) = (vΔ1, default); goto ᒐdone;
    }
    defer([GoFunc("(*cache[...]).get.func1")] () => {
        var r = recover(); if (r != nil) {
            err = fmt.Errorf("load %v: %v"u8, (k.ΔCopy()).OrTypedNilOf(), r);
        }
    }, ref ᒐ);
    (v, err) = c.load(k); if (err == nil) {
        if (c.m == nil) {
            c.m = new map<Δin, Δout>();
        }
        c.m[k] = v.ΔCopy();
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (v, err); }

partial interface namer {
    @string Name();
}
partial struct click {
    internal @string n;
}

internal static @string Name(this click c) { return c.n; }

partial struct bus<Δevent>
    where Δevent : namer
{
    internal slice<Action<Δevent>> hs;
}

internal static void on<Δevent>(this ref bus<Δevent> b, Action<Δevent> h)
    where Δevent : namer
{ b.hs = append(b.hs, h); }
internal static partial @string emit<Δevent>(this ref bus<Δevent> b, Δevent e)
    where Δevent : namer
{
    e = e.ΔCopy();

    foreach (var (_, h) in range(b.hs)) {
        h(e);
    }
    return e.Name();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string abcˢ = "abc"u8;

internal static partial void containers() {
    either<nint, @string> e = new left<nint, @string>(5);
    var (ᴛ1, ᴛ2) = e.Left();
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = e.Right();
    fmt.Println(ᴛ3, ᴛ4);
    var (l, ok) = e._<left<nint, @string>>(ᐧ); if (ok) {
        fmt.Printf("%T %v\n"u8, l, l);
    }
    fmt.Println(new map<@string, nint>{["a"] = 1});
    var t = Ꮡ(new tree<@string>(v: "m", l: Ꮡ(new tree<@string>(v: "a")), r: Ꮡ(new tree<@string>(v: "z"))));
    fmt.Println(slices.Collect(t.walk()));
    fmt.Println(local(slice<@string>(["b", "a"]), [GoFunc("containers.func1")] nint (@string s) => (nint)s[0]));
    fmt.Println(new set<nint>(new map<nint, EmptyStruct>{}).add(3, 1, 2).sorted([GoFunc("containers.func2")] (nint a, nint bΔ1) => a - bΔ1), new vec<float64>(new float64[]{1D, 2D}.slice()).dot(new vec<float64>(new float64[]{3D, 4D}.slice())), new vec<nint>(new nint[]{1}.slice()).dot(new vec<nint>(new nint[]{2}.slice())));
    fmt.Println(sub(slice<nint>([1, 2, 3]), (nint)2), text(abcˢ), text(slice<byte>("abc"u8)));
    var (@in, @out) = (new channel<nint>(2), new channel<nint>(2));
    @in.ᐸꟷ(1);
    @in.ᐸꟷ(2);
    close(@in);
    chans(@in.AsRecvOnly(), @out.AsSendOnly());
    foreach (var v in @out) {
        fmt.Print(v, " ");
    }
    ref var c = ref heap<cache<@string, nint>>(new cache<@string, nint>(load: [GoFunc("containers.func3")] (@string s) => {
        if (s == "p"u8) {
            throw panic("boom");
        }
        return (len(s), default);
    }
    ), out var Ꮡc);
    var (ᴛ5, ᴛ6) = Ꮡc.get(abcˢ);
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = Ꮡc.get((@string)"p");
    fmt.Println(ᴛ7, ᴛ8);
    var get = Ꮡc.get;
    var (ᴛ9, ᴛ10) = get("abc");
    fmt.Println(ᴛ9, ᴛ10);
    var b = new bus<click>();
    b.on([GoFunc("containers.func4")] (click cΔ1) => {
        fmt.Print("clicked ", cΔ1.n, "; ");
    });
    fmt.Println(b.emit(new click("x")));
    var f = text<@string>;
    fmt.Println(f("zz"));
}

} // end main_package
