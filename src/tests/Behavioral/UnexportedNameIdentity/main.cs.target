namespace go;

using fmt = fmt_package;
using lib = UnexportedNameIdentity.lib_package;
using mid = UnexportedNameIdentity.mid_package;
using UnexportedNameIdentity;
using ꓸꓸꓸlibꓸSealed = variadic<UnexportedNameIdentity.lib_package.Sealed>;

partial class main_package {

partial interface sealer {
    @string seal();
}

partial struct own {
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}

internal static @string seal(this own _) { return "own"; }

partial struct ownPointer {
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}

internal static @string seal(this ref ownPointer _) { return "own pointer"; }

partial struct ownOnly {
    /*embed*/ public UnexportedNameIdentity.lib_package.Only Only;
}

internal static @string seal(this ownOnly _) { return "own only"; }

partial struct ownMark {
    /*embed*/ public UnexportedNameIdentity.lib_package.Marker Marker;
}

internal static void mark(this ownMark _) { }

partial struct ownNumber {
    /*embed*/ public UnexportedNameIdentity.lib_package.Numbered Numbered;
}

internal static (nint, error) number(this ownNumber _Δp0, nint _Δp1) { return (-1, default); }

partial struct throughHolder {
    /*embed*/ public UnexportedNameIdentity.lib_package.Holder Holder;
}

internal static @string seal(this throughHolder _) { return "own over a holder"; }

partial struct throughPointer {
    /*embed*/ public ж<UnexportedNameIdentity.lib_package.Holder> Holder;
}

internal static @string seal(this throughPointer _) { return "own over a pointer"; }

partial struct deep {
    /*embed*/ internal own own;
}

partial struct generic<T> {
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}

internal static @string seal<T>(this generic<T> _) { return "own generic"; }

partial struct genericOver<T> {
    /*embed*/ internal own own;
}
partial struct genericPointer<T> {
    /*embed*/ internal ж<own> own;
    internal T item;
}
partial struct genericDeep<T> {
    /*embed*/ internal generic<T> generic;
}
partial struct genericBeside<K, T> {
    /*embed*/ internal value value;
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
    internal map<K, T> items;
}
partial struct genericInterfaces<T> {
    /*embed*/ public UnexportedNameIdentity.mid_package.Sealer Sealer;
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
    internal T item;
}

partial struct renamed /*own*/;

// Go method set entry for 'renamed.Dec()', which own promotes from an embedded field; renamed is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Dec(this renamed recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<renamed, own>(ref recvᴛ).Sealed.Dec();

// Go method set entry for 'renamed.seal()', which own promotes from an embedded field; renamed is defined over it.
[global::go.GoPromoted(Depth = 1)] [global::go.golib.GoPromotedFrom(typeof(global::go.UnexportedNameIdentity.lib_package.Sealed))] internal static @string seal(this renamed recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<renamed, own>(ref recvᴛ).Sealed.seal();

partial struct renamedOwn /*own*/;

// Go method set entry for 'renamedOwn.Dec()', which own promotes from an embedded field; renamedOwn is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Dec(this renamedOwn recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<renamedOwn, own>(ref recvᴛ).Sealed.Dec();

internal static @string seal(this renamedOwn _) { return "own renamed"; }

partial struct overMid {
    /*embed*/ public UnexportedNameIdentity.mid_package.Own Own;
}

internal static @string seal(this overMid _) { return "own over mid"; }

partial struct otherSignature {
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}

internal static nint seal(this otherSignature _) { return 5; }

partial struct field {
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
    internal @string seal;
}

partial struct value {
}

internal static @string seal(this value _) { return "value"; }

partial struct counter {
    internal nint n;
}

internal static @string seal(this ref counter c) {
    c.n++;
    return "counter";
}

partial struct of<T> {
    internal T held;
}

internal static @string seal<T>(this of<T> _) { return "of"; }

partial struct beside {
    /*embed*/ internal value value;
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}
partial struct besideStruct {
    /*embed*/ internal value value;
    /*embed*/ public UnexportedNameIdentity.lib_package.V V;
}
partial struct besideCounter {
    /*embed*/ internal counter counter;
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}
partial struct besideBox {
    /*embed*/ internal ж<counter> counter;
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}
partial struct besideGeneric {
    /*embed*/ internal of<nint> of;
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}
partial struct interfaces {
    /*embed*/ public UnexportedNameIdentity.mid_package.Sealer Sealer;
    /*embed*/ public UnexportedNameIdentity.lib_package.Only Only;
}

partial struct inner {
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}
partial struct half {
    /*embed*/ internal inner inner;
}

internal static @string Dec(this half _) { return "half dec"; }
internal static @string seal(this half _) { return "half"; }

partial struct quarter {
    /*embed*/ internal half half;
}
partial struct halfPlain {
    /*embed*/ internal inner inner;
}

// Go method set entry for the promoted 'Sealed.seal()' - selected through an interface embedded
// below a struct embed of halfPlain; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.UnexportedNameIdentity.lib_package.Sealed))] internal static @string seal(this halfPlain recvᴛ) => recvᴛ.Sealed.seal();

internal static @string Dec(this halfPlain _) { return "half plain dec"; }

partial struct plain {
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}

partial struct asserted {
    /*embed*/ public UnexportedNameIdentity.mid_package.Own Own;
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}

partial struct shelf {
    /*embed*/ internal halfPlain halfPlain;
    /*embed*/ public UnexportedNameIdentity.mid_package.Own Own;
}
partial struct overShelf {
    /*embed*/ internal shelf shelf;
    /*embed*/ public UnexportedNameIdentity.lib_package.Sealed Sealed;
}

partial struct belowValue {
    /*embed*/ internal value value;
}
partial struct besideWrapped {
    /*embed*/ internal belowValue belowValue;
    /*embed*/ public UnexportedNameIdentity.lib_package.Wrapped Wrapped;
}

internal static partial void main() {
    ref var v = ref heap<lib.V>(new lib.V(Name: "v"), out var Ꮡv);
    ref var o = ref heap<own>(new own(v), out var Ꮡo);

    show("own", o, new ownжSealed(Ꮡo));
    var oʗ2 = o;
    var recvʗ1 = o;
    
    var oʗ1 = o;
    var bound = [GoWrapper("own.seal-fm")] () => recvʗ1.seal();
    fmt.Println(o.seal(), (Ꮡo).seal(), bound(), ((Func<own, @string>)(main_package.seal))(o), ((sealer)o).seal(), ((sealer)new ownжsealer(Ꮡo)).seal());
    ref var p = ref heap<ownPointer>(new ownPointer(v), out var Ꮡp);
    show("ownPointer", p, new ownPointerжSealed(Ꮡp));
    fmt.Println(p.seal(), ((sealer)new ownPointerжsealer(Ꮡp)).seal());
    show("throughHolder", new throughHolder(new lib.Holder(Sealed: v)), new throughHolderжSealed(Ꮡ(new throughHolder(new lib.Holder(Sealed: v)))));
    show("throughPointer", new throughPointer(Ꮡ(new lib.Holder(Sealed: v))), new throughPointerжSealed(Ꮡ(new throughPointer(Ꮡ(new lib.Holder(Sealed: v))))));
    show("deep", new deep(o), new deepжSealed(Ꮡ(new deep(o))));
    fmt.Println(new deep(o).seal(), ((sealer)new deep(o)).seal());
    show("nested", new own(new own(o)), new own(new lib.CounterжSealed(Ꮡ(new lib.Counter()))));
    show("generic", new generic<nint>(v), new generic<@string>(v), new genericжSealed<nint>(Ꮡ(new generic<nint>(v))), new genericжSealed<@string>(Ꮡ(new generic<@string>(v))));
    show("genericOver", new genericOver<nint>(o), new genericOverжSealed<nint>(Ꮡ(new genericOver<nint>(o))), new genericOverжSealed<own>(Ꮡ(new genericOver<own>(o))));
    show("genericPointer", new genericPointer<nint>(Ꮡo, 2), new genericPointerжSealed<nint>(Ꮡ(new genericPointer<nint>(Ꮡo, 2))));
    show("genericDeep", new genericDeep<@string>(new generic<@string>(v)), new genericDeepжSealed<@string>(Ꮡ(new genericDeep<@string>(new generic<@string>(v)))));
    show("genericBeside", new genericBeside<@string, nint>(Sealed: v), new genericBesideжSealed<@string, nint>(Ꮡ(new genericBeside<@string, nint>(Sealed: v))));
    show("genericInterfaces", new genericInterfaces<nint>(new mid_OwnᴠSealer(new mid.Own(Sealed: v)), v, 3), new genericInterfacesжSealed<nint>(Ꮡ(new genericInterfaces<nint>(new mid_OwnᴠSealer(new mid.Own(Sealed: v)), v, 3))));
    var shared = Ꮡ(new genericBeside<nint, bool>(Sealed: new lib.CounterжSealed(Ꮡ(new lib.Counter()))));
    fmt.Println(AreEqual(((any)shared.OrTypedNil())._<lib.Sealed>(), ((lib.Sealed)new genericBesideжSealed<nint, bool>(shared))), lib.Ask(shared.OrTypedNil()), shared.Sealed._<lib.Sealed, ж<lib.Counter>>().N);
    show("renamed", (renamed)o, new renamedжSealed(pointer((renamed)o)));
    show("renamedOwn", (renamedOwn)o, new renamedOwnжSealed(pointer((renamedOwn)o)));
    show("overMid", new overMid(new mid.Own(Sealed: v)), new overMidжSealed(Ꮡ(new overMid(new mid.Own(Sealed: v)))));
    show("otherSignature", new otherSignature(v), new otherSignatureжSealed(Ꮡ(new otherSignature(v))));
    show("field", new field(v, ""), new fieldжSealed(Ꮡ(new field(v, ""))));
    show("plain", new plain(v), new plainжSealed(Ꮡ(new plain(v))));

    ref var n = ref heap<ownOnly>(new ownOnly(v), out var Ꮡn);
    fmt.Println("ownOnly:", lib.SealOnly(n), lib.SealOnly(new ownOnlyжOnly(Ꮡn)), lib.Ask(n), lib.Ask(Ꮡn));
    fmt.Println("ownMark:", lib.Mark(new ownMark(v)), lib.Mark(new ownMarkжMarker(Ꮡ(new ownMark(v)))));
    fmt.Println("ownNumber:", lib.Number(new ownNumber(v)), lib.Number(new ownNumberжNumbered(Ꮡ(new ownNumber(v)))));

    ref var b = ref heap<beside>(new beside(new value(), v), out var Ꮡb);
    show("beside", b, new besideжSealed(Ꮡb));
    fmt.Println(b.seal(), ((sealer)b).seal(), ((sealer)new besideжsealer(Ꮡb)).seal());
    ref var s = ref heap<besideStruct>(new besideStruct(new value(), v), out var Ꮡs);
    show("besideStruct", s, new besideStructжSealed(Ꮡs));
    fmt.Println(s.seal(), ((sealer)s).seal(), ((sealer)new besideStructжsealer(Ꮡs)).seal());
    ref var c = ref heap<besideCounter>(new besideCounter(new counter(), v), out var Ꮡc);
    show("besideCounter", c, new besideCounterжSealed(Ꮡc));
    fmt.Println(Ꮡc.of(besideCounter.Ꮡcounter).seal(), ((sealer)new besideCounterжsealer(Ꮡc)).seal(), c.n);
    ref var x = ref heap<besideBox>(new besideBox(Ꮡ(new counter()), v), out var Ꮡx);
    show("besideBox", x, new besideBoxжSealed(Ꮡx));
    fmt.Println(x.seal(), ((sealer)x).seal(), ((sealer)new besideBoxжsealer(Ꮡx)).seal(), x.n);
    ref var g = ref heap<besideGeneric>(new besideGeneric(new of<nint>(), v), out var Ꮡg);
    show("besideGeneric", g, new besideGenericжSealed(Ꮡg));
    fmt.Println(g.seal(), ((sealer)g).seal(), ((sealer)new besideGenericжsealer(Ꮡg)).seal());
    ref var i = ref heap<interfaces>(new interfaces(new mid_OwnᴠSealer(new mid.Own(Sealed: v)), v), out var Ꮡi);
    fmt.Println("interfaces:", mid.Seal(i), mid.Seal(new interfacesжSealer(Ꮡi)), lib.SealOnly(i), lib.SealOnly(new interfacesжOnly(Ꮡi)));

    ref var h = ref heap<half>(new half(new inner(v)), out var Ꮡh);
    show("half", h, new halfжSealed(Ꮡh));
    show("quarter", new quarter(h), new quarterжSealed(Ꮡ(new quarter(h))));
    show("halfPlain", new halfPlain(new inner(v)), new halfPlainжSealed(Ꮡ(new halfPlain(new inner(v)))));
    fmt.Println(h.seal(), new quarter(h).seal(), ((sealer)new quarter(h)).seal(), ((lib.Sealed)new quarter(h)).Dec());

    ref var both = ref heap<asserted>(new asserted(new mid.Own(Sealed: new lib.V(Name: "other")), v), out var Ꮡboth);
    fmt.Println(lib.Ask(both), "|", mid.Ask(both), "|", ask(both), "|", lib.Ask(Ꮡboth), "|", mid.Ask(Ꮡboth), "|", ask(Ꮡboth));

    ref var over = ref heap<overShelf>(new overShelf(new shelf(new halfPlain(new inner(new lib.V(Name: "deep"))), both.Own), v), out var Ꮡover);
    fmt.Println(lib.Ask(over), "|", mid.Ask(over), "|", ask(over), "|", lib.Ask(Ꮡover), "|", mid.Ask(Ꮡover), "|", ask(Ꮡover));

    ref var wrapped = ref heap<besideWrapped>(new besideWrapped(new belowValue(new value()), lib.NewWrapped("wrapped")), out var Ꮡwrapped);
    fmt.Println(wrapped.seal(), "|", lib.Ask(wrapped), "|", mid.Ask(wrapped), "|", ask(wrapped), "|", lib.Ask(Ꮡwrapped), "|", ask(Ꮡwrapped));
    fmt.Println(mid.Direct());
    ref var two = ref heap<mid.Both>(mid.NewBoth("two"), out var Ꮡtwo);
    fmt.Println(lib.Ask(two), "|", mid.Ask(two), "|", ask(two), "|", lib.Ask(Ꮡtwo), "|", mid.Ask(Ꮡtwo));
    fmt.Println(lib.Ask(new mid.BothCounter()), "|", mid.Ask(new mid.BothCounter()), "|", lib.Ask(Ꮡ(new mid.BothCounter())), "|", mid.Ask(Ꮡ(new mid.BothCounter())));

    show("mid.Own", new mid.Own(Sealed: v), new mid.OwnжSealed(Ꮡ(new mid.Own(Sealed: v))));
    show("mid.Deep", new mid.Deep(Own: new mid.Own(Sealed: v)), new mid.DeepжSealed(Ꮡ(new mid.Deep(Own: new mid.Own(Sealed: v)))));
    show("mid.Plain", new mid.Plain(Sealed: v), new mid_PlainжSealed(Ꮡ(new mid.Plain(Sealed: v))));
    fmt.Println(mid.Seal(new mid_OwnᴠSealer(new mid.Own(Sealed: v))), mid.Seal(new overMid(new mid.Own(Sealed: v))));

    twoMethods();
}

internal static void show(@string name, params ꓸꓸꓸlibꓸSealed valuesʗp) {
    var values = valuesʗp.sslice();

    foreach (var (_, each) in range(values)) {
        fmt.Println(name + ":", lib.Seal(each), "|", lib.SealOnly(lib_SealedᴠOnly.ᐧFrom(each)), "|", lib.Ask(each), "|", mid.Ask(each), "|", ask(each));
    }
}

internal static partial @string ask(any value) {
    var (s, ok) = value._<sealer>(ᐧ); if (ok) {
        return s.seal();
    }
    return "no";
}

internal static ж<T> pointer<T>(T valueʗp) {
    ref var value = ref heap(valueʗp.ΔCopy(), out var Ꮡvalue);

    return Ꮡvalue;
}

} // end main_package
