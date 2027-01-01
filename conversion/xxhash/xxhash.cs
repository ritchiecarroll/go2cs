namespace go.github.com.cespare.xxhash.v2;

using binary = encoding.binary_package;
using errors = errors_package;
using bits = math.bits_package;
using encoding;
using math;

partial class xxhash_package {

internal const uint64 prime1 = 11400714785074694791;
internal const uint64 prime2 = 14029467366897019727;
internal const uint64 prime3 = 1609587929392839161;
internal const uint64 prime4 = 9650029242287828579;
internal const uint64 prime5 = 2870177450012600261;

internal static array<uint64> primes = array<uint64>([prime1, prime2, prime3, prime4, prime5]);

partial struct Digest {
    internal uint64 v1;
    internal uint64 v2;
    internal uint64 v3;
    internal uint64 v4;
    internal uint64 total;
    internal array<byte> mem = new(32);
    internal nint n;
}

public static ж<Digest> New() {
    return NewWithSeed(0);
}

public static ж<Digest> NewWithSeed(uint64 seed) {
    ref var d = ref heap(new Digest(), out var Ꮡd);
    d.ResetWithSeed(seed);
    return Ꮡd;
}

internal static void Reset⁔(/*this*/ ref Digest d) {
    d.ResetWithSeed(0);
}

internal static void ResetWithSeed⁔(/*this*/ ref Digest d, uint64 seed) {
    d.v1 = seed + prime1 + prime2;
    d.v2 = seed + prime2;
    d.v3 = seed;
    d.v4 = seed - prime1;
    d.total = 0;
    d.n = 0;
}

internal static nint Size⁔(/*this*/ ref Digest d) { return 8; }

internal static nint BlockSize⁔(/*this*/ ref Digest d) { return 32; }

internal static (nint n, error err) Write⁔(/*this*/ ж<Digest> Ꮡd, slice<byte> b) {
    nint n = default;
    error err = default;
    ref var d = ref Ꮡd.DerefOrNull();

    n = len(b);
    d.total += (uint64)n;

    var memleft = d.mem.slice((d.n & (nint)(len(d.mem) - 1)));

    if (d.n + n < 32) {
        copy(memleft, b);
        d.n += n;
        return (n, err);
    }

    if (d.n > 0) {
        nint c = copy(memleft, b);
        var evalᴛ1 = d.mem[0..8];
        var evalᴛ2 = u64(evalᴛ1);
        d.v1 = round(d.v1, evalᴛ2);
        var evalᴛ3 = d.mem[8..16];
        var evalᴛ4 = u64(evalᴛ3);
        d.v2 = round(d.v2, evalᴛ4);
        var evalᴛ5 = d.mem[16..24];
        var evalᴛ6 = u64(evalᴛ5);
        d.v3 = round(d.v3, evalᴛ6);
        var evalᴛ7 = d.mem[24..32];
        var evalᴛ8 = u64(evalᴛ7);
        d.v4 = round(d.v4, evalᴛ8);
        b = b.slice(c);
        d.n = 0;
    }

    if (len(b) >= 32) {
        nint nw = writeBlocks(ref (Ꮡd).DerefOrNull(), b);
        b = b.slice(nw);
    }

    copy(d.mem[..], b);
    d.n = len(b);

    return (n, err);
}

internal static slice<byte> Sum⁔(/*this*/ ref Digest d, slice<byte> b) {
    var s = d.Sum64();
    return append(
        b,
        (byte)(s >> 56),
        (byte)(s >> 48),
        (byte)(s >> 40),
        (byte)(s >> 32),
        (byte)(s >> 24),
        (byte)(s >> 16),
        (byte)(s >> 8),
        (byte)s);
}

internal static uint64 Sum64⁔(/*this*/ ref Digest d) {
    uint64 h = default;

    if (d.total >= 32) {
        var (v1, v2, v3, v4) = (d.v1, d.v2, d.v3, d.v4);
        h = rol1(v1) + rol7(v2) + rol12(v3) + rol18(v4);
        h = mergeRound(h, v1);
        h = mergeRound(h, v2);
        h = mergeRound(h, v3);
        h = mergeRound(h, v4);
    } else {
        h = d.v3 + prime5;
    }

    h += d.total;

    var b = d.mem.slice(0, (d.n & (nint)(len(d.mem) - 1)));
    for (; len(b) >= 8; b = b[8..]) {
        var k1 = round(0, u64(b[..8]));
        h ^= (uint64)(k1);
        h = rol27(h) * prime1 + prime4;
    }
    if (len(b) >= 4) {
        h ^= (uint64)((uint64)u32(b[..4]) * prime1);
        h = rol23(h) * prime2 + prime3;
        b = b[4..];
    }
    for (; len(b) > 0; b = b[1..]) {
        h ^= (uint64)((uint64)b[0] * prime5);
        h = rol11(h) * prime1;
    }

    h ^= (uint64)((h >> 33));
    h *= prime2;
    h ^= (uint64)((h >> 29));
    h *= prime3;
    h ^= (uint64)((h >> 32));

    return h;
}

internal static readonly @string magic = "xxh\x06"u8;
internal const nint marshaledSize = /* len(magic) + 8*5 + 32 */ 76;

internal static (slice<byte>, error) MarshalBinary⁔(/*this*/ ref Digest d) {
    var b = new slice<byte>(0, marshaledSize);
    b = append(b, magic.ꓸꓸꓸ);
    b = appendUint64(b, d.v1);
    b = appendUint64(b, d.v2);
    b = appendUint64(b, d.v3);
    b = appendUint64(b, d.v4);
    b = appendUint64(b, d.total);
    b = appendꓸꓸꓸ(b, d.mem.slice(0, d.n));
    b = b.slice(0, len(b) + len(d.mem) - d.n);
    return (b, default);
}

internal static error UnmarshalBinary⁔(/*this*/ ref Digest d, slice<byte> b) {
    if (len(b) < len(magic) || ((sstring)(b[..(int)(len(magic))])) != magic) {
        return errors.New("xxhash: invalid hash state identifier");
    }
    if (len(b) != marshaledSize) {
        return errors.New("xxhash: invalid hash state size");
    }
    b = b[(int)(len(magic))..];
    (b, d.v1) = consumeUint64(b);
    (b, d.v2) = consumeUint64(b);
    (b, d.v3) = consumeUint64(b);
    (b, d.v4) = consumeUint64(b);
    (b, d.total) = consumeUint64(b);
    copy(d.mem[..], b);
    d.n = (nint)(d.total % (uint64)len(d.mem));
    return default;
}

internal static slice<byte> appendUint64(slice<byte> b, uint64 x) {
    array<byte> a = new(8);
    binary.LittleEndian.PutUint64(a[..], x);
    return appendꓸꓸꓸ(b, a[..]);
}

internal static (slice<byte>, uint64) consumeUint64(slice<byte> b) {
    var x = u64(b);
    return (b[8..], x);
}

internal static uint64 u64(slice<byte> b) { return binary.LittleEndian.Uint64(b); }
internal static uint32 u32(slice<byte> b) { return binary.LittleEndian.Uint32(b); }

internal static uint64 round(uint64 acc, uint64 input) {
    acc += input * prime2;
    acc = rol31(acc);
    acc *= prime1;
    return acc;
}

internal static uint64 mergeRound(uint64 acc, uint64 val) {
    val = round(0, val);
    acc ^= (uint64)(val);
    acc = acc * prime1 + prime4;
    return acc;
}

internal static uint64 rol1(uint64 x) { return bits.RotateLeft64(x, 1); }
internal static uint64 rol7(uint64 x) { return bits.RotateLeft64(x, 7); }
internal static uint64 rol11(uint64 x) { return bits.RotateLeft64(x, 11); }
internal static uint64 rol12(uint64 x) { return bits.RotateLeft64(x, 12); }
internal static uint64 rol18(uint64 x) { return bits.RotateLeft64(x, 18); }
internal static uint64 rol23(uint64 x) { return bits.RotateLeft64(x, 23); }
internal static uint64 rol27(uint64 x) { return bits.RotateLeft64(x, 27); }
internal static uint64 rol31(uint64 x) { return bits.RotateLeft64(x, 31); }

} // end xxhash_package
