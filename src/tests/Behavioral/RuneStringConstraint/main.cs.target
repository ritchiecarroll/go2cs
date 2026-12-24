namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface text<ΔT> {
    //  Type constraints: ~string | ~[]rune
    // Derived operators: none
}

partial struct named /*@string*/;

partial struct runes /*[]rune*/;

internal static bool containsAny<T>(rune r, T s)
    where T : /* string | []rune */ new()
{
    foreach (var (_, c) in range(ConvertToRunes(s))) {
        if (c == r) {
            return true;
        }
    }

    return false;
}

internal static slice<rune> toRunes<T>(T s)
    where T : /* text = ~string | ~[]rune */ new()
{ return ConvertToRunes(s); }

internal static @string toString<T>(T s)
    where T : /* text = ~string | ~[]rune */ new()
{ return RunesToString(s); }

internal static nint /*total*/ weigh<T>(T s)
    where T : /* text = ~string | ~[]rune */ new()
{
    nint total = default;

    foreach (var (i, c) in range(ConvertToRunes(s))) {
        total += i * (nint)c;
    }

    return total + len(RunesToString(s));
}

partial struct buffer<T>
    where T : /* text = ~string | ~[]rune */ new()
{
    internal T value;
}

internal static @string reversed<T>(this buffer<T> b)
    where T : /* text = ~string | ~[]rune */ new()
{
    var source = ConvertToRunes(b.value);
    var result = new slice<rune>(0, len(source));

    for (nint i = len(source) - 1; i >= 0; i--) {
        result = append(result, source[i]);
    }

    return (@string)result;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string hLloˢ = "héllo"u8;
private static readonly @string abcˢ = "abc"u8;

internal static void main() {
    fmt.Println(containsAny((rune)'é', hLloˢ), containsAny((rune)'x', hLloˢ), containsAny((rune)'b', slice<rune>(['a', 'b'])));

    var source = slice<rune>((@string)"日本é");
    fmt.Println(toRunes((@string)"日本é"), toRunes(source), toRunes((named)(@string)"n"), toRunes((runes)source));
    fmt.Println(toString((@string)"s"), toString(source), toString((named)(@string)"q"), toString((runes)slice<rune>((@string)"r"u8)));

    var shared = toRunes(source);
    shared[0] = 'Z';
    var defined = toRunes((runes)source);
    defined[1] = 'Y';
    var evalᴛ1 = source[..1];
    var evalᴛ2 = toRunes(evalᴛ1);
    var evalᴛ3 = len(evalᴛ2);
    var evalᴛ4 = source[..1];
    var evalᴛ5 = toRunes(evalᴛ4);
    fmt.Println((@string)source, evalᴛ3, cap(evalᴛ5));

    fmt.Println(toRunes(((@string)(new byte[]{0x61, 0xff, 0x62}))), toRunes((@string)""), toRunes((@string)"") == nil, toRunes(slice<rune>(default)) == nil, toRunes((runes)default) == nil);
    fmt.Printf("%q %q\n"u8, toString(slice<rune>(['a', 0xD800, 0x110000, -1])), toString(slice<rune>(default)));
    fmt.Println(weigh(abcˢ), weigh(slice<rune>((@string)"abc")), weigh((named)(@string)"é"));
    fmt.Println(new buffer<@string>("héllo").reversed(), new buffer<runes>((runes)slice<rune>((@string)"abc"u8)).reversed());
}

} // end main_package
