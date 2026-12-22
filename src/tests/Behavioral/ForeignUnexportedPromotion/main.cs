global using alias = go.ForeignUnexportedPromotion.lib_package.NamedOption;

namespace go;

using fmt = fmt_package;
using lib = ForeignUnexportedPromotion.lib_package;
using mid = ForeignUnexportedPromotion.mid_package;
using ForeignUnexportedPromotion;
using System.Runtime.InteropServices;
using ꓸꓸꓸlibꓸCallOption = variadic<ForeignUnexportedPromotion.lib_package.CallOption>;

partial class main_package {

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct retryOption {
    [FieldOffset(0)] /*embed*/ public readonly ForeignUnexportedPromotion.lib_package.EmptyCallOption EmptyCallOption;
    [FieldOffset(0)] internal nint tries;
}

public partial struct named {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.NamedOption NamedOption;
}

internal static @string before(this named _, @string note) { return "main's before, "u8 + note; }

partial struct counting {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.CountingOption CountingOption;
}

partial struct shared {
    /*embed*/ public ж<ForeignUnexportedPromotion.lib_package.CountingOption> CountingOption;
}

partial struct quiet {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.Quiet Quiet;
    internal @string note;
}
partial struct quietShared {
    /*embed*/ public ж<ForeignUnexportedPromotion.lib_package.Quiet> Quiet;
}

partial struct inner {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.CountingOption CountingOption;
}
partial struct twoLevels {
    /*embed*/ internal inner inner;
}
partial struct throughPointer {
    /*embed*/ internal ж<inner> inner;
}

partial struct EmptyCallOption {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.EmptyCallOption ΔEmptyCallOption;
}

partial struct square {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.Square Square;
}

internal static @string string⁔(/*this*/ square _) { return "main's string"; }

partial struct sided {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.Sides Sides;
    /*embed*/ public ж<ForeignUnexportedPromotion.lib_package.Labels> Labels;
}

partial struct tagged<T> {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.NamedOption NamedOption;
    internal T tag;
}

partial struct cell {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.Box<nint> Box;
}
partial struct pair<T> {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.Box<T> Box;
    internal T second;
}

partial struct renamed /*twoLevels*/;
partial struct NamedOption /*named*/;
partial struct elsewhere /*global::go.ForeignUnexportedPromotion.mid_package.Deep*/;

partial struct viaAlias {
    /*embed*/ internal alias alias;
}

partial interface local :
    lib.CallOption
{
    nint Level();
}

partial struct leveled {
    /*embed*/ public ForeignUnexportedPromotion.mid_package.Option Option;
}

internal static nint Level(this leveled l) { return l.Option.Level; }

internal static void invoke(@string title, params ꓸꓸꓸlibꓸCallOption optionsʗp) {
    var options = optionsʗp;

    var (log, err) = lib.Invoke(options.ꓸꓸꓸ);
    fmt.Println(title, log, err);
}

internal partial struct inFunction_option<T> /*dyn*/ {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.NamedOption NamedOption;
    internal T tag;
}

internal static lib.CallOption inFunction<T>(T tag) {
    tag = tag.ΔCopy();

    return new inFunction_option<T>(new lib.NamedOption(Name: fmt.Sprint("function ", (tag.ΔCopy()).OrTypedNilOf())), tag.ΔCopy());
}

internal static lib.CallOption newTagged<T>(@string name, T tag) {
    return new tagged<T>(new lib.NamedOption(Name: name), tag.ΔCopy());
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string fiveˢ = "five"u8;

internal partial struct main_options /*dyn*/ {
    /*embed*/ public ForeignUnexportedPromotion.lib_package.NamedOption NamedOption;
}

internal partial struct main_type /*dyn*/ {
    /*embed*/ public ж<ForeignUnexportedPromotion.lib_package.NamedOption> NamedOption;
}

internal partial interface main_anonymous /*dyn*/ :
    lib.CallOption
{
    nint Level();
}

internal static void main() { GoFrame ᒐ = default; try {
    invoke("empty:", new retryOption(tries: 3), new retryOptionжCallOption(Ꮡ(new retryOption())));
    var (ᴛ1, ᴛ2) = lib.Invoke(new retryOption());
    fmt.Println(ᴛ1, ᴛ2);

    invoke("rival:", new named(new lib.NamedOption(Name: "value")), new namedжCallOption(Ꮡ(new named(new lib.NamedOption(Name: "pointer")))));
    fmt.Println(new named().before("called by name"));
    var (ᴛ3, ᴛ4) = lib.Prepare(new named(new lib.NamedOption(Name: "rival")));
    fmt.Println(ᴛ3, ᴛ4);
    invoke("refused:", new named());

    var c = Ꮡ(new counting());
    invoke("counting:", new countingжCallOption(c), new countingжCallOption(c));
    fmt.Println(c.Calls);

    ref var s = ref heap<shared>(new shared(Ꮡ(new lib.CountingOption(Calls: 100))), out var Ꮡs);
    invoke("shared:", s, new sharedжCallOption(Ꮡs));
    fmt.Println(s.Calls);

    invoke("quiet:", new quietжCallOption(Ꮡ(new quiet(note: "n"))), new quietShared(Ꮡ(new lib.Quiet())), new quietSharedжCallOption(Ꮡ(new quietShared(Ꮡ(new lib.Quiet())))));

    var t = Ꮡ(new twoLevels());
    ref var p = ref heap<throughPointer>(new throughPointer(t.Ꮡinner), out var Ꮡp);
    invoke("two levels:", new twoLevelsжCallOption(t), p, new throughPointerжCallOption(Ꮡp));
    fmt.Println(t.Calls, p.Calls);

    invoke("same name:", new EmptyCallOption(), new EmptyCallOptionжCallOption(Ꮡ(new EmptyCallOption())));

    fmt.Println(lib.Describe(new square(new lib.Square(Label: "box"))));
    fmt.Println(lib.Describe(new squareжShape(Ꮡ(new square(new lib.Square(Label: "crate"))))), new square().@string());

    ref var both = ref heap<sided>(new sided(new lib.Sides(Count: 3), Ꮡ(new lib.Labels(Label: "abc"))), out var Ꮡboth);
    fmt.Println(lib.Side(both), lib.Side(new sidedжSided(Ꮡboth)), both.Label);

    invoke("generic:", newTagged<nint>("int", 1), newTagged("string", (@string)"s"), new taggedжCallOption<bool>(Ꮡ(new tagged<bool>(new lib.NamedOption(Name: "bool"), true))));

    var d = Ꮡ(new renamed(new twoLevels()));
    invoke("defined over a struct:", new renamedжCallOption(d), new NamedOption(new named(new lib.NamedOption(Name: "named"))), new elsewhere(new mid.Deep(new mid.Option(NamedOption: new lib.NamedOption(Name: "elsewhere")))));
    fmt.Println((~d).Calls);

    invoke("alias:", new viaAlias(new alias(Name: "alias")));
    invoke("in a function:", inFunction<nint>(5), inFunction(fiveˢ));
    invoke("no name:", new main_options(new lib.NamedOption(Name: "struct")), new main_typeжCallOption(Ꮡ(new main_type(Ꮡ(new lib.NamedOption(Name: "pointer"))))));

    var x = Ꮡ(new cell());
    fmt.Println(lib.Get(new cell(new lib.Box<nint>(Value: 7))), lib.Store(new cellжCell(x), (nint)8), lib.Store(new cellжCell(x), "no"), (~x).Value);

    var y = Ꮡ(new pair<@string>(second: "2"));
    fmt.Println(lib.Get(new pair<bool>()), lib.Store(new pairжCell<@string>(y), "one"), (~y).Value, y.second);

    invoke("another package's:", new mid_OptionᴠCallOption(new mid.Option(NamedOption: new lib.NamedOption(Name: "mid"))), new mid_OptionжCallOption(Ꮡ(new mid.Option(NamedOption: new lib.NamedOption(Name: "*mid")))));
    invoke("deeper:", new mid_DeepᴠCallOption(new mid.Deep(Option: new mid.Option(NamedOption: new lib.NamedOption(Name: "deep")))));

    ref var counted = ref heap<mid.Counted>(new mid.Counted(CountingOption: Ꮡ(new lib.CountingOption())), out var Ꮡcounted);
    invoke("another package's pointer:", new mid_CountedᴠCallOption(counted), new mid_CountedжCallOption(Ꮡcounted));
    fmt.Println(counted.Calls);

    local l = new leveled(new mid.Option(NamedOption: new lib.NamedOption(Name: "local"), Level: 2));
    invoke("interface of main's:", l);
    fmt.Println(l.Level());

    main_anonymous anonymous = new leveledжmain_anonymous(Ꮡ(new leveled(new mid.Option(NamedOption: new lib.NamedOption(Name: "anonymous"), Level: 4))));
    invoke("anonymous interface:", anonymous);

    var (log, err) = lib.InvokeAs(new retryOption());
    fmt.Println("type argument:", log, err);
    (log, err) = lib.InvokeAs<countingжCallOptionᴾ>(c);
    fmt.Println("pointer type argument:", log, err, c.Calls);
    (log, err) = lib.InvokeAs(new shared(c.ᏑCountingOption));
    fmt.Println("pointer embed type argument:", log, err, c.Calls);

    lib.CallOption option = new named(new lib.NamedOption(Name: "same"));
    var (_, isNamed) = option._<named>(ᐧ);
    fmt.Println(AreEqual(option, ((lib.CallOption)new named(new lib.NamedOption(Name: "same")))), isNamed);
    fmt.Printf("%T %v\n"u8, option, option);

    defer([GoFunc("main.func1")] () => {
        fmt.Println("nil embed:", recover() != nil);
    }, ref ᒐ);
    invoke("unreached:", new shared());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
