namespace go;

using bytes = bytes_package;
using gob = encoding.gob_package;
using json = encoding.json_package;
using xml = encoding.xml_package;
using fmt = fmt_package;
using os = os_package;
using sort = sort_package;
using strings = strings_package;
using lib = AotDecodeStructValues.lib_package;
using AotDecodeStructValues;
using System.Runtime.CompilerServices;
using encoding;
using Δio = io_package;

partial class main_package {

public partial struct jInner {
    public nint A;
    public @string B;
}

partial struct jMapValue {
    public map<@string, jInner> ByKey;
}

public partial struct jElem {
    public float64 X;
    public slice<@string> T;
}

partial struct jSliceElem {
    public slice<jElem> List;
}

public partial struct jArr {
    public bool Y;
    public uint8 N;
}

partial struct jArrayElem {
    public array<jArr> Arr = new(2);
}

public partial struct jLeaf {
    public nint Z;
}

public partial struct jMid {
    public map<@string, jLeaf> Leaf;
}

partial struct jNested {
    public ж<jMid> Mid;
}

public partial struct jKey {
    public @string P, Q;
}

public static (slice<byte>, error) MarshalText(this jKey k) { return (slice<byte>(k.P + "/" + k.Q), default); }

public static error UnmarshalText(this ref jKey k, slice<byte> b) {
    var (p, q, _) = strings.Cut((@string)b, "/");
    (k.P, k.Q) = (p, q);
    return default;
}

partial struct jKeyed {
    public map<jKey, nint> Count;
}

partial struct jChanField {
    public channel<nint> C; /*`json:"-"`*/
    public nint N;
}

public partial struct gInner {
    public nint A;
    public @string B;
}

partial struct gMapValue {
    public map<@string, gInner> ByKey;
    public @string Name;
}

public partial struct gElem {
    public float64 X;
}

partial struct gSliceElem {
    public slice<gElem> List;
}

public partial struct gArr {
    public nint Y;
}

partial struct gArrayElem {
    public array<gArr> Arr = new(2);
}

public partial struct gLeaf {
    public nint Z;
}

public partial struct gMid {
    public map<@string, gLeaf> Leaf;
}

partial struct gNested {
    public ж<gMid> Mid;
}

public partial struct gKey {
    public @string P, Q;
}

partial struct gKeyed {
    public map<gKey, nint> Count;
}

public partial struct gPKey {
    public @string S;
}

partial struct gPointerKey {
    public map<ж<gPKey>, nint> ByPtr;
    public channel<nint> C;
    public nint N;
}

public partial struct xItem {
    public @string Name; /*`xml:"name"`*/
    public nint Qty; /*`xml:"qty"`*/
}

partial struct xOrder {
    public xml.Name XMLName; /*`xml:"order"`*/
    public slice<xItem> Items; /*`xml:"item"`*/
}

public partial struct celsius /*num:float64*/;

public partial struct label /*@string*/;

public partial struct tags /*[]@string*/;

partial struct nNamed {
    public map<@string, celsius> Temp;
    public map<@string, label> Label;
    public map<@string, tags> Tags;
}

partial struct Meta {
    public @string Source;
}

partial struct Trace {
    public nint ID;
}

partial struct Event {
    /*embed*/ public Meta Meta;
    /*embed*/ public ж<Trace> Trace;
    public @string Name; /*`json:"name"`*/
}

internal partial struct UnmarshalJSON_Alias /*Event*/;

public static error UnmarshalJSON(this ж<Event> Ꮡe, slice<byte> b) {
    return json.Unmarshal(b, Ꮡe.Reinterpret<Event, UnmarshalJSON_Alias>().OrTypedNil());
}

partial struct stamped /*global::go.AotDecodeStructValues.lib_package.Stamped*/;

public partial struct genInner {
    public nint N;
}

partial struct genOuter {
    public map<@string, genInner> M;
}

internal static (T, error) decodeJSON<T>(@string data) {
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    var err = json.Unmarshal(slice<byte>(data), Ꮡv);
    return (v.ΔCopy(), err);
}

internal static partial void run(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("run.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%s: recovered: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void check(@string name, error err) {
    if (err != nil) {
        fmt.Printf("%s: error: %v\n"u8, name, err);
    }
}

internal static partial void jsonRoundTrip<T>(@string name, @string data) {
    run(name, [GoFunc("jsonRoundTrip[...].func1")] () => {
        ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
        check(name + " unmarshal"u8, json.Unmarshal(slice<byte>(data), Ꮡv));
        fmt.Printf("%s decoded: %+v\n"u8, name, (v.ΔCopy()).OrTypedNilOf());
        var (@out, err) = json.Marshal((v.ΔCopy()).OrTypedNilOf());
        check(name + " marshal"u8, err);
        fmt.Printf("%s encoded: %s\n"u8, name, @out);
    });
}

internal static partial void gobRoundTrip<T>(@string name, T @in, Func<T, @string> show) {
    @in = @in.ΔCopy();

    run(name, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("gobRoundTrip[...].func1")] () => {
        ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
        check(name + " encode"u8, gob.NewEncoder(new bytes_BufferжWriter(Ꮡbuf)).Encode((@in.ΔCopy()).OrTypedNilOf()));
        ref var @out = ref heap(builtin.GoZero<T>(), out var Ꮡout);
        check(name + " decode"u8, gob.NewDecoder(new bytes_BufferжReader(Ꮡbuf)).Decode(Ꮡout));
        fmt.Printf("%s decoded: %s\n"u8, name, show(@out));
    });
}

internal static @string plus<T>(T v) {
    v = v.ΔCopy();

    return fmt.Sprintf("%+v"u8, (v).OrTypedNilOf());
}

internal static partial void main() {
    @string only = "";
    if (len(os.Args) > 1) {
        only = os.Args[1];
    }
    [GoFunc("main.func1")] bool want(@string group) => only == ""u8 || only == group;

    if (want("1")) {
        jsonRoundTrip<jMapValue>("1 json map value", @"{""ByKey"":{""a"":{""A"":1,""B"":""x""},""b"":{""A"":2,""B"":""y""}}}");
    }
    if (want("2")) {
        jsonRoundTrip<jSliceElem>("2 json slice element", @"{""List"":[{""X"":1.5,""T"":[""p"",""q""]},{""X"":-2,""T"":null}]}");
    }
    if (want("3")) {
        jsonRoundTrip<jArrayElem>("3 json array element", @"{""Arr"":[{""Y"":true,""N"":7},{""Y"":false,""N"":255}]}");
    }
    if (want("4")) {
        run("4 json nested pointer", [GoFunc("main.func2")] () => {
            ref var v = ref heap(new jNested(), out var Ꮡv);
            check("4 unmarshal", json.Unmarshal(slice<byte>(@"{""Mid"":{""Leaf"":{""k"":{""Z"":9},""j"":{""Z"":-1}}}}"u8), Ꮡv));
            fmt.Printf("4 json nested pointer decoded: %+v\n"u8, v.Mid.Value);
            var (@out, err) = json.Marshal(v);
            check("4 marshal", err);
            fmt.Printf("4 json nested pointer encoded: %s\n"u8, @out);
        });
    }
    if (want("5")) {
        jsonRoundTrip<jKeyed>("5 json struct map key", @"{""Count"":{""a/b"":3,""c/d"":4}}");
    }
    if (want("6")) {
        run("6 json chan field", [GoFunc("main.func3")] () => {
            ref var v = ref heap(new jChanField(), out var Ꮡv);
            check("6 unmarshal", json.Unmarshal(slice<byte>(@"{""N"":5}"u8), Ꮡv));
            fmt.Printf("6 json chan field decoded: N=%d chan nil %v\n"u8, v.N, v.C == nil);
            var (@out, err) = json.Marshal(v);
            check("6 marshal", err);
            fmt.Printf("6 json chan field encoded: %s\n"u8, @out);
        });
    }
    if (want("7")) {
        gobRoundTrip<gMapValue>("7 gob map value", new gMapValue(ByKey: new map<@string, gInner>{["a"] = new(1, "x"), ["b"] = new(2, "y")}, Name: "n"), plus<gMapValue>);
    }
    if (want("8")) {
        gobRoundTrip<gSliceElem>("8 gob slice element", new gSliceElem(List: [new(1.5D), new(-2D)]), plus<gSliceElem>);
    }
    if (want("9")) {
        gobRoundTrip<gArrayElem>("9 gob array element", new gArrayElem(Arr: array<gArr>([new(3), new(4)])), plus<gArrayElem>);
    }
    if (want("10")) {
        gobRoundTrip("10 gob nested pointer", new gNested(Mid: Ꮡ(new gMid(Leaf: new map<@string, gLeaf>{["k"] = new(9)}))),
            [GoFunc("main.func4")] (gNested v) => fmt.Sprintf("%+v"u8, v.Mid.Value));
    }
    if (want("11")) {
        gobRoundTrip<gKeyed>("11 gob struct map key", new gKeyed(Count: new map<gKey, nint>{[new("a", "b")] = 3, [new("c", "d")] = 4}), plus<gKeyed>);
    }
    if (want("12")) {
        gobRoundTrip("12 gob pointer map key and chan field",
            new gPointerKey(ByPtr: new map<ж<gPKey>, nint>{[Ꮡ(new gPKey("k1"))] = 1, [Ꮡ(new gPKey("k2"))] = 2}, C: new channel<nint>(0), N: 5),
            [GoFunc("main.func5")] (gPointerKey v) => {
                slice<@string> keys = default;
                foreach (var (k, n) in v.ByPtr) {
                    keys = append(keys, fmt.Sprintf("%s=%d"u8, k.S, n));
                }
                sort.Strings(keys);
                return fmt.Sprintf("%v N=%d chan nil %v"u8, keys, v.N, v.C == nil);
            });
    }
    if (want("13")) {
        run("13 xml slice element", [GoFunc("main.func6")] () => {
            ref var o = ref heap(new xOrder(), out var Ꮡo);
            check("13 unmarshal", xml.Unmarshal(slice<byte>(@"<order><item><name>a</name><qty>1</qty></item><item><name>b</name><qty>2</qty></item></order>"u8), Ꮡo));
            fmt.Printf("13 xml slice element decoded: %+v\n"u8, o.Items);
            var (@out, err) = xml.Marshal(o);
            check("13 marshal", err);
            fmt.Printf("13 xml slice element encoded: %s\n"u8, @out);
        });
    }
    if (want("14")) {
        jsonRoundTrip<lib.Config>("14 json unimported map value", @"{""Name"":""c"",""Items"":{""i"":{""Code"":7,""Label"":""seven""}}}");
        run("14 gob unimported map value", [GoFunc("main.func7")] () => {
            ref var @in = ref heap(new lib.Config(), out var Ꮡin);
            check("14 seed", json.Unmarshal(slice<byte>(@"{""Name"":""g"",""Items"":{""j"":{""Code"":8,""Label"":""eight""}}}"u8), Ꮡin));
            ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
            check("14 encode", gob.NewEncoder(new bytes_BufferжWriter(Ꮡbuf)).Encode(@in));
            ref var @out = ref heap(new lib.Config(), out var Ꮡout);
            check("14 decode", gob.NewDecoder(new bytes_BufferжReader(Ꮡbuf)).Decode(Ꮡout));
            fmt.Printf("14 gob unimported map value decoded: %+v\n"u8, @out);
        });
    }
    if (want("15")) {
        run("15 json generic decode", [GoFunc("main.func8")] () => {
            var (v, err) = decodeJSON<genOuter>(@"{""M"":{""a"":{""N"":1},""b"":{""N"":2}}}");
            check("15 unmarshal", err);
            fmt.Println("15 json generic decode decoded:", len(v.M), v.M["a"].N, v.M["b"].N);
        });
    }
    if (want("16")) {
        jsonRoundTrip<nNamed>("16 json named map values", @"{""Temp"":{""t"":21.5},""Label"":{""l"":""x""},""Tags"":{""g"":[""a"",""b""]}}");
    }
    if (want("17")) {
        gobRoundTrip<nNamed>("17 gob named map values",
            new nNamed(Temp: new map<@string, celsius>{["t"] = 21.5D}, Label: new map<@string, label>{["l"] = (@string)"x"}, Tags: new map<@string, tags>{["g"] = slice<@string>(["a", "b"])}), plus<nNamed>);
    }
    if (want("18")) {
        run("18 json defined type with embeds", [GoFunc("main.func9")] () => {
            ref var e = ref heap<Event>(new Event(Trace: Ꮡ(new Trace())), out var Ꮡe);
            check("18 unmarshal", json.Unmarshal(slice<byte>(@"{""Source"":""s"",""ID"":7,""name"":""n""}"u8), Ꮡe));
            fmt.Println("18 json defined type with embeds decoded:", e.Source, e.ID, e.Name);
        });
    }
    if (want("19")) {
        run("19 json defined type over another package's struct", [GoFunc("main.func10")] () => {
            ref var v = ref heap(new lib.Stamped(), out var Ꮡv);
            check("19 unmarshal", json.Unmarshal(slice<byte>(@"{""By"":""b"",""Title"":""t""}"u8), Ꮡv.Reinterpret<lib.Stamped, stamped>()));
            fmt.Println("19 json defined type over another package's struct decoded:", v.By, v.Title);
        });
    }
}

} // end main_package
