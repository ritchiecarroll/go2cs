global using A = go.@string;

namespace go;

using fmt = fmt_package;
using strings = strings_package;
using names = TupleEmptyLiteralNamedString.names_package;
using TupleEmptyLiteralNamedString;

partial class main_package {

partial struct nameSuffix /*@string*/;

internal static names.Name /*name*/ Pop(this ref nameSuffix s) {
    names.Name name = default;

    nint i = strings.IndexByte((@string)(s), (byte)'.'); if (i >= 0) {
        (name, s) = ((names.Name)(@string)((s).slice(0, i)), (s).slice(i + 1));
    } else {
        (name, s) = ((names.Name)(@string)(s), (@string)"");
    }
    return name;
}

internal static (names.FullName, @string) scopeOf(names.FullName scope, @string @ref) {
    if (strings.HasPrefix(@ref, ".")) {
        (scope, @ref) = ((@string)"", @ref[1..]);
    }
    return (scope, @ref);
}

partial struct N /*@string*/;

partial struct N2 /*@string*/;

internal static (N, N2, nint) chain() {
    N n = (@string)"n";
    N2 n2 = (@string)"n2";
    nint k = default;
    (n, k) = ((@string)"", 1);
    (n2, k) = ((@string)"", k + 1);
    return (n, n2, k);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string setˢ = "set"u8;

internal static (nameSuffix, nint) forInit() {
    nint n = 0;
    nameSuffix s = (nameSuffix)(@string)setˢ;
    for ((s, n) = ((@string)"", 0); n < 3; n++) {
    }
    return (s, n);
}

internal static (@string, nint) plain() {
    @string s = "x";
    nint k = 0;
    (s, k) = ("", 1);
    return (s, k);
}

internal static nameSuffix nonEmpty() {
    nameSuffix a = default;
    nint k = default;
    (a, k) = ((@string)"x.y", 2);
    _ = k;
    return a;
}

internal static (T, nint) generic<T>(T seed)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var t = seed;
    nint k = 0;
    (t, k) = (builtin.StringToType<T>((@string)""u8), 1);
    return (t, k);
}

internal static @string show<S>(S s)
    where S : /* ~string */ IByteSeq<S, byte>, IAdditionOperators<S, S, S>, IEqualityOperators<S, S, bool>, IComparisonOperators<S, S, bool>, new()
{ return "["u8 + s.ToGoString() + "]"u8; }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string fieldKindˢ = "Field.Kind"u8;
private static readonly @string googleProtobufˢ = "google.protobuf"u8;
private static readonly @string googleProtobufAnyˢ = "google.protobuf.Any"u8;
private static readonly @string seedˢ = "seed"u8;

internal static void main() {
    nameSuffix s = (nameSuffix)(@string)fieldKindˢ;
    fmt.Println("pop:", s.Pop(), s.Pop(), s.Pop(), show(s));

    var (scope, @ref) = scopeOf(googleProtobufˢ, ".pkg.Message");
    fmt.Println("scope:", show(scope), @ref);
    (scope, @ref) = scopeOf(((names.FullName)(@string)googleProtobufAnyˢ).Parent(), "Field");
    fmt.Println("scope:", show(scope), @ref);

    var (n, n2, k) = chain();
    fmt.Println("chain:", show(n), show(n2), k);

    var (fs, fn) = forInit();
    fmt.Println("for-init:", show(fs), fn);

    var (p, pk) = plain();
    var (g, gk) = generic<nameSuffix>(seedˢ);
    fmt.Println("controls:", show(p), pk, show(nonEmpty()), show(g), gk);
}

} // end main_package
