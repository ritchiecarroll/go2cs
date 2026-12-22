namespace go;

using fmt = fmt_package;
using lib = SealedInterfaceForeignValue.lib_package;
using mid = SealedInterfaceForeignValue.mid_package;
using SealedInterfaceForeignValue;

partial class main_package {

partial struct holder {
    /*embed*/ public SealedInterfaceForeignValue.lib_package.Holder Holder;
}

partial struct shared {
    /*embed*/ public SealedInterfaceForeignValue.lib_package.SharedHits SharedHits;
}

internal static void main() { GoFrame ᒐ = default; try {
    fmt.Println(lib.New(new lib_OptionFuncᴠoption(new lib.OptionFunc([GoFunc("main.func1")] (ж<lib.Settings> s) => {
        s.Name = "by function";
    }))));
    fmt.Println(lib.New(new lib_WithNameᴠoption(new lib.WithName(Name: "by value")), new lib_WithNameжoption(Ꮡ(new lib.WithName(Name: "by pointer")))));
    fmt.Println(lib.NewExported(new lib_OptionFuncᴠOption(new lib.OptionFunc([GoFunc("main.func2")] (ж<lib.Settings> s) => {
        s.Name = "exported";
    }))));
    fmt.Println(lib.NewExported(new lib.WithName(Name: "exported by value")));

    ref var named = ref heap<lib.Named>(new lib.Named(Name: "a"), out var Ꮡnamed);
    ref var counter = ref heap<lib.Counter>(new lib.Counter(Count: 1), out var Ꮡcounter);
    fmt.Println(lib.Describe(named), lib.Describe(new lib_Namedжdescriber(Ꮡnamed)));
    fmt.Println(lib.Describe(new lib_Counterжdescriber(Ꮡcounter)), counter.Count);
    fmt.Println(lib.Describe(new lib_Counterжdescriber(Ꮡcounter)), counter.Count);

    fmt.Println(lib.Describe(new lib_Wrappedᴠdescriber(new lib.Wrapped(Named: named))), lib.Describe(new lib_Twiceᴠdescriber(new lib.Twice(Wrapped: new lib.Wrapped(Named: named)))));
    fmt.Println(lib.Describe(new lib_Holderᴠdescriber(lib.NewHolder("b"))), lib.Describe(new lib_DeepHolderᴠdescriber(new lib.DeepHolder(Holder: lib.NewHolder("c")))));
    fmt.Println(lib.DescribeExported(new lib_DeepHolderᴠDescriber(new lib.DeepHolder(Holder: lib.NewHolder("d")))), lib.Describe(new lib_Renamedᴠdescriber(((lib.Renamed)lib.NewHolder("e")))));

    ref var hits = ref heap(new lib.Hits(), out var Ꮡhits);
    ref var sharedHits = ref heap<lib.SharedHits>(lib.NewSharedHits(1), out var ᏑsharedHits);
    fmt.Println(lib.Describe(new lib_Hitsжdescriber(Ꮡhits)), lib.Describe(new lib_Hitsжdescriber(Ꮡhits)));
    fmt.Println(lib.Describe(new lib_SharedHitsᴠdescriber(sharedHits)), lib.Describe(new lib_SharedHitsᴠdescriber(sharedHits)), lib.Describe(new lib_SharedHitsжdescriber(ᏑsharedHits)));
    fmt.Println(lib.Describe(new lib_hitsжdescriber(lib.NewHidden(3))));

    fmt.Println(lib.Describe(new lib_Pathᴠdescriber(new lib.Path(new @string[]{"x", "y"}.slice()))));
    fmt.Println(lib.Describe(new lib_Boxᴠdescriber<nint>(new lib.Box<nint>(Value: 1))), lib.Describe(new lib_Boxжdescriber<@string>(Ꮡ(new lib.Box<@string>()))), lib.Describe(new lib_BoxHolderᴠdescriber(new lib.BoxHolder<bool>())));

    fmt.Println(lib.Describe(new mid_Plainᴠdescriber(new mid.Plain(Named: named))), lib.Describe(new mid_Rivalᴠdescriber(new mid.Rival(Named: named))), new mid.Rival().Describe());

    fmt.Println(lib.Describe(new holder(lib.NewHolder("f"))), lib.Describe(new holderжdescriber(Ꮡ(new holder(lib.NewHolder("g"))))));
    fmt.Println(lib.Describe(new shared(sharedHits)), lib.Describe(new lib_SharedHitsᴠdescriber(sharedHits)));

    fmt.Println(lib.Own(named), lib.Describe(named));
    fmt.Println(lib.Asks(named), lib.Asks(Ꮡcounter), lib.Asks(lib.NewHolder("h")));

    lib.Describer d = new lib_TwiceᴠDescriber(new lib.Twice(Wrapped: new lib.Wrapped(Named: named)));
    var (twice, ok) = d._<lib.Twice>(ᐧ);
    fmt.Println(twice.Name, ok, AreEqual(d, ((lib.Describer)new lib_TwiceᴠDescriber(new lib.Twice(Wrapped: new lib.Wrapped(Named: named))))));
    fmt.Printf("%T %v\n"u8, d, d);

    defer([GoFunc("main.func3")] () => {
        fmt.Println("recovered:", recover() != nil);
    }, ref ᒐ);
    ж<lib.Counter> none = default;
    fmt.Println(lib.Describe(new lib_Counterжdescriber(none)));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
