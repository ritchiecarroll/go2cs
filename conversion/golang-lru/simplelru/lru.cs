// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

namespace go.github.com.hashicorp.golang_lru.v2;

using errors = errors_package;
using @internal = go.github.com.hashicorp.golang_lru.v2.internal_package;
using go.github.com.hashicorp.golang_lru.v2;

partial class simplelru_package {

public delegate void EvictCallback<K, V>(K key, V value);

partial struct LRU<K, V> {
    internal nint size;
    internal ж<@internal.LruList<K, V>> evictList;
    internal map<K, ж<@internal.Entry<K, V>>> items;
    internal EvictCallback<K, V> onEvict;
}

public static (ж<LRU<K, V>>, error) NewLRU<K, V>(nint size, EvictCallback<K, V> onEvict) {
    if (size <= 0) {
        return (default, errors.New("must provide a positive size"));
    }

    var c = Ꮡ(new LRU<K, V>(
        size: size,
        evictList: @internal.NewList<K, V>(),
        items: new map<K, ж<@internal.Entry<K, V>>>(),
        onEvict: onEvict
    ));
    return (c, default);
}

internal static void Purge⁔<K, V>(/*this*/ ref LRU<K, V> c) {
    foreach (var (kᴛ1, v) in c.items) {
        var k = kᴛ1.ΔCopy();

        if (c.onEvict != nil) {
            c.onEvict(k, (~v).Value);
        }
        delete(c.items, k);
    }
    c.evictList.Init();
}

internal static bool /*evicted*/ Add⁔<K, V>(/*this*/ ref LRU<K, V> c, K key, V value) {
    key = key.ΔCopy();
    value = value.ΔCopy();

    var (entΔ1, ok) = c.items[key, ꟷ]; if (ok) {
        c.evictList.MoveToFront(entΔ1);
        assign(ref entΔ1.Value.Value, value);
        return false;
    }

    var ent = c.evictList.PushFront(key, value);
    c.items[key] = ent;

    var evict = c.evictList.Length() > c.size;
    if (evict) {
        c.removeOldest();
    }
    return evict;
}

internal static (V value, bool ok) Get⁔<K, V>(/*this*/ ref LRU<K, V> c, K key) {
    V value = builtin.GoZero<V>();
    bool ok = default;

    var (ent, okΔ1) = c.items[key, ꟷ]; if (okΔ1) {
        c.evictList.MoveToFront(ent);
        return ((~ent).Value.ΔCopy(), true);
    }
    return (value, ok);
}

internal static bool /*ok*/ Contains⁔<K, V>(/*this*/ ref LRU<K, V> c, K key) {
    bool ok = default;

    (_, ok) = c.items[key, ꟷ];
    return ok;
}

internal static (V value, bool ok) Peek⁔<K, V>(/*this*/ ref LRU<K, V> c, K key) {
    V value = builtin.GoZero<V>();
    bool ok = default;

    ж<@internal.Entry<K, V>> ent = default;
    (ent, ok) = c.items[key, ꟷ]; if (ok) {
        return ((~ent).Value.ΔCopy(), true);
    }
    return (value, ok);
}

internal static bool /*present*/ Remove⁔<K, V>(/*this*/ ref LRU<K, V> c, K key) {
    var (ent, ok) = c.items[key, ꟷ]; if (ok) {
        c.removeElement(ent);
        return true;
    }
    return false;
}

internal static (K key, V value, bool ok) RemoveOldest⁔<K, V>(/*this*/ ref LRU<K, V> c) {
    K key = builtin.GoZero<K>();
    V value = builtin.GoZero<V>();
    bool ok = default;

    var ent = c.evictList.Back(); if (ent != nil) {
        c.removeElement(ent);
        return (ent.Key.ΔCopy(), (~ent).Value.ΔCopy(), true);
    }
    return (key, value, ok);
}

internal static (K key, V value, bool ok) GetOldest⁔<K, V>(/*this*/ ref LRU<K, V> c) {
    K key = builtin.GoZero<K>();
    V value = builtin.GoZero<V>();
    bool ok = default;

    var ent = c.evictList.Back(); if (ent != nil) {
        return (ent.Key.ΔCopy(), (~ent).Value.ΔCopy(), true);
    }
    return (key, value, ok);
}

internal static slice<K> Keys⁔<K, V>(/*this*/ ref LRU<K, V> c) {
    var keys = new slice<K>(c.evictList.Length());
    nint i = 0;
    for (var ent = c.evictList.Back(); ent != nil; ent = ent.PrevEntry()) {
        assign(ref keys[i], ent.Key);
        i++;
    }
    return keys;
}

internal static slice<V> Values⁔<K, V>(/*this*/ ref LRU<K, V> c) {
    var values = new slice<V>(len(c.items));
    nint i = 0;
    for (var ent = c.evictList.Back(); ent != nil; ent = ent.PrevEntry()) {
        assign(ref values[i], ent.Value.Value);
        i++;
    }
    return values;
}

internal static nint Len⁔<K, V>(/*this*/ ref LRU<K, V> c) {
    return c.evictList.Length();
}

internal static nint /*evicted*/ Resize⁔<K, V>(/*this*/ ref LRU<K, V> c, nint size) {
    nint diff = c.Len() - size;
    if (diff < 0) {
        diff = 0;
    }
    for (nint i = 0; i < diff; i++) {
        c.removeOldest();
    }
    c.size = size;
    return diff;
}

internal static void removeOldest⁔<K, V>(/*this*/ ref LRU<K, V> c) {
    var ent = c.evictList.Back(); if (ent != nil) {
        c.removeElement(ent);
    }
}

internal static partial void removeElement⁔<K, V>(/*this*/ ref LRU<K, V> c, ж<@internal.Entry<K, V>> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    c.evictList.Remove(Ꮡe);
    delete(c.items, e.Key);
    if (c.onEvict != nil) {
        c.onEvict(e.Key, e.Value);
    }
}

} // end simplelru_package
