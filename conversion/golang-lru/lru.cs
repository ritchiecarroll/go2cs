// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

namespace go.github.com.hashicorp.golang_lru.v2;

using sync = sync_package;
using simplelru = go.github.com.hashicorp.golang_lru.v2.simplelru_package;
using go.github.com.hashicorp.golang_lru.v2;

partial class lru_package {

public static UntypedInt DefaultEvictedBufferSize => 16;

partial struct Cache<K, V> {
    internal ж<simplelru.LRU<K, V>> lru;
    internal slice<K> evictedKeys;
    internal slice<V> evictedVals;
    internal Action<K, V> onEvictedCB;
    internal sync.RWMutex @lock;
}

public static (ж<Cache<K, V>>, error) New<K, V>(nint size) {
    return NewWithEvict<K, V>(size, default);
}

public static (ж<Cache<K, V>> c, error err) NewWithEvict<K, V>(nint size, Action<K, V> onEvicted) {
    ж<Cache<K, V>> c = default;
    error err = default;

    c = Ꮡ(new Cache<K, V>(
        onEvictedCB: onEvicted
    ));
    if (onEvicted != nil) {
        c.initEvictBuffers();
        var recvʗ1 = c;
        onEvicted = (K p1, V p2) => recvʗ1.onEvicted(p1, p2);
    }
    (c.lru, err) = simplelru.NewLRU(size, (onEvicted is {} fnᴛ1 ? new simplelru.EvictCallback<K, V>(fnᴛ1) : null));
    return (c, err);
}

internal static void initEvictBuffers⁔<K, V>(/*this*/ ref Cache<K, V> c) {
    c.evictedKeys = new slice<K>(0, DefaultEvictedBufferSize);
    c.evictedVals = new slice<V>(0, DefaultEvictedBufferSize);
}

internal static void onEvicted⁔<K, V>(/*this*/ ref Cache<K, V> c, K k, V v) {
    v = v.ΔCopy();

    c.evictedKeys = append(c.evictedKeys, k.ΔCopy());
    c.evictedVals = append(c.evictedVals, v.ΔCopy());
}

internal static void Purge⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    slice<K> ks = default;
    slice<V> vs = default;
    Ꮡc.Ꮡlock.Lock();
    c.lru.Purge();
    if (c.onEvictedCB != nil && len(c.evictedKeys) > 0) {
        (ks, vs) = (c.evictedKeys, c.evictedVals);
        c.initEvictBuffers();
    }
    Ꮡc.Ꮡlock.Unlock();
    if (c.onEvictedCB != nil) {
        for (nint i = 0; i < len(ks); i++) {
            c.onEvictedCB(ks[i], vs[i]);
        }
    }
}

internal static partial bool /*evicted*/ Add⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc, K key, V value) {
    bool evicted = default;
    key = key.ΔCopy();
    value = value.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    K k = builtin.GoZero<K>();
    V v = builtin.GoZero<V>();
    Ꮡc.Ꮡlock.Lock();
    evicted = c.lru.Add(key, value);
    if (c.onEvictedCB != nil && evicted) {
        (k, v) = (c.evictedKeys[0].ΔCopy(), c.evictedVals[0].ΔCopy());
        (c.evictedKeys, c.evictedVals) = (c.evictedKeys[..0], c.evictedVals[..0]);
    }
    Ꮡc.Ꮡlock.Unlock();
    if (c.onEvictedCB != nil && evicted) {
        c.onEvictedCB(k, v);
    }
    return evicted;
}

internal static (V value, bool ok) Get⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc, K key) {
    V value = builtin.GoZero<V>();
    bool ok = default;
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.Lock();
    (value, ok) = c.lru.Get(key);
    Ꮡc.Ꮡlock.Unlock();
    return (value, ok);
}

internal static bool Contains⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc, K key) {
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    var containKey = c.lru.Contains(key);
    Ꮡc.Ꮡlock.RUnlock();
    return containKey;
}

internal static (V value, bool ok) Peek⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc, K key) {
    V value = builtin.GoZero<V>();
    bool ok = default;
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    (value, ok) = c.lru.Peek(key);
    Ꮡc.Ꮡlock.RUnlock();
    return (value, ok);
}

internal static partial (bool ok, bool evicted) ContainsOrAdd⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc, K key, V value) {
    bool evicted = default;
    key = key.ΔCopy();
    value = value.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    K k = builtin.GoZero<K>();
    V v = builtin.GoZero<V>();
    Ꮡc.Ꮡlock.Lock();
    if (c.lru.Contains(key)) {
        Ꮡc.Ꮡlock.Unlock();
        return (true, false);
    }
    evicted = c.lru.Add(key, value);
    if (c.onEvictedCB != nil && evicted) {
        (k, v) = (c.evictedKeys[0].ΔCopy(), c.evictedVals[0].ΔCopy());
        (c.evictedKeys, c.evictedVals) = (c.evictedKeys[..0], c.evictedVals[..0]);
    }
    Ꮡc.Ꮡlock.Unlock();
    if (c.onEvictedCB != nil && evicted) {
        c.onEvictedCB(k, v);
    }
    return (false, evicted);
}

internal static partial (V previous, bool ok, bool evicted) PeekOrAdd⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc, K key, V value) {
    V previous = builtin.GoZero<V>();
    bool ok = default;
    bool evicted = default;
    key = key.ΔCopy();
    value = value.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    K k = builtin.GoZero<K>();
    V v = builtin.GoZero<V>();
    Ꮡc.Ꮡlock.Lock();
    (previous, ok) = c.lru.Peek(key);
    if (ok) {
        Ꮡc.Ꮡlock.Unlock();
        return (previous, true, false);
    }
    evicted = c.lru.Add(key, value);
    if (c.onEvictedCB != nil && evicted) {
        (k, v) = (c.evictedKeys[0].ΔCopy(), c.evictedVals[0].ΔCopy());
        (c.evictedKeys, c.evictedVals) = (c.evictedKeys[..0], c.evictedVals[..0]);
    }
    Ꮡc.Ꮡlock.Unlock();
    if (c.onEvictedCB != nil && evicted) {
        c.onEvictedCB(k, v);
    }
    return (previous, ok, evicted);
}

internal static partial bool /*present*/ Remove⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc, K key) {
    bool present = default;
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    K k = builtin.GoZero<K>();
    V v = builtin.GoZero<V>();
    Ꮡc.Ꮡlock.Lock();
    present = c.lru.Remove(key);
    if (c.onEvictedCB != nil && present) {
        (k, v) = (c.evictedKeys[0].ΔCopy(), c.evictedVals[0].ΔCopy());
        (c.evictedKeys, c.evictedVals) = (c.evictedKeys[..0], c.evictedVals[..0]);
    }
    Ꮡc.Ꮡlock.Unlock();
    if (c.onEvictedCB != nil && present) {
        c.onEvictedCB(k, v);
    }
    return present;
}

internal static nint /*evicted*/ Resize⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc, nint size) {
    nint evicted = default;
    ref var c = ref Ꮡc.DerefOrNull();

    slice<K> ks = default;
    slice<V> vs = default;
    Ꮡc.Ꮡlock.Lock();
    evicted = c.lru.Resize(size);
    if (c.onEvictedCB != nil && evicted > 0) {
        (ks, vs) = (c.evictedKeys, c.evictedVals);
        c.initEvictBuffers();
    }
    Ꮡc.Ꮡlock.Unlock();
    if (c.onEvictedCB != nil && evicted > 0) {
        for (nint i = 0; i < len(ks); i++) {
            c.onEvictedCB(ks[i], vs[i]);
        }
    }
    return evicted;
}

internal static partial (K key, V value, bool ok) RemoveOldest⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc) {
    K key = builtin.GoZero<K>();
    V value = builtin.GoZero<V>();
    bool ok = default;
    ref var c = ref Ꮡc.DerefOrNull();

    K k = builtin.GoZero<K>();
    V v = builtin.GoZero<V>();
    Ꮡc.Ꮡlock.Lock();
    (key, value, ok) = c.lru.RemoveOldest();
    if (c.onEvictedCB != nil && ok) {
        (k, v) = (c.evictedKeys[0].ΔCopy(), c.evictedVals[0].ΔCopy());
        (c.evictedKeys, c.evictedVals) = (c.evictedKeys[..0], c.evictedVals[..0]);
    }
    Ꮡc.Ꮡlock.Unlock();
    if (c.onEvictedCB != nil && ok) {
        c.onEvictedCB(k, v);
    }
    return (key, value, ok);
}

internal static (K key, V value, bool ok) GetOldest⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc) {
    K key = builtin.GoZero<K>();
    V value = builtin.GoZero<V>();
    bool ok = default;
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    (key, value, ok) = c.lru.GetOldest();
    Ꮡc.Ꮡlock.RUnlock();
    return (key, value, ok);
}

internal static slice<K> Keys⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    var keys = c.lru.Keys();
    Ꮡc.Ꮡlock.RUnlock();
    return keys;
}

internal static slice<V> Values⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    var values = c.lru.Values();
    Ꮡc.Ꮡlock.RUnlock();
    return values;
}

internal static nint Len⁔<K, V>(/*this*/ ж<Cache<K, V>> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    nint length = c.lru.Len();
    Ꮡc.Ꮡlock.RUnlock();
    return length;
}

} // end lru_package
