namespace go;

using fmt = fmt_package;
using ꓸꓸꓸbyte = variadic<byte>;
using ꓸꓸꓸfloat32 = variadic<float32>;
using ꓸꓸꓸint64 = variadic<int64>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸsize = variadic<main_package.size>;
using ꓸꓸꓸstring = variadic<@string>;
using ꓸꓸꓸword = variadic<main_package.word>;

partial class main_package {

internal static slice<@string> order;

internal static void note(params ꓸꓸꓸstring tagsʗp) {
    var tags = tagsʗp.sslice();

    if (len(tags) == 0) {
        order = append(order, (@string)"note()");
        return;
    }
    foreach (var (_, t) in range(tags)) {
        order = append(order, "note("u8 + t + ")"u8);
    }
}

partial struct counter {
    internal nint n;
}

internal static void bump(this ref counter c, params ꓸꓸꓸnint deltasʗp) {
    var deltas = deltasʗp.sslice();

    if (len(deltas) == 0) {
        c.n++;
        return;
    }
    foreach (var (_, d) in range(deltas)) {
        c.n += d;
    }
}

internal static ж<counter> run() { GoFrame ᒐ = default; try {
    var c = Ꮡ(new counter());
    defer(() => note(), ref ᒐ);
    defer(() => note("a", "b"), ref ᒐ);
    var cʗ1 = c;
    defer(() => cʗ1.bump(), ref ᒐ);
    var cʗ2 = c;
    defer(() => cʗ2.bump(2, 3), ref ᒐ);
    order = append(order, (@string)"body");
    return c;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static channel<EmptyStruct> defaultDone = new channel<EmptyStruct>(0);

internal static void signalDone(params variadic<channel<EmptyStruct>> chansʗp) {
    var chans = chansʗp.sslice();

    if (len(chans) == 0) {
        close(defaultDone);
        return;
    }
    foreach (var (_, ch) in range(chans)) {
        close(ch);
    }
}

partial struct size /*num:nint*/;

partial struct tag {
    internal nint n;
}

internal static void bytes(this tag t, params ꓸꓸꓸbyte vʗp) {
    var v = vʗp.slice();

    fmt.Println("bytes", t.n, v);
}

internal static void sizes(this tag t, @string s, params ꓸꓸꓸsize vʗp) {
    var v = vʗp.slice();

    fmt.Println("sizes", t.n, s, v);
}

internal static void mixed(this tag t, uint16 a, params ꓸꓸꓸfloat32 vʗp) {
    var v = vʗp.slice();

    fmt.Println("mixed", t.n, a, v);
}

internal static void send(this tag t, channel/*<-*/<nint> c, params ꓸꓸꓸint64 vʗp) {
    var v = vʗp.sslice();

    c.ᐸꟷ(len(v) + (nint)v[len(v) - 1] + t.n);
}

internal static void words(this tag t, params ꓸꓸꓸword vʗp) {
    var v = vʗp.slice();

    fmt.Println("words", t.n, v);
}

internal static void name(this tag t, word w) { fmt.Println("name", t.n, w); }

partial struct word /*@string*/;

partial interface tagged {
    void bytes(params ꓸꓸꓸbyte vʗp);
    void words(params ꓸꓸꓸword vʗp);
    void name(word w);
}

partial struct box<T>
    where T : /* ~uint8 | ~float32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal T v;
}

internal static void put<T>(this box<T> b, params variadic<T> vʗp)
    where T : /* ~uint8 | ~float32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var v = vʗp.slice();

    fmt.Println("put", b.v, v);
}

internal static UntypedInt nine => 9;
internal const byte eight = 8;

internal static partial void constants() { GoFrame ᒐ = default; try {
    ref var t = ref heap<tag>(new tag(1), out var Ꮡt);
    var tʗ1 = t;
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0.bytes(ᴛ1, ᴛ2, ᴛ3), tʗ1, (byte)7, (byte)((rune)'x'), (byte)(nine), ref ᒐ);
    var tʗ2 = t;
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0.sizes(ᴛ1, ᴛ2, ᴛ3, ᴛ4), tʗ2, (@string)"s", 1, (nint)nine, (size)tʗ2.n, ref ᒐ);
    var tʗ3 = t;
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0.mixed(ᴛ1, ᴛ2, ᴛ3, ᴛ4), tʗ3, (uint16)1, (float32)2F, (float32)0.5F, (float32)(nine), ref ᒐ);
    defer((ᴛ0, ᴛ1) => ᴛ0.bytes(ᴛ1), (~(Ꮡt)), (byte)3, ref ᒐ);
    defer(ᴛ0 => ᴛ0.bytes(), Ꮡt.Value, ref ᒐ);
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0.bytes(ᴛ1, ᴛ2, ᴛ3), Ꮡt.Value, (byte)((rune)'a' + 1), (byte)(1 << 3), (byte)(nine), ref ᒐ);
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0.words(ᴛ1, ᴛ2, ᴛ3), Ꮡt.Value, (word)((@string)("a" + "b")), (@string)"c", (word)((@string)("d" + ("e" + "f"))), ref ᒐ);
    tagged i = t;
    var iʗ1 = i;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.bytes(ᴛ1, ᴛ2), builtin.nonnil(iʗ1), (byte)nine, (byte)((rune)'a' + 1), ref ᒐ);
    var iʗ2 = i;
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0.bytes(ᴛ1, ᴛ2, ᴛ3, ᴛ4), builtin.nonnil(iʗ2), (byte)1, (byte)(eight << 1), (byte)(eight | 1), (byte)(eight + 1), ref ᒐ);
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0.mixed(ᴛ1, ᴛ2, ᴛ3), Ꮡt.Value, (uint16)((uint16)eight << 4), (float32)1F, (float32)(/* -nine */ -9F), ref ᒐ);
    var iʗ3 = i;
    defer((ᴛ0, ᴛ1) => ᴛ0.words(ᴛ1), builtin.nonnil(iʗ3), (word)((@string)("g" + "h")), ref ᒐ);
    var iʗ4 = i;
    defer(iʗ4.name, (word)((@string)("i" + "j")), ref ᒐ);
    var iʗ5 = i;
    defer(iʗ5.name, (word)((@string)"k"), ref ᒐ);
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.put(ᴛ1, ᴛ2), new box<byte>(1), (byte)7, (byte)((rune)'a' + 1), ref ᒐ);
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.put(ᴛ1, ᴛ2), new box<float32>(2F), (float32)1F, (float32)(1.5F * 3F), ref ᒐ);
    t.n++;
    var c = new channel<nint>(0);
    goǃ((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0.send(ᴛ1, ᴛ2, ᴛ3, ᴛ4), Ꮡt.Value, c.AsSendOnly(), (int64)1, (int64)8589934592L, (int64)(nine));
    fmt.Println("sent", ᐸꟷ(c));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    constants();
    var c = run();
    foreach (var (_, s) in range(order)) {
        fmt.Println(s);
    }
    fmt.Println("counter:", c.n);

    goǃ(() => signalDone());
    ᐸꟷ(defaultDone);
    fmt.Println("go variadic zero-arg done");

    var ch = new channel<EmptyStruct>(0);
    goǃ(ᴛ1 => signalDone(ᴛ1), ch);
    ᐸꟷ(ch);
    fmt.Println("go variadic with-arg done");
}

} // end main_package
