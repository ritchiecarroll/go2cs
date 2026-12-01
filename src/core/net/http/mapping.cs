// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.net;

partial class http_package {

// A mapping is a collection of key-value pairs where the keys are unique.
// A zero mapping is empty and ready to use.
// A mapping tries to pick a representation that makes [mapping.find] most efficient.
partial struct mapping<K, V> {
    internal slice<entry<K, V>> s; // for few pairs
    internal map<K, V> m;          // for many pairs
}

partial struct entry<K, V> {
    internal K key;
    internal V value;
}

// maxSlice is the maximum number of pairs for which a slice is used.
// It is a variable for benchmarking.
internal static nint maxSlice = 8;

// add adds a key-value pair to the mapping.
internal static void add⁔<K, V>(/*this*/ ref mapping<K, V> h, K k, V v) {
    k = k.ΔCopy();

    if (h.m == nil && len(h.s) < maxSlice) {
        h.s = append(h.s, new entry<K, V>(k.ΔCopy(), v.ΔCopy()));
    } else {
        if (h.m == nil) {
            h.m = new map<K, V>{};
            foreach (var (_, vᴛ1) in range(h.s)) {
                var e = vᴛ1.ΔClone();

                h.m[e.key] = e.value.ΔCopy();
            }
            h.s = default;
        }
        h.m[k] = v.ΔCopy();
    }
}

// find returns the value corresponding to the given key.
// The second return value is false if there is no value
// with that key.
internal static (V v, bool found) find⁔<K, V>(/*this*/ ж<mapping<K, V>> Ꮡh, K k) {
    V v = builtin.GoZero<V>();
    bool found = default;
    ref var h = ref Ꮡh.DerefOrNull();

    if (Ꮡh == nil) {
        return (v, false);
    }
    if (h.m != nil) {
        (v, found) = h.m[k, ꟷ];
        return (v, found);
    }
    foreach (var (_, vᴛ1) in range(h.s)) {
        var e = vᴛ1.ΔClone();

        if (AreEqual(e.key, k)) {
            return (e.value.ΔCopy(), true);
        }
    }
    return (v, false);
}

// eachPair calls f for each pair in the mapping.
// If f returns false, pairs returns immediately.
internal static void eachPair⁔<K, V>(/*this*/ ж<mapping<K, V>> Ꮡh, Func<K, V, bool> f) {
    ref var h = ref Ꮡh.DerefOrNull();

    if (Ꮡh == nil) {
        return;
    }
    if (h.m != nil) {
        foreach (var (k, v) in h.m) {
            if (!f(k, v)) {
                return;
            }
        }
    } else {
        foreach (var (_, vᴛ1) in range(h.s)) {
            var e = vᴛ1.ΔClone();

            if (!f(e.key, e.value)) {
                return;
            }
        }
    }
}

} // end http_package
