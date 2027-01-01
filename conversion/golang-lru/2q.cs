// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

namespace go.github.com.hashicorp.golang_lru.v2;

using errors = errors_package;
using sync = sync_package;
using simplelru = go.github.com.hashicorp.golang_lru.v2.simplelru_package;
using go.github.com.hashicorp.golang_lru.v2;

partial class lru_package {

public static UntypedFloat Default2QRecentRatio => 0.25;
public static UntypedFloat Default2QGhostEntries => 0.50;

partial struct TwoQueueCache<K, V> {
    internal nint size;
    internal nint recentSize;
    internal float64 recentRatio;
    internal float64 ghostRatio;
    internal simplelru.LRUCache<K, V> recent;
    internal simplelru.LRUCache<K, V> frequent;
    internal simplelru.LRUCache<K, EmptyStruct> recentEvict;
    internal sync.RWMutex @lock;
}

public static (ж<TwoQueueCache<K, V>>, error) New2Q<K, V>(nint size) {
    return New2QParams<K, V>(size, Default2QRecentRatio, Default2QGhostEntries);
}

public static (ж<TwoQueueCache<K, V>>, error) New2QParams<K, V>(nint size, float64 recentRatio, float64 ghostRatio) {
    if (size <= 0) {
        return (default, errors.New("invalid size"));
    }
    if (recentRatio < 0.0D || recentRatio > 1.0D) {
        return (default, errors.New("invalid recent ratio"));
    }
    if (ghostRatio < 0.0D || ghostRatio > 1.0D) {
        return (default, errors.New("invalid ghost ratio"));
    }

    ref var recentSize = ref heap<nint>(trunc<nint>((float64)size * recentRatio), out var ᏑrecentSize);
    nint evictSize = trunc<nint>((float64)size * ghostRatio);

    var (recent, err) = simplelru.NewLRU<K, V>(size, default);
    if (err != nil) {
        return (default, err);
    }
    (var frequent, err) = simplelru.NewLRU<K, V>(size, default);
    if (err != nil) {
        return (default, err);
    }
    (var recentEvict, err) = simplelru.NewLRU<K, EmptyStruct>(evictSize, default);
    if (err != nil) {
        return (default, err);
    }

    var c = Ꮡ(new TwoQueueCache<K, V>(
        size: size,
        recentSize: recentSize,
        recentRatio: recentRatio,
        ghostRatio: ghostRatio,
        recent: new simplelru_LRUжLRUCache<K, V>(recent),
        frequent: new simplelru_LRUжLRUCache<K, V>(frequent),
        recentEvict: new simplelru_LRUжLRUCache<K, EmptyStruct>(recentEvict)
    ));
    return (c, default);
}

internal static (V value, bool ok) Get⁔<K, V>(/*this*/ ж<TwoQueueCache<K, V>> Ꮡc, K key) { V value = builtin.GoZero<V>(); bool ok = default; GoFrame ᒐ = default; try {
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.Lock();
    defer(Ꮡc.Ꮡlock.Unlock, ref ᒐ);

    {
        var (val, okΔ1) = c.frequent.Get(key); if (okΔ1) {
            (value, ok) = (val, okΔ1); goto ᒐdone;
        }
    }

    {
        var (val, okΔ2) = c.recent.Peek(key); if (okΔ2) {
            c.recent.Remove(key);
            c.frequent.Add(key, val);
            (value, ok) = (val, okΔ2); goto ᒐdone;
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (value, ok); }

internal static void Add⁔<K, V>(/*this*/ ж<TwoQueueCache<K, V>> Ꮡc, K key, V value) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    key = key.ΔCopy();
    value = value.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.Lock();
    /* defer c.lock.Unlock() */ ᒐd1 = true;

    if (c.frequent.Contains(key)) {
        c.frequent.Add(key, value);
        return;
    }

    if (c.recent.Contains(key)) {
        c.recent.Remove(key);
        c.frequent.Add(key, value);
        return;
    }

    if (c.recentEvict.Contains(key)) {
        c.ensureSpace(true);
        c.recentEvict.Remove(key);
        c.frequent.Add(key, value);
        return;
    }

    c.ensureSpace(false);
    c.recent.Add(key, value);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡc.Ꮡlock.Unlock(); ᒐ.Run(); } }

internal static partial void ensureSpace⁔<K, V>(/*this*/ ref TwoQueueCache<K, V> c, bool recentEvict) {
    nint recentLen = c.recent.Len();
    nint freqLen = c.frequent.Len();
    if (recentLen + freqLen < c.size) {
        return;
    }

    if (recentLen > 0 && (recentLen > c.recentSize || (recentLen == c.recentSize && !recentEvict))) {
        var (k, _, _) = c.recent.RemoveOldest();
        c.recentEvict.Add(k, new EmptyStruct());
        return;
    }

    c.frequent.RemoveOldest();
}

internal static nint Len⁔<K, V>(/*this*/ ж<TwoQueueCache<K, V>> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    /* defer c.lock.RUnlock() */ ᒐd1 = true;
    return c.recent.Len() + c.frequent.Len();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.Ꮡlock.RUnlock(); ᒐ.Run(); } }

internal static nint /*evicted*/ Resize⁔<K, V>(/*this*/ ж<TwoQueueCache<K, V>> Ꮡc, nint size) { nint evicted = default; GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.Lock();
    defer(Ꮡc.Ꮡlock.Unlock, ref ᒐ);

    nint recentSize = trunc<nint>((float64)size * c.recentRatio);
    nint evictSize = trunc<nint>((float64)size * c.ghostRatio);
    c.size = size;
    c.recentSize = recentSize;

    nint diff = c.recent.Len() + c.frequent.Len() - size;
    if (diff < 0) {
        diff = 0;
    }
    for (nint i = 0; i < diff; i++) {
        c.ensureSpace(true);
    }

    c.recent.Resize(size);
    c.frequent.Resize(size);
    c.recentEvict.Resize(evictSize);

    evicted = diff;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return evicted; }

internal static slice<K> Keys⁔<K, V>(/*this*/ ж<TwoQueueCache<K, V>> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    /* defer c.lock.RUnlock() */ ᒐd1 = true;
    var k1 = c.frequent.Keys();
    var k2 = c.recent.Keys();
    return appendꓸꓸꓸ(k1, k2);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.Ꮡlock.RUnlock(); ᒐ.Run(); } }

internal static slice<V> Values⁔<K, V>(/*this*/ ж<TwoQueueCache<K, V>> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    /* defer c.lock.RUnlock() */ ᒐd1 = true;
    var v1 = c.frequent.Values();
    var v2 = c.recent.Values();
    return appendꓸꓸꓸ(v1, v2);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.Ꮡlock.RUnlock(); ᒐ.Run(); } }

internal static void Remove⁔<K, V>(/*this*/ ж<TwoQueueCache<K, V>> Ꮡc, K key) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.Lock();
    /* defer c.lock.Unlock() */ ᒐd1 = true;
    if (c.frequent.Remove(key)) {
        return;
    }
    if (c.recent.Remove(key)) {
        return;
    }
    if (c.recentEvict.Remove(key)) {
        return;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡc.Ꮡlock.Unlock(); ᒐ.Run(); } }

internal static void Purge⁔<K, V>(/*this*/ ж<TwoQueueCache<K, V>> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.Lock();
    /* defer c.lock.Unlock() */ ᒐd1 = true;
    c.recent.Purge();
    c.frequent.Purge();
    c.recentEvict.Purge();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡc.Ꮡlock.Unlock(); ᒐ.Run(); } }

internal static bool Contains⁔<K, V>(/*this*/ ж<TwoQueueCache<K, V>> Ꮡc, K key) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    /* defer c.lock.RUnlock() */ ᒐd1 = true;
    return c.frequent.Contains(key) || c.recent.Contains(key);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.Ꮡlock.RUnlock(); ᒐ.Run(); } }

internal static (V value, bool ok) Peek⁔<K, V>(/*this*/ ж<TwoQueueCache<K, V>> Ꮡc, K key) { V value = builtin.GoZero<V>(); bool ok = default; GoFrame ᒐ = default; try {
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡlock.RLock();
    defer(Ꮡc.Ꮡlock.RUnlock, ref ᒐ);
    var (val, okΔ1) = c.frequent.Peek(key); if (okΔ1) {
        (value, ok) = (val, okΔ1); goto ᒐdone;
    }
    (value, ok) = c.recent.Peek(key);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (value, ok); }

} // end lru_package
