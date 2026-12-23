namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedInt marker => 0xFFFD;

partial struct words /*[]uint16*/;

internal static void main() {
    slice<uint16> a = default;
    a = append(a, (uint16)(marker));
    a = append(a, (uint16)7, (uint16)8);
    uint16 v = 9;
    a = append(a, v);
    fmt.Println(len(a), a[0], a[1], a[2], a[3]);

    words w = default;
    w = append(w, (uint16)(marker), (uint16)1);
    fmt.Println(w[0], w[1]);

    slice<nint> ints = default;
    ints = append(ints, (nint)(-1));
    ints = append(ints, (nint)(+2));
    ints = append(ints, (nint)(~0));
    fmt.Println(ints[0], ints[1], ints[2]);

    slice<any> anys = default;
    var data = slice<byte>([7, 8, 9]);
    anys = append(anys.slice(0, len(anys), len(anys)), (any)(data));
    anys = append(anys, (any)((nint)5));
    fmt.Println(len(anys), len(anys[0]._<slice<byte>>()), anys[1]);

    appendStringConsts();
}

partial struct tags /*[]@string*/;

partial struct label /*@string*/;

partial struct labels /*[]label*/;

internal static readonly @string blank = ""u8;
internal static readonly @string fallback = "none"u8;

internal static tags kept;

internal static void appendStringConsts() {
    tags t = default;
    @string x = "x";
    t = append(t, (@string)(""u8));
    t = append(t, (@string)(@""u8));
    t = append(t, (@string)(""u8));
    t = append(t, (@string)"a", (@string)(""));
    t = append(t, (@string)("b"u8 + "c"u8));
    t = append(t, blank);
    t = append(t, x, (@string)(""));
    t = append(t, x, (@string)("d" + "e"));
    kept = append(kept, (@string)(""u8));
    fmt.Printf("%d %q %d\n"u8, len(t), t, len(kept));

    labels l = default;
    l = append(l, (label)(""u8));
    l = append(l, (label)((@string)"x"));
    l = append(l, (label)((@string)"y"), (label)((@string)"z"));
    l = append(l, (label)(fallback));
    l = append(l, (label)("p"u8 + "q"u8));
    l = append(l, (label)(blank), (label)(@string)"r");
    fmt.Printf("%d %q\n"u8, len(l), l);
}

} // end main_package
