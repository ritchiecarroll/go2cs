namespace go;

using fmt = fmt_package;
using rand = math.rand_package;
using strings = strings_package;
using utf8 = unicode.utf8_package;
using math;
using unicode;

partial class main_package {

partial interface store {
    @string Get(@string k);
    nint Put(@string k, @string v);
    @string Limit();
}

partial struct memory /*map[@string, @string]*/;

internal static @string Get⁔(/*this*/ memory m, @string k) { return m[k]; }

internal static nint Put⁔(/*this*/ memory m, @string k, @string v) {
    m[k] = v;
    return len(m);
}

internal static @string Limit⁔(/*this*/ memory m) { return "memory"; }

partial struct unicode {
    /*embed*/ internal store store;
    internal nint puts;
}

// Go method set entry for the promoted 'store.Get()' - provided ONLY by the embedded
// interface field in *unicode's method set; see the pointer-only satisfaction record.
internal static @string Get⁔(/*this*/ main_package.unicode recvᴛ, @string k) => recvᴛ.store.Get(k);

internal static partial nint Put⁔(/*this*/ ref main_package.unicode u, @string k, @string v) {
    u.puts++;
    return u.store.Put(k, "["u8 + v + "]"u8) * 100;
}

internal static partial @string Limit⁔(/*this*/ main_package.unicode u) { return "unicode over "u8 + u.store.Limit(); }

partial struct container {
    /*embed*/ public strings_package.Builder Builder;
    internal nint n;
}

internal static nint Limit⁔(/*this*/ ref container c) { return Limit; }
internal static nint Len⁔(/*this*/ ref container c) { return -c.Builder.Len(); }

internal static (nint, error) WriteString⁔(/*this*/ ж<container> Ꮡc, @string s) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.n++;
    return Ꮡc.ᏑBuilder.WriteString(s + ";"u8);
}

partial struct encoding {
    /*embed*/ internal ж<unicode> unicode;
}

internal static partial @string Get⁔(/*this*/ encoding e, @string k) { return "<"u8 + (~e.unicode).store.Get(k) + ">"u8; }
internal static nint Scale⁔(/*this*/ encoding e) { return Scale(e.puts); }

partial interface chain {
    ж<unicode> Next(ж<unicode> u);
    unicode Copy(unicode u);
}

partial struct step {
}

internal static ж<unicode> Next(this step _, ж<unicode> Ꮡu) {
    ref var u = ref Ꮡu.DerefOrNull();

    u.puts += 10;
    return Ꮡu;
}

internal static unicode Copy(this step _, unicode u) {
    u.puts += 100;
    return u;
}

partial struct text {
    /*embed*/ internal chain chain;
    internal @string tag;
}

internal static nint Limit⁔(/*this*/ text t) { return (nint)Limit + len(t.tag); }

partial struct sync /*encoding*/;

// Go method set entry for 'sync.Get()', which encoding promotes from an embedded field; sync is defined over it.
internal static @string Get⁔(/*this*/ main_package.sync recvᴛ, @string k) => global::System.Runtime.CompilerServices.Unsafe.As<main_package.sync, encoding>(ref recvᴛ).unicode.Value.store.Get(k);

// Go method set entry for 'sync.Limit()', which encoding promotes from an embedded field; sync is defined over it.
internal static @string Limit⁔(/*this*/ main_package.sync recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<main_package.sync, encoding>(ref recvᴛ).unicode.Value.Limit();

// Go method set entry for 'sync.Put()', which encoding promotes from an embedded field; sync is defined over it.
internal static nint Put⁔(/*this*/ main_package.sync recvᴛ, @string k, @string v) => global::System.Runtime.CompilerServices.Unsafe.As<main_package.sync, encoding>(ref recvᴛ).unicode.Value.Put(k, v);

internal static nint Scale⁔(/*this*/ main_package.sync s) { return -Scale(s.puts); }

internal partial interface lengths_s /*dyn*/ {
    nint Len();
    (nint, error) WriteString(@string _Δp0);
    @string String();
}

internal static partial @string lengths(lengths_s s) {
    var (n, _) = s.WriteString("ab");
    return fmt.Sprint(n, " ", s.Len(), " ", s.String());
}

internal static partial void embeds() {
    var u = Ꮡ(new unicode(store: new memory(new map<@string, @string>{})));
    store s = new unicodeжstore(u);
    fmt.Println(s.Put("a", "1"), s.Get("a"), s.Limit(), u.puts);
    s = new unicodeжstore(Ꮡ(new unicode(store: new unicodeжstore(u))));
    fmt.Println(s.Limit(), u.Limit());

    var c = Ꮡ(new container());
    var evalᴛ1 = lengths(new containerжlengths_s(c));
    var evalᴛ2 = c.Len();
    var evalᴛ3 = c.of(container.ᏑBuilder).Cap();
    fmt.Println(evalᴛ1, evalᴛ2, c.n, evalᴛ3 > 0);

    s = new encoding(u);
    fmt.Println(s.Get("a"), s.Put("b", "2"), s.Limit(), u.puts);

    var t = new text(new step(), "t");
    var (next, cp) = (t.chain.Next(u), ((chain)t).Copy(u.Value));
    var evalᴛ4 = next == u;
    var evalᴛ5 = t.Limit();
    var evalᴛ6 = new encoding(u).Scale();
    var evalᴛ7 = c.Limit();
    fmt.Println(evalᴛ4, u.puts, cp.puts, evalᴛ5, evalᴛ6, evalᴛ7);

    var h = new sync(new encoding(u));
    s = h;
    var evalᴛ8 = h.Get("a");
    var evalᴛ9 = s.Put("c", "3");
    var evalᴛ10 = s.Limit();
    var evalᴛ11 = h.Scale();
    fmt.Println(evalᴛ8, evalᴛ9, evalᴛ10, u.puts, evalᴛ11);
    fmt.Println(rand.New(rand.NewSource(1)).Intn(1), utf8.RuneLen('é'));
}

} // end main_package
