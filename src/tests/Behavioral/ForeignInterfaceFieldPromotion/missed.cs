namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = ForeignInterfaceFieldPromotion.lib_package;
using ForeignInterfaceFieldPromotion;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct said /*@string*/;

internal static @string Decode(this said s) { return "said "u8 + ((@string)s); }
internal static @string String(this said s) { return "text "u8 + ((@string)s); }

partial struct hidden {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.Hidden Hidden;
}

// Go method set entry for the promoted 'Hidden.Decode()'
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this hidden recvᴛ) => recvᴛ.Hidden.Decode();
partial struct hiddenOuter {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.Outer Outer;
}

// Go method set entry for the promoted 'Outer.Decode()'
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this hiddenOuter recvᴛ) => recvᴛ.Outer.Decode();
partial struct hiddenPointer {
    /*embed*/ public ж<ForeignInterfaceFieldPromotion.lib_package.Hidden> Hidden;
}

// Go method set entry for the promoted 'Hidden.Value.Decode()'
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this hiddenPointer recvᴛ) => recvᴛ.Hidden.Value.Decode();
partial struct hiddenToPointer {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.ToHidden ToHidden;
}

// Go method set entry for the promoted 'ToHidden.Decode()'
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this hiddenToPointer recvᴛ) => recvᴛ.ToHidden.Decode();
partial struct overHidden {
    /*embed*/ internal hidden hidden;
}

// Go method set entry for the promoted 'hidden.Decode()'
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this overHidden recvᴛ) => recvᴛ.hidden.Decode();
partial struct overHiddenPointer {
    /*embed*/ internal ж<hidden> hidden;
}

// Go method set entry for the promoted 'hidden.Value.Decode()'
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this overHiddenPointer recvᴛ) => recvᴛ.hidden.Value.Decode();
partial struct text {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.Text Text;
}

// Go method set entry for the promoted 'Text.String()'
[global::go.GoPromoted(Depth = 2)] internal static @string String(this text recvᴛ) => recvᴛ.Text.String();
partial struct generic<T> {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.Hidden Hidden;
    internal T v;
}

// Go method set entry for the promoted 'Hidden.Decode()'
[global::go.GoPromoted(Depth = 2)] internal static @string Decode<T>(this generic<T> recvᴛ) => recvᴛ.Hidden.Decode();

partial struct mine {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.V V;
}
partial struct beside {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.Far Far;
    /*embed*/ internal mine mine;
}

// Go method set entry for the promoted 'mine.Decode()'
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this beside recvᴛ) => recvᴛ.mine.Decode();
partial struct besidePointer {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.Far Far;
    /*embed*/ internal ж<mine> mine;
}

// Go method set entry for the promoted 'mine.Value.Decode()'
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this besidePointer recvᴛ) => recvᴛ.mine.Value.Decode();
partial struct overBeside {
    /*embed*/ internal beside beside;
}

// Go method set entry for the promoted 'beside.Decode()'
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this overBeside recvᴛ) => recvᴛ.beside.Decode();

partial struct byPointer {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.ByPointer ByPointer;
}
partial struct byPointer2 {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.ByPointer2 ByPointer2;
}
partial struct byValue {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.ByValue ByValue;
}

partial struct shadowed {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.Hidden Hidden;
}

internal static @string Decode(this shadowed _) { return "shadowed's"; }

partial struct tied {
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.Hidden Hidden;
    /*embed*/ public ForeignInterfaceFieldPromotion.lib_package.Near Near;
}

partial interface decode {
    @string Decode();
}

internal partial interface ask_type /*dyn*/ {
    @string Decode();
}

internal static partial void ask(@string name, params ꓸꓸꓸany valuesʗp) {
    var values = valuesʗp.sslice();

    foreach (var (_, v) in range(values)) {
        fmt.Printf("%s %d"u8, name, reflect.TypeOf(v).NumMethod());
        {
            var (d, ok) = v._<lib.Decoder>(ᐧ); if (ok) {
                fmt.Print(" lib.Decoder ", d.Decode());
            }
        }
        {
            var (d, ok) = v._<decode>(ᐧ); if (ok) {
                fmt.Print(", decode ", d.Decode());
            }
        }
        switch (v.type()) {
        case {} Δd when Δd._<ask_type>(out var d): {
            fmt.Print(", literal ", d.Decode());
            break;
        }
        case {} Δd when Δd._<lib.Writer>(out var d): {
            fmt.Print(" lib.Writer ", d.Write());
            break;
        }}
        var m = reflect.ValueOf(v).MethodByName("Decode"); if (m.IsValid()) {
            fmt.Print(", reflect ", m.Call(default)[0]);
        }
        fmt.Println();
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string farˢ = "far"u8;

internal static partial void missed() {
    ref var h = ref heap<lib.Hidden>(lib.NewHidden((said)(@string)"h"), out var Ꮡh);
    ask("hidden", new hidden(h), Ꮡ(new hidden(h)));
    ask("hiddenOuter", new hiddenOuter(new lib.Outer(Hidden: h)), Ꮡ(new hiddenOuter(new lib.Outer(Hidden: h))));
    ask("hiddenPointer", new hiddenPointer(Ꮡh), Ꮡ(new hiddenPointer(Ꮡh)));
    ask("hiddenToPointer", new hiddenToPointer(new lib.ToHidden(Hidden: Ꮡh)));
    ask("overHidden", new overHidden(new hidden(h)), Ꮡ(new overHidden(new hidden(h))));
    ask("overHiddenPointer", new overHiddenPointer(Ꮡ(new hidden(h))));
    ask("generic", new generic<nint>(h, 1), Ꮡ(new generic<@string>(h, "")));
    fmt.Println(new text(lib.NewText((said)(@string)"t")), Ꮡ(new text(lib.NewText((said)(@string)"t"))));

    ref var far = ref heap<lib.Far>(new lib.Far(Near: new lib.Near(Decoder: ((said)(@string)farˢ))), out var Ꮡfar);
    ask("beside", new beside(far, new mine(new lib.V(N: 1))), Ꮡ(new beside(far, new mine(new lib.V(N: 2)))));
    ask("besidePointer", new besidePointer(far, Ꮡ(new mine(new lib.V(N: 3)))));
    ask("overBeside", new overBeside(new beside(far, new mine(new lib.V(N: 4)))));

    ask("byPointer", new byPointer(new lib.ByPointer(Counter: Ꮡ(new lib.Counter()))), Ꮡ(new byPointer(new lib.ByPointer(Counter: Ꮡ(new lib.Counter())))));
    ask("byPointer2", new byPointer2(new lib.ByPointer2(ByPointer: new lib.ByPointer(Counter: Ꮡ(new lib.Counter())))));
    ask("byValue", new byValue(), Ꮡ(new byValue()));

    ask("shadowed", new shadowed(h), Ꮡ(new shadowed(h)));
    ask("tied", new tied(h, far.Near), Ꮡ(new tied(h, far.Near)));

    lib.Decoder d = new hidden(h), e = new besideжDecoder(Ꮡ(new beside(far, new mine(new lib.V(N: 5)))));
    lib.Writer w = new byPointer(new lib.ByPointer(Counter: Ꮡ(new lib.Counter())));
    var f = builtin.nonnilEmbed(new hidden(h).Hidden, "decoder").Decode;
    var g = ((Func<hidden, @string>)((p0) => p0.Hidden.Decode()));
    fmt.Println(d.Decode(), e.Decode(), w.Write(), w.Write(), f(), g(new hidden(h)), ((Func<beside, @string>)((p0) => p0.mine.V.Decode()))(new beside(far, new mine(new lib.V(N: 6)))));
}

} // end main_package
