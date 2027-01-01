namespace go.github.com.cespare.xxhash.v2;

partial class xxhash_package {

public static uint64 Sum64(slice<byte> b) {
    nint n = len(b);
    uint64 h = default;

    if (n >= 32) {
        var v1 = primes[0] + prime2;
        var v2 = prime2;
        var v3 = (uint64)0;
        var v4 = ((uint64)0 - primes[0]);
        while (len(b) >= 32) {
            v1 = round(v1, u64(b.slice(0, 8, len(b))));
            v2 = round(v2, u64(b.slice(8, 16, len(b))));
            v3 = round(v3, u64(b.slice(16, 24, len(b))));
            v4 = round(v4, u64(b.slice(24, 32, len(b))));
            b = b.slice(32, len(b), len(b));
        }
        h = rol1(v1) + rol7(v2) + rol12(v3) + rol18(v4);
        h = mergeRound(h, v1);
        h = mergeRound(h, v2);
        h = mergeRound(h, v3);
        h = mergeRound(h, v4);
    } else {
        h = prime5;
    }

    h += (uint64)n;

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

internal static nint writeBlocks(ref Digest d, slice<byte> b) {
    var (v1, v2, v3, v4) = (d.v1, d.v2, d.v3, d.v4);
    nint n = len(b);
    while (len(b) >= 32) {
        v1 = round(v1, u64(b.slice(0, 8, len(b))));
        v2 = round(v2, u64(b.slice(8, 16, len(b))));
        v3 = round(v3, u64(b.slice(16, 24, len(b))));
        v4 = round(v4, u64(b.slice(24, 32, len(b))));
        b = b.slice(32, len(b), len(b));
    }
    (d.v1, d.v2, d.v3, d.v4) = (v1, v2, v3, v4);
    return n - len(b);
}

} // end xxhash_package
