namespace go;

using fmt = fmt_package;
using sort = sort_package;
using time = time_package;
using basics = NamedForeignBasicBase.basics_package;
using NamedForeignBasicBase;

partial class main_package {

partial struct @ref /*global::go.NamedForeignBasicBase.basics_package.Digest*/;

partial struct count /*global::go.NamedForeignBasicBase.basics_package.Ticks*/;

partial struct ratio /*global::go.NamedForeignBasicBase.basics_package.Ratio*/;

partial struct flag /*global::go.NamedForeignBasicBase.basics_package.Flag*/;

partial struct name /*global::go.NamedForeignBasicBase.basics_package.Name*/;

partial struct dur /*global::go.time_package.Duration*/;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string sha256Defˢ = "sha256:def"u8;
private static readonly @string chainedˢ = "chained"u8;
private static readonly @string sha256Abcˢ = "sha256:abc"u8;

internal static void main() {
    @string s = "abc";
    @ref r = (@ref)("sha256:"u8 + s);
    @ref r2 = (@ref)((basics.Digest)(@string)sha256Defˢ);
    fmt.Println(r, r2, (@string)r, len(r), r < r2, r == "sha256:abc"u8, r + "!"u8);
    fmt.Printf("%v %s %q %T\n"u8, r, r, r, r);
    fmt.Println(((basics.Digest)r).Algorithm(), ((basics.Digest)r2) == "sha256:def"u8);

    var c = (count)(basics.Ticks)41;
    c++;
    fmt.Println(c, (int64)c, c * 2, (basics.Ticks)c);
    fmt.Printf("%v %d %T\n"u8, c, c, c);

    var q = (ratio)(basics.Ratio)1.5D;
    fmt.Println(q, q * 2D, (float64)q + 0.25D, (basics.Ratio)q);

    var f = (flag)true;
    fmt.Println(f, ((flag)(!(bool)f)), (bool)f, (basics.Flag)f);

    name n = (name)((basics.Name)(@string)chainedˢ);
    fmt.Println(n, (@string)n, (basics.Name)n);

    var x = 1500 * time.Millisecond;
    var d = (dur)x;
    fmt.Println(d, (int64)d, d + 1, (time.Duration)d);
    fmt.Printf("%v %d %T\n"u8, d, d, d);

    var m = new map<@ref, nint>{[r] = 1, [r2] = 2};
    var keys = new slice<@string>(0, len(m));
    foreach (var (k, _) in m) {
        keys = append(keys, (@string)k);
    }
    sort.Strings(keys);
    fmt.Println(keys, m[((@ref)(@string)sha256Abcˢ)]);
}

} // end main_package
