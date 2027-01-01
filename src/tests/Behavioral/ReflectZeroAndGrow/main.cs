namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct NS /*@string*/;

partial struct NA /*[2]uint8*/;
partial struct NB /*[]byte*/;
partial struct NI /*num:nint*/;

public partial struct inner {
    public NS S;
    public nint N;
}

partial struct outer {
    public inner I;
    public NA A;
    public ж<nint> P;
    public slice<nint> Sl;
    public map<@string, nint> M;
    public error E;
}

internal static void z(@string label, any v) {
    var rv = reflect.ValueOf(v);
    fmt.Printf("%-22s kind=%-9v IsZero=%-5v"u8, label, rv.Kind(), rv.IsZero());
    switch (rv.Kind()) {
    case var ᴛ when ᴛ == reflect.String || ᴛ == reflect.Slice || ᴛ == reflect.Array || ᴛ == reflect.Map: {
        fmt.Printf(" Len=%d"u8, rv.Len());
        break;
    }}

    fmt.Println();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string valˢ = "val"u8;

internal static void main() {
    z("string non-empty", "val");
    z("string empty", "");
    z("NS non-empty", (NS)(@string)valˢ);
    z("NS empty", (NS)(@string)""u8);
    z("NI non-zero", (NI)3);
    z("NI zero", (NI)0);

    z("[2]uint8{1,2}", array<uint8>([1, 2]));
    z("[2]uint8{}", new uint8[]{}.array(2));
    z("NA{1,2}", new NA(new uint8[]{1, 2}.array()));
    z("NA{}", new NA(new uint8[2].array()));
    z("[3]string{'','',''}", new @string[]{}.array(3));
    z("[2]NS{'a',''}", array<NS>([(NS)(@string)"a", (NS)(@string)""u8]));

    z("NB(nil)", (NB)default);
    z("NB{}", new NB(new byte[]{}.slice()));
    z("[]byte(nil)", slice<byte>(default));
    z("[]byte{0}", slice<byte>([0]));
    map<@string, nint> nilMap = default;
    z("map nil", nilMap);
    z("map empty", new map<@string, nint>{});
    z("*int nil", (ж<nint>)nil);

    z("inner{}", new inner());
    z("inner{S:val}", new inner(S: ((NS)(@string)valˢ)));
    z("inner{N:1}", new inner(N: 1));
    z("outer{}", new outer());
    z("outer{A:NA{0,1}}", new outer(A: new NA(new uint8[]{0, 1}.array())));
    z("outer{I.S:x}", new outer(I: new inner(S: ((NS)(@string)"x"))));
    ref var n = ref heap<nint>(0, out var Ꮡn);
    z("outer{P:&n}", new outer(P: Ꮡn));
    z("outer{Sl:[]}", new outer(Sl: []));

    fmt.Println("any(NS(\"\")) IsZero:", reflect.ValueOf((any)((NS)(@string)""u8)).IsZero());
    fmt.Println("any(NS(\"v\")) IsZero:", reflect.ValueOf((any)((NS)(@string)"v")).IsZero());

    z("outer{E:nil}", new outer());
    z("outer{E:err}", new outer(E: errors.New("x")));
    var ev = reflect.ValueOf(Ꮡ(new outer())).Elem().FieldByName("E");
    fmt.Println("field E kind:", ev.Kind(), "IsZero:", ev.IsZero());
    var ev2 = reflect.ValueOf(Ꮡ(new outer(E: errors.New("x")))).Elem().FieldByName("E");
    fmt.Println("field E set kind:", ev2.Kind(), "IsZero:", ev2.IsZero());

    ref var s = ref heap<slice<byte>>(slice<byte>([1, 2, 3, 4]), out var Ꮡs);
    var rv = reflect.ValueOf(Ꮡs).Elem();
    rv.Grow(1);
    fmt.Println("Grow(1) len/cap:", rv.Len(), rv.Cap() >= 5, len(s), cap(s) >= 5);

    ref var empty = ref heap<slice<byte>>(out var Ꮡempty);
    var re = reflect.ValueOf(Ꮡempty).Elem();
    re.Grow(3);
    fmt.Println("Grow(3) from nil:", re.Len(), re.Cap() >= 3, empty == nil);

    ref var big = ref heap<slice<nint>>(new slice<nint>(2, 2), out var Ꮡbig);
    var rb = reflect.ValueOf(Ꮡbig).Elem();
    rb.Grow(8);
    rb.SetLen(3);
    rb.Index(2).SetInt(99);
    fmt.Println("Grow+SetLen:", len(big), big[2], cap(big) >= 10);

    ref var keep = ref heap<slice<nint>>(slice<nint>([7, 8]), out var Ꮡkeep);
    var rk = reflect.ValueOf(Ꮡkeep).Elem();
    rk.Grow(0);
    fmt.Println("Grow(0):", len(keep), keep[0], keep[1]);

    ref var spare = ref heap<slice<@string>>(slice<@string>(["a", "b", "c", "d"]), out var Ꮡspare);
    var rs = reflect.ValueOf(Ꮡspare).Elem();
    rs.SetLen(1);
    rs.Grow(9);
    rs.SetLen(6);
    fmt.Printf("Grow keeps spare elements: %q\n"u8, spare);
    ref var rows = ref heap<slice<array<nint>>>(GoReflect.WithElemDims(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4]), array<nint>([5, 6])}.slice(), 2)[..1], 2), out var Ꮡrows);
    var old = GoReflect.WithElemDims(rows[..3], 2);
    var rr = reflect.ValueOf(Ꮡrows.OrTypedNil(2L)).Elem();
    rr.Grow(4);
    rr.SetLen(5);
    rr.Index(1).Index(0).SetInt(30);
    rr.Index(4).Index(1).SetInt(9);
    var evalᴛ1 = rr.Cap();
    fmt.Println("Grow keeps spare arrays:", rows.OrTypedNil(2L), old.OrTypedNil(2L), evalᴛ1);

    var pairs = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var made = reflect.ValueOf(pairs.OrTypedNil(2L)).Convert(reflect.TypeOf(ж<array<array<nint>>>.NilBoxOfDims(2L, 2L)).Elem());
    pairs[1][0] = 30;
    fmt.Println("Convert to an array copies:", made, pairs.OrTypedNil(2L));
}

} // end main_package
