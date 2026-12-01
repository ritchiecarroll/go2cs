namespace go;

using fmt = fmt_package;
using ꓸꓸꓸA = variadic<main_package.A>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct A {
    public array<nint> Arr = new(2);
}

public static nint First(this A a) {
    a = a.ΔClone();

    return a.Arr[0];
}

public static void Show(this A a, @string label) {
    a = a.ΔClone();

    fmt.Println(label, a.Arr);
}

public static nint PtrFirst(this ref A a) { return a.Arr[0]; }

partial struct B {
    /*embed*/ public A A;
    internal nint n;
}

partial interface F {
    nint First();
}

partial struct Plain {
    internal nint x;
}

public static nint First(this Plain p) { return p.x; }

internal static F kept;
internal static any keptAny;

internal static void take(F f) { kept = f; }

internal static void takeAny(any x) { keptAny = x; }

partial struct Holder {
    internal F f;
}

partial struct H {
    internal A a;
}

partial struct NA /*[2]nint*/;

public static nint First(this NA a) {
    a = a.Clone();

    return a[0];
}

internal static void vm(params variadic<array<nint>> xsʗp) {
    var xs = xsʗp.sslice();

    xs[0][0] = -1;
}

internal static void vs(params ꓸꓸꓸA xsʗp) {
    var xs = xsʗp.sslice();

    foreach (var i in range(len(xs))) {
        xs[i].Arr[0] = -1;
    }
}

internal static F get(this ref H h) { return h.a.ΔClone(); }

internal static void assertions() {
    any j = array<nint>([1, 2]);
    var k = j._<array<nint>>();
    k[1] = 7;
    fmt.Println("assert:", j, k.Clone());

    var (k2, ok) = j._<array<nint>>(ᐧ);
    k2[0] = 8;
    fmt.Println("comma-ok:", j, k2.Clone(), ok);

    switch (j.type()) {
    case array<nint> v: {
        v = v.Clone();
        v[0] = 9;
        fmt.Println("type-switch:", j, v.Clone());
        break;
    }}

    any s = new A(array<nint>([1, 2]));
    var sa = s._<A>();
    sa.Arr[0] = 5;
    fmt.Println("assert struct:", s, sa.ΔClone());

    var xs = slice<any>([array<nint>([1, 2]), new A(array<nint>([3, 4]))]);
    foreach (var (_, x) in range(xs)) {
        switch (x.type()) {
        case array<nint> v: {
            v = v.Clone();
            v[0] = 6;
            break;
        }
        case A v: {
            v = v.ΔClone();
            v.Arr[0] = 6;
            break;
        }}
    }
    foreach (var (_, x) in range(xs)) {
        var (a, okΔ1) = x._<array<nint>>(ᐧ); if (okΔ1) {
            a[1] = 6;
        }
    }
    fmt.Println("range []any:", xs);

    var m = new map<@string, any>{["a"] = array<nint>([1, 2])};
    var ma = m["a"]._<array<nint>>();
    ma[0] = 4;
    fmt.Println("map value:", m, ma.Clone());

    var fresh = ((any)array<nint>([1, 2]))._<array<nint>>();
    fresh[0] = 3;
    fmt.Println("assert fresh:", fresh);
}

internal static void methodValues() {
    var a = new A(array<nint>([1, 2]));
    var recvʗ1 = a.ΔClone();
    
    var aʗ1 = a;
    var f = () => recvʗ1.First();
    a.Arr[0] = 10;
    fmt.Println("method value:", f(), a.First());

    var b = new B(new A(array<nint>([1, 2])), 0);
    var recvʗ2 = b.ΔClone();
    
    var bʗ1 = b;
    var g = () => recvʗ2.First();
    b.Arr[0] = 10;
    fmt.Println("promoted method value:", g(), b.First());

    var pa = Ꮡ(new A(array<nint>([1, 2])));
    var recvʗ3 = (~pa).ΔClone();
    
    var paʗ1 = pa;
    var h = () => recvʗ3.First();
    pa.Arr[0] = 10;
    fmt.Println("method value through pointer:", h(), pa.First());

    var na = new NA(new nint[]{1, 2}.array());
    var recvʗ4 = na.Clone();
    
    var naʗ1 = na;
    var fa = () => recvʗ4.First();
    na[0] = 9;
    fmt.Println("named-array method value:", fa(), na.First());

    var q = Ꮡ(new A(array<nint>([1, 2])));
    
    var qʗ1 = q;
    var pf = () => qʗ1.PtrFirst();
    q.Arr[0] = 10;
    fmt.Println("pointer-receiver method value:", pf());
}

internal static void interfaceConversions() {
    var a = new A(array<nint>([1, 2]));
    F f = a.ΔClone();
    a.Arr[0] = 10;
    fmt.Println("iface assign:", f.First(), a.First());

    F f2 = default;
    f2 = a.ΔClone();
    a.Arr[0] = 11;
    fmt.Println("iface reassign:", f2.First());

    take(a.ΔClone());
    a.Arr[0] = 12;
    fmt.Println("iface argument:", kept.First());

    var fs = slice<F>([a.ΔClone()]);
    a.Arr[0] = 13;
    fmt.Println("iface element:", fs[0].First());

    var hh = Ꮡ(new H(new A(array<nint>([1, 2]))));
    var r = hh.get();
    hh.a.Arr[0] = 14;
    fmt.Println("iface return:", r.First());

    var ch = new channel<F>(1);
    ch.ᐸꟷ(a.ΔClone());
    a.Arr[0] = 15;
    fmt.Println("iface send:", (ᐸꟷ(ch)).First());

    kept = a.ΔClone();
    a.Arr[0] = 17;
    fmt.Println("iface package var:", kept.First());

    var mf = new map<@string, F>{["k"] = a.ΔClone()};
    a.Arr[0] = 18;
    fmt.Println("iface map element:", mf["k"].First());

    var hf = new Holder(f: a.ΔClone());
    a.Arr[0] = 19;
    fmt.Println("iface field:", hf.f.First());

    var af = array<F>([a.ΔClone()]);
    a.Arr[0] = 20;
    fmt.Println("iface array element:", af[0].First());

    any x = a.ΔClone();
    a.Arr[0] = 16;
    fmt.Println("any assign:", x);

    takeAny(a.ΔClone());
    a.Arr[0] = 21;
    fmt.Println("any argument:", keptAny);

    var xa = slice<any>([a.ΔClone()]);
    a.Arr[0] = 22;
    fmt.Println("any element:", xa[0]);

    var xe = (any)a.ΔClone();
    var af2 = ((F)a.ΔClone());
    a.Arr[0] = 23;
    fmt.Println("explicit any:", xe, af2.First());

    var na = new NA(new nint[]{1, 2}.array());
    var nf = ((F)na.Clone());
    var ne = (any)na.Clone();
    na[0] = 7;
    fmt.Println("explicit named array:", nf.First(), ne._<NA>()[0]);

    takeAny((any)a.ΔClone());
    a.Arr[0] = 24;
    fmt.Println("explicit any argument:", keptAny);

    var p = new Plain(1);
    F pf = p;
    p.x = 2;
    fmt.Println("iface plain:", pf.First());
}

internal static void variadicArgs() {
    var a = array<nint>([1, 2]);
    vm(a.Clone());
    fmt.Println("variadic element:", a);

    var s = new A(array<nint>([1, 2]));
    vs(s.ΔClone(), s.ΔClone());
    fmt.Println("variadic struct elements:", s);

    var xs = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2);
    vm(xs.ꓸꓸꓸ);
    fmt.Println("variadic spread:", xs);
}

internal static void deferArgs() {
    GoFrame ᒐ = default;
    try {
        ref var a = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡa);
        defer(ᴛ1 => fmt.Println("defer array arg:", ᴛ1), a.Clone(), ref ᒐ);
        ref var s = ref heap<A>(new A(array<nint>([1, 2])), out var Ꮡs);
        defer(ᴛ1 => fmt.Println("defer struct arg:", ᴛ1), s.ΔClone(), ref ᒐ);
        var sʗ1 = s;
        defer((ᴛ0, ᴛ1) => ᴛ0.Show(ᴛ1), sʗ1.ΔClone(), (@string)"defer value receiver:", ref ᒐ);
        a[0] = 9;
        s.Arr[0] = 9;
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

partial struct AE {
    /*embed*/ public A A;
}

public static nint Report(this A a) {
    a = a.ΔClone();

    fmt.Println("defer result receiver:", a.Arr);
    return 0;
}

public static void ShowAll(this A a, params ꓸꓸꓸstring labelsʗp) {
    var labels = labelsʗp.slice();
    a = a.ΔClone();

    fmt.Println(labels, a.Arr);
}

public static void Send(this A a, channel<array<nint>> ch) {
    a = a.ΔClone();

    ch.ᐸꟷ(a.Arr.Clone());
}

public static void SendAll(this A a, channel<array<nint>> ch, params ꓸꓸꓸnint _ʗp) {
    a = a.ΔClone();

    ch.ᐸꟷ(a.Arr.Clone());
}

internal static partial void deferGoReceivers() {
    GoFrame ᒐ = default;
    try {
        ref var s = ref heap<A>(new A(array<nint>([1, 2])), out var Ꮡs);
        var pv = Ꮡ(new AE(new A(array<nint>([3, 4]))));
        var sʗ1 = s;
        defer(ᴛ0 => ᴛ0.Report(), sʗ1.ΔClone(), ref ᒐ);
        var sʗ2 = s;
        defer((ᴛ0, ᴛ1) => ᴛ0.ShowAll(ᴛ1), sʗ2.ΔClone(), (@string)"defer variadic receiver:", ref ᒐ);
        var pvʗ1 = pv;
        defer((ᴛ0, ᴛ1) => ᴛ0.Show(ᴛ1), pvʗ1.Value.A.ΔClone(), (@string)"defer promoted through a pointer:", ref ᒐ);
        var ch = new channel<array<nint>>(3, ChanCargo.Of(null, new nint[] { 2 }));
        var sʗ3 = s;
        goǃ((ᴛ0, ᴛ1) => ᴛ0.Send(ᴛ1), sʗ3.ΔClone(), ch);
        var sʗ4 = s;
        goǃ((ᴛ0, ᴛ1) => ᴛ0.SendAll(ᴛ1), sʗ4.ΔClone(), ch);
        var pvʗ2 = pv;
        goǃ((ᴛ0, ᴛ1) => ᴛ0.Send(ᴛ1), pvʗ2.Value.A.ΔClone(), ch);
        s.Arr[0] = 9;
        pv.Arr[0] = 9;
        var got = new map<array<nint>, bool>{};
        foreach (var _ᴛ1 in range(3)) {
            got[ᐸꟷ(ch)] = true;
        }
        fmt.Println("go receivers:", got[array<nint>([1, 2])], got[array<nint>([3, 4])], len(got));
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void goArgs() {
    ref var a = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡa);
    var done = new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 2 }));
    var start = new channel<bool>(0);
    var doneʗ1 = done;
    var startʗ1 = start;
    goǃ([GoFunc("goArgs.func1")] ([GoArrayDims(2)] array<nint> v) => {
        v = v.Clone();
        ᐸꟷ(startʗ1);
        doneʗ1.ᐸꟷ(v.Clone());
    }, a.Clone());
    a[0] = 9;
    close(start);
    var evalᴛ1 = ᐸꟷ(done);
    fmt.Println("go arg:", evalᴛ1);
}

partial struct Tick /*[1]nint*/;

internal static array<Tick> ticks = new(2);

public static @string String(this Tick t) {
    t = t.Clone();

    ticks[1][0]++;
    return fmt.Sprint("t", t[0]);
}

internal static array<nint> bumped = new(2);

internal static nint bump() {
    bumped[0] = 7;
    return 1;
}

partial struct Counter {
    internal array<nint> hits = new(2);
}

public static @string String(this ref Counter c) {
    c.hits[0]++;
    return "counter";
}

partial struct bumpErr {
}

internal static array<nint> errArr = new(2);

internal static @string Error(this bumpErr _) {
    errArr[0]++;
    return "bump";
}

internal static void fmtArgs() {
    var a = array<nint>([1, 2]);
    fmt.Println("fmt exempt:", a);
    var s = new A(array<nint>([1, 2]));
    fmt.Printf("fmt exempt %v %d\n"u8, s, len(a));

    ticks.Assign(new Tick[]{new nint[]{1}.array(), new nint[]{5}.array()}.array());
    fmt.Println("fmt refused method:", ticks.Clone());

    var c = Ꮡ(new Counter());
    fmt.Println("fmt refused other operand:", c.OrTypedNil(), c.hits.Clone());
    error e = new bumpErr();
    fmt.Println("fmt refused error operand:", e, errArr.Clone());

    var evalᴛ1 = bump();
    fmt.Println("fmt refused call:", bumped.Clone(), evalᴛ1);
}

partial struct Cell<T> {
    public T V;
}

partial struct A2 /*[2]nint*/;

partial struct CellPair {
    public Cell<A2> C;
    public Cell<array<nint>> D;
}

internal static void genericInstances() {
    var m = new map<@string, Cell<array<nint>>>{};
    var x = new Cell<array<nint>>(array<nint>([1, 2]));
    m["k"] = x.ΔClone();
    var y = m["k"].ΔClone();
    y.V[0] = 9;
    fmt.Println("generic instance, map:", x, m["k"], y);

    var n = new map<@string, Cell<A2>>{};
    var xn = new Cell<A2>(new A2(new nint[]{3, 4}.array()));
    n["k"] = xn.ΔClone();
    var yn = n["k"].ΔClone();
    yn.V[1] = 9;
    fmt.Println("generic instance, named array:", xn, n["k"], yn);

    var p = new CellPair(new Cell<A2>(new A2(new nint[]{5, 6}.array())), new Cell<array<nint>>(array<nint>([7, 8])));
    var q = p.ΔClone();
    (q.C.V[0], q.D.V[0]) = (0, 0);
    fmt.Println("generic instance in a field:", p, q);
}

internal static void forClauseArrays() {
    slice<Func<array<nint>>> fs = default;
    for (var aᴛ1 = array<nint>([0, 0]); aᴛ1[0] < 3; aᴛ1[0]++) {
        ref var a = ref heap<array<nint>>(out var Ꮡa);
        a = aᴛ1.Clone();
        var aʗ1 = a;
        fs = append(fs, [GoFunc("forClauseArrays.func1")] () => aʗ1.Clone());
        a[1] = a[0] * 10;
        aᴛ1 = a.Clone();
    }
    fmt.Print("for clause, closures:");
    foreach (var (_, f) in range(fs)) {
        fmt.Print(" ", f());
    }
    fmt.Println();
}

internal static void main() {
    assertions();
    methodValues();
    interfaceConversions();
    variadicArgs();
    deferArgs();
    deferGoReceivers();
    goArgs();
    fmtArgs();
    genericInstances();
    forClauseArrays();
}

} // end main_package
