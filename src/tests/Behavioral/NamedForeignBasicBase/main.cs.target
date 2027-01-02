namespace go;

using fmt = fmt_package;
using sort = sort_package;
using time = time_package;
using basics = NamedForeignBasicBase.basics_package;
using NamedForeignBasicBase;

partial class main_package {

partial struct @ref /*@string*/;

partial struct count /*num:int64*/;

partial struct ratio /*num:float64*/;

partial struct flag /*bool*/;

partial struct name /*@string*/;

partial struct dur /*num:int64*/;

internal static void main() {
    @string s = "abc";
    @ref r = (@ref)("sha256:"u8 + s);
    @ref r2 = (@ref)(@string)((basics.Digest)(@string)"sha256:def");
    fmt.Println(r, r2, (@string)r, len(r), r < r2, r == "sha256:abc"u8, r + "!"u8);
    fmt.Printf("%v %s %q %T\n"u8, r, r, r, r);
    fmt.Println(((basics.Digest)(@string)r).Algorithm(), ((basics.Digest)(@string)r2) == "sha256:def"u8);

    var c = (count)41;
    c++;
    fmt.Println(c, (int64)c, c * 2, (basics.Ticks)(int64)c);
    fmt.Printf("%v %d %T\n"u8, c, c, c);

    var q = (ratio)1.5D;
    fmt.Println(q, q * 2D, (float64)q + 0.25D, (basics.Ratio)(float64)q);

    var f = (flag)true;
    fmt.Println(f, ((flag)(!(bool)f)), (bool)f, (basics.Flag)(bool)f);

    name n = (name)(@string)((basics.Name)(@string)"chained");
    fmt.Println(n, (@string)n, (basics.Name)(@string)n);

    var x = 1500 * time.Millisecond;
    var d = (dur)(int64)x;
    fmt.Println(d, (int64)d, d + 1, (time.Duration)(int64)d);
    fmt.Printf("%v %d %T\n"u8, d, d, d);

    var m = new map<@ref, nint>{[r] = 1, [r2] = 2};
    var keys = new slice<@string>(0, len(m));
    foreach (var (k, _) in m) {
        keys = append(keys, (@string)k);
    }
    sort.Strings(keys);
    fmt.Println(keys, m[((@ref)(@string)"sha256:abc")]);
}

} // end main_package
