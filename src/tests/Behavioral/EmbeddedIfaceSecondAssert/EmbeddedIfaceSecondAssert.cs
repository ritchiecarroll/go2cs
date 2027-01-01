namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;
using ifacelib = EmbeddedIfaceSecondAssert.ifacelib_package;
using shapes = EmbeddedIfaceSecondAssert.shapes_package;
using EmbeddedIfaceSecondAssert;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface worker {
    @string name();
    @string run();
}

partial interface namer {
    @string name();
}

partial interface lacker {
    @string name();
    void missing();
}

partial interface Worker {
    @string Name();
    @string Run();
}

partial interface Namer {
    @string Name();
}

partial struct impl {
    internal @string id;
}

internal static @string name(this impl i) { return "name:"u8 + i.id; }
internal static @string run(this impl i) { return "run:"u8 + i.id; }
internal static @string Name(this impl i) { return "Name:"u8 + i.id; }
internal static @string Run(this impl i) { return "Run:"u8 + i.id; }

partial struct nv {
    /*embed*/ internal worker worker;
}

partial struct wrap {
    /*embed*/ public EmbeddedIfaceSecondAssert.ifacelib_package.Hidden Hidden;
}

partial interface localTagger {
    @string tag();
}

partial struct outer {
    /*embed*/ internal wrap wrap;
}

partial struct outerp {
    /*embed*/ internal ж<wrap> wrap;
}

partial struct ownOther {
}

internal static @string Other(this ownOther _) { return "own other"; }

partial struct Δpartial {
    /*embed*/ internal ownOther ownOther;
    /*embed*/ internal wrap wrap;
}

// Go method set entry for the promoted 'Hidden.tag()' - selected through an interface embedded
// below a struct embed of Δpartial; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.EmbeddedIfaceSecondAssert.ifacelib_package.Hidden))] internal static @string tag(this Δpartial recvᴛ) => recvᴛ.Hidden.tag();

partial interface pair {
    @string First();
    @string Second();
}

partial struct pairImpl {
}

internal static @string First(this pairImpl _) { return "pair first"; }
internal static @string Second(this pairImpl _) { return "pair second"; }

partial struct pairHolder {
    /*embed*/ internal pair pair;
}

partial struct firstOwn {
}

internal static @string First(this firstOwn _) { return "own first"; }

partial struct mixedPair {
    /*embed*/ internal firstOwn firstOwn;
    /*embed*/ internal pairHolder pairHolder;
}

// Go method set entry for the promoted 'pair.Second()' - selected through an interface embedded
// below a struct embed of mixedPair; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Second(this mixedPair recvᴛ) => recvᴛ.pair.Second();

partial struct nearPair {
    /*embed*/ internal ж<pairHolder> pairHolder;
    /*embed*/ internal pair pair;
    internal @string name;
}

// Go method set entry for the promoted 'pair.Second()' - provided ONLY by the embedded
// interface field in *nearPair's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static @string Second(this nearPair recvᴛ) => recvᴛ.pair.Second();

internal static @string First(this ref nearPair n) { return n.name + " first"u8; }

partial struct throughNear {
    /*embed*/ internal ж<nearPair> nearPair;
}

// Go method set entry for the promoted 'pair.Second()' - selected through an interface embedded
// below a struct embed of throughNear; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Second(this throughNear recvᴛ) => recvᴛ.pair.Second();

partial struct nearPairOnly {
    /*embed*/ internal pairHolder pairHolder;
    /*embed*/ internal pair pair;
}

partial struct otherPair {
}

internal static @string First(this otherPair _) { return "other first"; }
internal static @string Second(this otherPair _) { return "other second"; }

partial struct hiddenByField {
    /*embed*/ internal pairHolder pairHolder;
    internal @string pair;
}

// Go method set entry for the promoted 'pairHolder.First()' - selected through an interface embedded
// below a struct embed of hiddenByField; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string First(this hiddenByField recvᴛ) => recvᴛ.pairHolder.First();

// Go method set entry for the promoted 'pairHolder.Second()' - selected through an interface embedded
// below a struct embed of hiddenByField; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Second(this hiddenByField recvᴛ) => recvᴛ.pairHolder.Second();

partial struct hiddenByMethod {
    /*embed*/ internal pairHolder pairHolder;
}

// Go method set entry for the promoted 'pairHolder.First()' - selected through an interface embedded
// below a struct embed of hiddenByMethod; the struct or a shallower embed supplies its other methods.
internal static @string First⁔(/*this*/ hiddenByMethod recvᴛ) => recvᴛ.pairHolder.First();

// Go method set entry for the promoted 'pairHolder.Second()' - selected through an interface embedded
// below a struct embed of hiddenByMethod; the struct or a shallower embed supplies its other methods.
internal static @string Second⁔(/*this*/ hiddenByMethod recvᴛ) => recvᴛ.pairHolder.Second();

internal static @string pair⁔(/*this*/ hiddenByMethod _) { return "a method"; }

partial struct libHolder {
    /*embed*/ public EmbeddedIfaceSecondAssert.ifacelib_package.Pair Pair;
}

partial struct ownHolder {
    /*embed*/ public Pair Pair;
}

partial interface Pair {
    @string Third();
}

partial struct third {
}

internal static @string Third(this third _) { return "third"; }

partial struct hiddenByTwo {
    /*embed*/ internal libHolder libHolder;
    /*embed*/ internal ownHolder ownHolder;
}

// Go method set entry for the promoted 'libHolder.Other()' - selected through an interface embedded
// below a struct embed of hiddenByTwo; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Other(this hiddenByTwo recvᴛ) => recvᴛ.libHolder.Other();

// Go method set entry for the promoted 'ownHolder.Third()' - selected through an interface embedded
// below a struct embed of hiddenByTwo; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Third(this hiddenByTwo recvᴛ) => recvᴛ.ownHolder.Third();

partial struct hiddenInLib {
    /*embed*/ public EmbeddedIfaceSecondAssert.ifacelib_package.Failure Failure;
}

// Go method set entry for the promoted 'Failure.Error()' - selected through an interface embedded
// below a struct embed of hiddenInLib; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Error(this hiddenInLib recvᴛ) => recvᴛ.Failure.Error();

internal static @string Text(this hiddenInLib h) { return "own "u8 + h.Failure.Text(); }

partial struct Registry {
    /*embed*/ public ж<EmbeddedIfaceSecondAssert.ifacelib_package.Option> Option;
}

// Go method set entry for the promoted 'ΔRegistry.Entry()' - selected through an interface embedded
// below a struct embed of Registry; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Entry(this Registry recvᴛ) => recvᴛ.ΔRegistry.Entry();

partial struct lowOption {
    /*embed*/ public EmbeddedIfaceSecondAssert.ifacelib_package.Option Option;
}

partial struct twoDepths {
    /*embed*/ public ж<EmbeddedIfaceSecondAssert.ifacelib_package.Option> Option;
    /*embed*/ internal lowOption lowOption;
}

// Go method set entry for the promoted 'Registry.Entry()' - selected through an interface embedded
// below a struct embed of twoDepths; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Entry(this twoDepths recvᴛ) => recvᴛ.Registry.Entry();

partial struct lowEntry {
    /*embed*/ public EmbeddedIfaceSecondAssert.ifacelib_package.Word Word;
}

partial struct lowerEntry {
    /*embed*/ internal lowEntry lowEntry;
}

partial struct twoProviders {
    /*embed*/ public EmbeddedIfaceSecondAssert.ifacelib_package.Option Option;
    /*embed*/ internal lowerEntry lowerEntry;
}

// Go method set entry for the promoted 'Registry.Entry()' - selected through an interface embedded
// below a struct embed of twoProviders; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Entry(this twoProviders recvᴛ) => recvᴛ.Registry.Entry();

partial struct hiddenByNumber {
    public nint Registry;
    /*embed*/ public ж<EmbeddedIfaceSecondAssert.ifacelib_package.Option> Option;
}

// Go method set entry for the promoted 'Option.Value.Entry()' - selected through an interface embedded
// below a struct embed of hiddenByNumber; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Entry(this hiddenByNumber recvᴛ) => recvᴛ.Option.Value.Entry();

partial struct Reader {
    /*embed*/ public io_package.Reader ΔReader;
    public nint N;
}

partial struct Doc {
    /*embed*/ public Reader Reader;
}

// Go method set entry for the promoted 'Reader.Read()' - selected through an interface embedded
// below a struct embed of Doc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static (nint, error) Read(this Doc recvᴛ, slice<byte> p) => recvᴛ.Reader.Read(p);

partial struct PointerDoc {
    /*embed*/ public ж<Reader> Reader;
    public @string Title;
}

// Go method set entry for the promoted 'Reader.Value.Read()' - selected through an interface embedded
// below a struct embed of PointerDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static (nint, error) Read(this PointerDoc recvᴛ, slice<byte> p) => recvᴛ.Reader.Value.Read(p);

partial struct DeepDoc {
    /*embed*/ public Doc Doc;
}

// Go method set entry for the promoted 'Doc.Read()' - selected through an interface embedded
// below a struct embed of DeepDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static (nint, error) Read(this DeepDoc recvᴛ, slice<byte> p) => recvᴛ.Doc.Read(p);

partial struct ReadWriter {
    /*embed*/ public Reader Reader;
    /*embed*/ public io_package.Writer Writer;
}

// Go method set entry for the promoted 'Reader.Read()' - selected through an interface embedded
// below a struct embed of ReadWriter; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static (nint, error) Read(this ReadWriter recvᴛ, slice<byte> p) => recvᴛ.Reader.Read(p);

partial struct figure {
    /*embed*/ public ifacelibꓸFigure Figure;
    public nint Area;
}

// Go method set entry for the promoted 'Figure.Name()' - provided ONLY by the embedded
// interface field in *figure's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static @string Name(this figure recvᴛ) => recvᴛ.Figure.Name();

// Go method set entry for the promoted 'Figure.seal()' - provided ONLY by the embedded
// interface field in *figure's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] [global::go.golib.GoPromotedFrom(typeof(global::go.EmbeddedIfaceSecondAssert.shapes_package.Shape))] internal static void seal(this figure recvᴛ) => recvᴛ.Figure.seal();

partial struct Drawing {
    /*embed*/ internal figure figure;
}

// Go method set entry for the promoted 'Figure.Name()' - selected through an interface embedded
// below a struct embed of Drawing; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this Drawing recvᴛ) => recvᴛ.Figure.Name();

// Go method set entry for the promoted 'Figure.seal()' - selected through an interface embedded
// below a struct embed of Drawing; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.EmbeddedIfaceSecondAssert.shapes_package.Shape))] internal static void seal(this Drawing recvᴛ) => recvᴛ.Figure.seal();

partial struct PointerDrawing {
    /*embed*/ internal ж<figure> figure;
}

// Go method set entry for the promoted 'Figure.Name()' - selected through an interface embedded
// below a struct embed of PointerDrawing; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Name(this PointerDrawing recvᴛ) => recvᴛ.Figure.Name();

// Go method set entry for the promoted 'Figure.seal()' - selected through an interface embedded
// below a struct embed of PointerDrawing; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.EmbeddedIfaceSecondAssert.shapes_package.Shape))] internal static void seal(this PointerDrawing recvᴛ) => recvᴛ.Figure.seal();

partial struct NV {
    /*embed*/ public Worker Worker;
}

partial interface Source<T> {
    T Next();
    @string Name();
}

partial struct sourceImpl {
}

internal static nint Next(this sourceImpl _) { return 7; }
internal static @string Name(this sourceImpl _) { return "source"; }

partial struct wrapG {
    /*embed*/ public Source<nint> Source;
}

partial struct outerG {
    /*embed*/ internal wrapG wrapG;
}

partial struct nameOwn {
}

internal static @string Name(this nameOwn _) { return "own name"; }

partial struct partialG {
    /*embed*/ internal nameOwn nameOwn;
    /*embed*/ internal wrapG wrapG;
}

// Go method set entry for the promoted 'Source.Next()' - selected through an interface embedded
// below a struct embed of partialG; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static nint Next(this partialG recvᴛ) => recvᴛ.Source.Next();

internal partial interface describe_type /*dyn*/ {
    @string name();
}

internal static partial void describe(@string label, any v) {
    var (n, okΔ1) = v._<namer>(ᐧ); if (okΔ1) {
        fmt.Printf("%-22s namer   true  %s\n"u8, label, n.name());
    } else {
        fmt.Printf("%-22s namer   false\n"u8, label);
    }

    var (w, okΔ2) = v._<worker>(ᐧ); if (okΔ2) {
        fmt.Printf("%-22s worker  true  %s\n"u8, label, w.run());
    } else {
        fmt.Printf("%-22s worker  false\n"u8, label);
    }

    var (_, ok) = v._<lacker>(ᐧ);
    fmt.Printf("%-22s lacker  %v\n"u8, label, ok);

    (_, ok) = v._<describe_type>(ᐧ);
    fmt.Printf("%-22s literal %v\n"u8, label, ok);

    switch (v.type()) {
    case {} Δx when Δx._<lacker>(out var x): {
        fmt.Printf("%-22s switch  lacker\n"u8, label);
        break;
    }
    case {} Δx when Δx._<namer>(out var x): {
        fmt.Printf("%-22s switch  namer %s\n"u8, label, x.name());
        break;
    }
    default: {
        var x = v;
        fmt.Printf("%-22s switch  default\n"u8, label);
        break;
    }}
}

partial struct overOpen {
    /*embed*/ public ifacelibꓸOpen Open;
}

partial struct overOpenPointer {
    /*embed*/ public ж<ifacelibꓸOpen> Open;
}

partial struct overShown {
    /*embed*/ public EmbeddedIfaceSecondAssert.ifacelib_package.Shown Shown;
}

// Go method set entry for the promoted 'Shown.Error()' - selected through an interface embedded
// below a struct embed of overShown; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Error(this overShown recvᴛ) => recvᴛ.Shown.Error();

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string highˢ = "high"u8;
private static readonly @string lowˢ = "low"u8;

internal partial interface main_type /*dyn*/ {
    @string Other();
}

internal partial interface main_typeᴛ1 /*dyn*/ {
    @string Second();
}

internal partial struct main_local /*dyn*/ {
    /*embed*/ internal pairHolder pairHolder;
    /*embed*/ internal firstOwn firstOwn;
}

// Go method set entry for the promoted 'pair.Second()' - selected through an interface embedded
// below a struct embed of main_local; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Second(this main_local recvᴛ) => recvᴛ.pair.Second();

internal partial interface main_typeᴛ2 /*dyn*/ {
    void Missing();
}

internal static partial void main() {
    describe("nv", new nv(worker: new impl(id: "a")));
    describe("*nv", Ꮡ(new nv(worker: new impl(id: "b"))));

    fmt.Println("wrap ifacelib.tagger", ifacelib.Tagged(new wrap(Hidden: new ifacelib.Impl(ID: "f"))));
    fmt.Println("*wrap ifacelib.tagger", ifacelib.Tagged(Ꮡ(new wrap(Hidden: new ifacelib.Impl(ID: "g")))));
    var (_, ok) = ((any)new wrap(Hidden: new ifacelib.Impl(ID: "h")))._<localTagger>(ᐧ);
    fmt.Println("wrap localTagger", ok);

    fmt.Println("outer ifacelib.tagger", ifacelib.Tagged(new outer(new wrap(Hidden: new ifacelib.Impl(ID: "i")))));
    fmt.Println("*outer ifacelib.tagger", ifacelib.Tagged(Ꮡ(new outer(new wrap(Hidden: new ifacelib.Impl(ID: "j"))))));
    fmt.Println("outerp ifacelib.tagger", ifacelib.Tagged(new outerp(Ꮡ(new wrap(Hidden: new ifacelib.Impl(ID: "k"))))));
    (_, ok) = ((any)new outer(new wrap(Hidden: new ifacelib.Impl(ID: "l"))))._<localTagger>(ᐧ);
    fmt.Println("outer localTagger", ok);
    (_, ok) = ((any)(Ꮡ(new outer(new wrap(Hidden: new ifacelib.Impl(ID: "m"))))))._<localTagger>(ᐧ);
    fmt.Println("*outer localTagger", ok);
    (_, ok) = ((any)new outerp(Ꮡ(new wrap(Hidden: new ifacelib.Impl(ID: "n")))))._<localTagger>(ᐧ);
    fmt.Println("outerp localTagger", ok);
    (_, ok) = ((any)new outer(new wrap(Hidden: new ifacelib.Impl(ID: "o"))))._<main_type>(ᐧ);
    fmt.Println("outer Other", ok);
    (_, ok) = ((any)(Ꮡ(new outer(new wrap(Hidden: new ifacelib.Impl(ID: "p"))))))._<main_type>(ᐧ);
    fmt.Println("*outer Other", ok);
    (_, ok) = ((any)new outerp(Ꮡ(new wrap(Hidden: new ifacelib.Impl(ID: "q")))))._<main_type>(ᐧ);
    fmt.Println("outerp Other", ok);

    fmt.Println("outer.Other()", new outer(new wrap(Hidden: new ifacelib.Impl(ID: "r"))).Other());
    fmt.Println("outerp.Other()", new outerp(Ꮡ(new wrap(Hidden: new ifacelib.Impl(ID: "s")))).Other());
    (_, ok) = ((any)new outer(new wrap(Hidden: new ifacelib.Impl(ID: "t"))))._<ifacelib.Hidden>(ᐧ);
    fmt.Println("outer ifacelib.Hidden", ok);

    fmt.Println("partial ifacelib.tagger", ifacelib.Tagged(new Δpartial(wrap: new wrap(Hidden: new ifacelib.Impl(ID: "u")))));
    (_, ok) = ((any)new Δpartial(wrap: new wrap(Hidden: new ifacelib.Impl(ID: "v"))))._<localTagger>(ᐧ);
    fmt.Println("partial localTagger", ok);
    var (h, okΔ1) = ((any)(Ꮡ(new Δpartial(wrap: new wrap(Hidden: new ifacelib.Impl(ID: "w"))))))._<ifacelib.Hidden>(ᐧ); if (okΔ1) {
        fmt.Println("*partial ifacelib.Hidden true ", h.Other());
    } else {
        fmt.Println("*partial ifacelib.Hidden false");
    }
    {
        var (s, okΔ2) = ((any)new mixedPair(pairHolder: new pairHolder(new pairImpl())))._<main_typeᴛ1>(ᐧ); if (okΔ2) {
            fmt.Println("mixedPair Second true ", s.Second());
        } else {
            fmt.Println("mixedPair Second false");
        }
    }
    var (p, okΔ3) = ((any)new mixedPair(pairHolder: new pairHolder(new pairImpl())))._<pair>(ᐧ); if (okΔ3) {
        fmt.Println("mixedPair pair true ", p.First(), "/", p.Second());
    } else {
        fmt.Println("mixedPair pair false");
    }
    fmt.Println("mixedPair.Second()", new mixedPair(pairHolder: new pairHolder(new pairImpl())).Second());

    var near = Ꮡ(new nearPair(Ꮡ(new pairHolder(new pairImpl())), new otherPair(), "near"));
    foreach (var (_, each) in range(slice<pair>([new nearPairжpair(near), new throughNear(near), new throughNearжpair(Ꮡ(new throughNear(near))), new nearPairOnly(new pairHolder(new pairImpl()), new otherPair())]))) {
        fmt.Println("pair beside a deeper pair", each.First(), "/", each.Second());
    }
    var (_, isPair) = ((any)(near.Value))._<pair>(ᐧ);
    fmt.Println("nearPair pair", isPair, (~near).pair.Second(), new throughNear(near).Second());

    var byField = new hiddenByField(new pairHolder(new pairImpl()), "a field");
    ref var byMethod = ref heap<hiddenByMethod>(out var ᏑbyMethod);
    byMethod = new hiddenByMethod(new pairHolder(new pairImpl()));
    var byTwo = new hiddenByTwo(new libHolder(new ifacelib.Impl(ID: "lib")), new ownHolder(new third()));
    fmt.Println("hidden by", byField.pair, byField.First(), "/", byMethod.pair(), byMethod.Second());
    fmt.Println("hidden by two", byTwo.Other(), "/", byTwo.Third());
    var inLib = new hiddenInLib(ifacelib.NewFailure(errors.New("an error")));
    fmt.Println("hidden in lib", inLib.Text(), "/", inLib.Failure.Error());
    foreach (var (_, v) in range(slice<any>([byField, ᏑbyMethod, byTwo]))) {
        var (_, isPairΔ1) = v._<pair>(ᐧ);
        var (_, isLibPair) = v._<ifacelib.Pair>(ᐧ);
        var (_, isOwnPair) = v._<Pair>(ᐧ);
        fmt.Println("hidden is", isPairΔ1, isLibPair, isOwnPair);
    }

    ref var doc = ref heap<Doc>(new Doc(new Reader(new strings_ReaderжReader(strings.NewReader("abcdefghijklmno")), 1)), out var Ꮡdoc);
    ref var pointerDoc = ref heap<PointerDoc>(new PointerDoc(Ꮡdoc.ᏑReader, "title"), out var ᏑpointerDoc);
    var read = doc.Reader.ΔReader.Read;
    Δio.Reader reader = new DeepDoc(doc);
    foreach (var (_, next) in range(slice<Func<slice<byte>, (nint, error)>>([doc.Reader.ΔReader.Read, pointerDoc.Reader.Value.ΔReader.Read, new DeepDoc(doc).Doc.Reader.ΔReader.Read, read, reader.Read]))) {
        var buffer = new slice<byte>(2);
        var (nΔ1, errΔ1) = next(buffer);
        fmt.Println("doc read", nΔ1, errΔ1, (@string)buffer);
    }
    foreach (var (_, v) in range(slice<any>([doc, ᏑpointerDoc, new DeepDoc(doc)]))) {
        var (r, okΔ4) = v._<Δio.Reader>(ᐧ); if (okΔ4) {
            var buffer = new slice<byte>(1);
            var (nΔ2, errΔ2) = r.Read(buffer);
            fmt.Println("doc any", nΔ2, errΔ2, (@string)buffer);
        }
    }
    ref var written = ref heap(new strings.Builder(), out var Ꮡwritten);
    var both = new ReadWriter(doc.Reader, new strings_BuilderжWriter(Ꮡwritten));
    var (copied, err) = Δio.Copy(both, both);
    fmt.Println("doc copy", copied, err, written.String());

    ref var high = ref heap<ifacelib.Option>(out var Ꮡhigh);
    high = new ifacelib.Option(Registry: ((ifacelib.Word)(@string)highˢ));
    ref var low = ref heap<ifacelib.Option>(out var Ꮡlow);
    low = new ifacelib.Option(Registry: ((ifacelib.Word)(@string)lowˢ));
    ifacelib.Registry registry = new Registry(Ꮡhigh);
    ref var depths = ref heap<twoDepths>(out var Ꮡdepths);
    depths = new twoDepths(Ꮡhigh, new lowOption(low));
    var providers = new twoProviders(high, new lowerEntry(new lowEntry((@string)"lower")));
    fmt.Println("registry", registry.Entry(), new Registry(Ꮡlow).Entry(), depths.Entry(), providers.Entry());
    foreach (var (_, v) in range(slice<any>([new Registry(Ꮡhigh), Ꮡ(new Registry(Ꮡlow)), depths, Ꮡdepths, providers]))) {
        var (r, okΔ5) = v._<ifacelib.Registry>(ᐧ); if (okΔ5) {
            fmt.Println("registry", r.Entry());
        }
    }
    var byNumber = new hiddenByNumber(5, Ꮡhigh);
    registry = byNumber;
    fmt.Println("hidden by number", byNumber.Registry, byNumber.Entry(), registry.Entry());
    ref var square = ref heap<figure>(new figure(new shapes.Square(Side: 3), 5), out var Ꮡsquare);
    var evalᴛ1 = new Drawing(square).Name();
    var evalᴛ2 = new PointerDrawing(Ꮡsquare).Name();
    var evalᴛ3 = square.Figure.Area();
    fmt.Println("figure", evalᴛ1, new Drawing(square).Area, evalᴛ2, evalᴛ3);
    var (_, isShape) = ((any)new Drawing(square))._<shapes.Shape>(ᐧ);
    var (_, hasName) = ((any)new PointerDrawing(Ꮡsquare))._<Namer>(ᐧ);
    fmt.Println("figure is", isShape, hasName);
    var inFunction = new main_local(pairHolder: new pairHolder(new pairImpl()));
    fmt.Println("local", inFunction.First(), "/", inFunction.Second());

    {
        var (s, okΔ6) = ((any)new outerG(new wrapG(new sourceImpl())))._<Source<nint>>(ᐧ); if (okΔ6) {
            fmt.Println("outerG Source[int] true ", s.Next(), s.Name());
        } else {
            fmt.Println("outerG Source[int] false");
        }
    }
    fmt.Println("outerG.Next()", new outerG(new wrapG(new sourceImpl())).Next(), "partialG.Next()", new partialG(wrapG: new wrapG(new sourceImpl())).Next(), new partialG().Name());

    any e = new NV(Worker: new impl(id: "e"));
    (var n, ok) = e._<Namer>(ᐧ);
    var nʗ1 = n;
    var evalᴛ4 = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] @string () => {
        if (ok) {
            return nʗ1.Name();
        }
        return "";
    })();
    fmt.Println("NV Namer", ok, evalᴛ4);
    (_, ok) = e._<main_typeᴛ2>(ᐧ);
    fmt.Println("NV Missing", ok);

    ref var open = ref heap<ifacelibꓸOpen>(out var Ꮡopen);
    (open, var shown) = ifacelib.NewCauses(errors.New("a cause"));
    fmt.Printf("%T %T %s\n"u8, new overOpen(open), new overOpenPointer(Ꮡopen), new overShown(shown).Shown.Error());
}

} // end main_package
