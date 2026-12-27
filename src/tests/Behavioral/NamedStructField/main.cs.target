global using Alias = go.NamedStructField.lib_package.Namer;

namespace go;

using fmt = fmt_package;
using lib = NamedStructField.lib_package;
using NamedStructField;

partial class main_package {

partial struct Q {
    public @string Who;
}

partial struct Value {
    /*embed*/ public NamedStructField.lib_package.Namer Namer;
    public Q Q;
}

partial struct Pointer {
    /*embed*/ public NamedStructField.lib_package.Namer Namer;
    public ж<Q> Q;
}

partial struct Other {
    /*embed*/ public NamedStructField.lib_package.Namer Namer;
    public Q R;
}

partial struct Generic<T> {
    /*embed*/ public NamedStructField.lib_package.Namer Namer;
    public Q Q;
    public T V;
}

partial struct Below {
    /*embed*/ public Value Value;
    internal nint n;
}

partial struct Above {
    /*embed*/ public ж<Pointer> Pointer;
    internal nint n;
}

partial struct Foreign {
    /*embed*/ public NamedStructField.lib_package.Value Value;
    internal nint n;
}

partial struct ForeignPointer {
    /*embed*/ public ж<NamedStructField.lib_package.Pointer> Pointer;
    internal nint n;
}

partial struct In {
    internal @string who;
}

partial struct P {
    internal @string who;
}

partial struct Beside {
    /*embed*/ public NamedStructField.lib_package.Sealed Sealed;
    /*embed*/ public In In;
    public P P;
}

partial struct BesidePointer {
    /*embed*/ public NamedStructField.lib_package.Sealed Sealed;
    /*embed*/ public ж<In> In;
    public ж<P> P;
}

partial struct mid {
    /*embed*/ public NamedStructField.lib_package.Namer Namer;
}

partial struct Holder {
    public lib.Namer Namer;
}

partial struct Namer {
    /*embed*/ internal mid mid;
    public Holder Holder;
}

// Go method set entry for the promoted 'ΔNamer.Who()' - selected through an interface embedded
// below a struct embed of Namer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Who(this Namer recvᴛ) => recvᴛ.ΔNamer.Who();

partial struct M {
    /*embed*/ public NamedStructField.lib_package.Namer Namer;
}

public static @string Who(this M _) { return "M"; }

partial struct D {
    public @string Who;
}

partial struct E {
    /*embed*/ public D D;
}

partial struct Held {
    internal lib.Both held;
    /*embed*/ public M M;
    /*embed*/ public E E;
}

partial struct HeldPointer {
    public lib.Both Both;
    /*embed*/ public M M;
    /*embed*/ public ж<E> E;
}

partial struct HeldBeside {
    public lib.Both Both;
    /*embed*/ public M M;
    public ж<D> D;
}

partial struct HeldEmbedded {
    internal lib.Both held;
    /*embed*/ public NamedStructField.lib_package.Namer Namer;
    /*embed*/ public E E;
}

partial struct Deep {
    /*embed*/ internal mid mid;
    internal lib.Namer held;
}

partial struct aliased {
    /*embed*/ public Alias Alias;
}

partial struct DeepAlias {
    /*embed*/ internal aliased aliased;
    public lib.Namer Namer;
}

internal static partial @string who(lib.Namer n) { return n.Who(); }

internal static partial @string generic<T>(T v)
    where T : lib.Namer
{ return v.Who(); }

internal static partial void main() {
    var n = new lib.Num(S: "n");
    ref var q = ref heap<Q>(out var Ꮡq);
    q = new Q("field");

    ref var v = ref heap<Value>(new Value(n, q), out var Ꮡv);
    ref var p = ref heap<Pointer>(new Pointer(n, Ꮡq), out var Ꮡp);
    ref var o = ref heap<Other>(new Other(n, q), out var Ꮡo);
    ref var g = ref heap<Generic<nint>>(new Generic<nint>(n, q, 1), out var Ꮡg);

    fmt.Println("called:", v.Namer.Who(), p.Namer.Who(), o.Namer.Who(), g.Namer.Who());
    fmt.Println("called by pointer:", (~(Ꮡv)).Namer.Who(), (~(Ꮡp)).Namer.Who(), (~(Ꮡo)).Namer.Who(), (~(Ꮡg)).Namer.Who());
    fmt.Println("held:", who(v), who(p), who(o), who(g));
    fmt.Println("held by pointer:", who(new ValueжNamer(Ꮡv)), who(new PointerжNamer(Ꮡp)), who(new OtherжNamer(Ꮡo)), who(new GenericжNamer<nint>(Ꮡg)));
    fmt.Println("type argument:", generic(v), generic(p), generic(o));
    fmt.Println("fields:", v.Q.Who, p.Q.Who, o.R.Who, g.Q.Who);

    var fv = Ꮡv.Value.Who;
    var fp = Ꮡp.Value.Who;
    var fo = Ꮡo.Value.Who;
    fmt.Println("method values:", fv(), fp(), fo());
    var ev = ((Func<Value, @string>)((p0) => p0.Namer.Who()));
    var ep = ((Func<ж<Pointer>, @string>)([GoWrapper("(*Pointer).Who")] (p0) => builtin.wrapperRecv(p0).Value.Namer.Who()));
    fmt.Println("method expressions:", ev(v), ep(Ꮡp));

    ref var b = ref heap<Below>(out var Ꮡb);
    b = new Below(v, 1);
    ref var a = ref heap<Above>(out var Ꮡa);
    a = new Above(Ꮡp, 1);
    
    var bʗ1 = b;
    var fb = bʗ1.Who;
    fmt.Println("one level more:", b.Who(), who(b), who(new BelowжNamer(Ꮡb)), fb(), b.Q.Who);
    fmt.Println("one level more, pointer:", a.Who(), who(a), who(new AboveжNamer(Ꮡa)), a.Q.Who);

    ref var lv = ref heap<lib.Value>(out var Ꮡlv);
    lv = new lib.Value(Namer: n, Q: new lib.Q(Who: "field"));
    ref var lp = ref heap<lib.Pointer>(out var Ꮡlp);
    lp = new lib.Pointer(Namer: n, Q: Ꮡ(new lib.Q(Who: "field")));
    
    var lvʗ1 = lv;
    var flv = lvʗ1.Who;
    
    var lpʗ1 = lp;
    var flp = lpʗ1.Who;
    fmt.Println("another package's:", lv.Namer.Who(), who(lv), who(new lib_ValueжNamer(Ꮡlv)), flv(), lv.Q.Who);
    fmt.Println("another package's, pointer:", lp.Namer.Who(), who(lp), who(new lib_PointerжNamer(Ꮡlp)), flp(), lp.Q.Who);

    ref var f = ref heap<Foreign>(out var Ꮡf);
    f = new Foreign(lv, 1);
    ref var fq = ref heap<ForeignPointer>(out var Ꮡfq);
    fq = new ForeignPointer(Ꮡlp, 1);
    fmt.Println("another package's embedded:", f.Who(), who(f), who(new ForeignжNamer(Ꮡf)), f.Q.Who);
    fmt.Println("another package's pointer embedded:", fq.Who(), who(fq), who(new ForeignPointerжNamer(Ꮡfq)), fq.Q.Who);

    var i = new lib.Impl(S: "i");
    ref var s = ref heap<Beside>(new Beside(i, new In("in"), new P("p")), out var Ꮡs);
    ref var sp = ref heap<BesidePointer>(new BesidePointer(i, Ꮡ(new In("in")), Ꮡ(new P("p"))), out var Ꮡsp);
    fmt.Println("beside an embedded struct:", lib.Call(s), lib.Call(new BesideжSealed(Ꮡs)), s.who, s.P.who);
    fmt.Println("beside an embedded pointer:", lib.Call(sp), lib.Call(new BesidePointerжSealed(Ꮡsp)), sp.who, sp.P.who);

    var w = new lib.Num(S: "wrong");
    ref var e = ref heap<E>(out var Ꮡe);
    e = new E(new D("field"));
    ref var h = ref heap<Held>(out var Ꮡh);
    h = new Held(w, new M(), e);
    ref var hp = ref heap<HeldPointer>(out var Ꮡhp);
    hp = new HeldPointer(w, new M(), Ꮡe);
    ref var hb = ref heap<HeldBeside>(out var Ꮡhb);
    hb = new HeldBeside(w, new M(), Ꮡ(new D("field")));
    ref var he = ref heap<HeldEmbedded>(out var Ꮡhe);
    he = new HeldEmbedded(w, n, e);
    fmt.Println("an interface field beside:", who(h), who(hp), who(hb), who(he));
    fmt.Println("an interface field beside, pointer:", who(new HeldжNamer(Ꮡh)), who(new HeldPointerжNamer(Ꮡhp)), who(new HeldBesideжNamer(Ꮡhb)), who(new HeldEmbeddedжNamer(Ꮡhe)));
    fmt.Println("its own:", h.held.Who(), hp.Both.Who(), hb.Both.Who(), he.held.Who(), h.held.Tag());
    any boxed = h;
    fmt.Println("asserted:", boxed._<lib.Namer>().Who());

    ref var x = ref heap<Namer>(new Namer(new mid(n), new Holder(new lib.Num(S: "wrong"))), out var Ꮡx);
    fmt.Println("named as the interface:", x.Who(), who(x), who(new NamerжNamer(Ꮡx)), x.ΔNamer.Who(), x.Holder.Namer.Who());

    ref var dv = ref heap<Deep>(out var Ꮡdv);
    dv = new Deep(new mid(n), w);
    ref var da = ref heap<DeepAlias>(out var Ꮡda);
    da = new DeepAlias(new aliased(n), w);
    var (dp, dap) = (Ꮡdv, Ꮡda);
    fmt.Println("an interface field above:", dv.Who(), dp.Who(), who(dv), who(new DeepжNamer(dp)), dp.held.Who());
    fmt.Println("an interface field above, alias:", da.Who(), dap.Who(), who(da), who(new DeepAliasжNamer(dap)), dap.Namer.Who());
}

} // end main_package
