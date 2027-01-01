// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

namespace go.github.com.hashicorp.golang_lru.v2;

using sync = sync_package;
using time = time_package;
using @internal = go.github.com.hashicorp.golang_lru.v2.internal_package;
using go.github.com.hashicorp.golang_lru.v2;

partial class expirable_package {

public delegate void EvictCallback<K, V>(K key, V value);

partial struct LRU<K, V> {
    internal nint size;
    internal ж<@internal.LruList<K, V>> evictList;
    internal map<K, ж<@internal.Entry<K, V>>> items;
    internal EvictCallback<K, V> onEvict;
    internal sync.Mutex mu;
    internal time.Duration ttl;
    internal channel<EmptyStruct> done;
    internal slice<bucket<K, V>> buckets;
    internal uint8 nextCleanupBucket;
}

partial struct bucket<K, V> {
    internal map<K, ж<@internal.Entry<K, V>>> entries;
    internal time.Time newestEntry;
}

internal static time.Duration noEvictionTTL => /* time.Hour * 24 * 365 * 10 */ 315360000000000000;

internal static UntypedInt numBuckets => 100;

public static partial ж<LRU<K, V>> NewLRU<K, V>(nint size, EvictCallback<K, V> onEvict, time.Duration ttl) {
    if (size < 0) {
        size = 0;
    }
    if (ttl <= 0) {
        ttl = noEvictionTTL;
    }

    ref var res = ref heap<LRU<K, V>>(new LRU<K, V>(
        ttl: ttl,
        size: size,
        evictList: @internal.NewList<K, V>(),
        items: new map<K, ж<@internal.Entry<K, V>>>(),
        onEvict: onEvict,
        done: new channel<EmptyStruct>(0)
    ), out var Ꮡres);

    res.buckets = new slice<bucket<K, V>>(numBuckets);
    for (nint i = 0; i < numBuckets; i++) {
        res.buckets[i] = new bucket<K, V>(entries: new map<K, ж<@internal.Entry<K, V>>>());
    }

    if (res.ttl != noEvictionTTL) {
        goǃ([GoFunc("NewLRU[...].func1")] (/*<-*/channel<EmptyStruct> done) => { GoFrame ᒐ = default; try {
            var ticker = time.NewTicker(Ꮡres.Value.ttl / (int64)numBuckets);
            var tickerʗ1 = ticker;
            defer(tickerʗ1.Stop, ref ᒐ);
            for (;;) {
                var doneᴛ1 = done;
                var selᴛ2 = ticker.C;
                switch (select(ᐸꟷ(doneᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
                case 0 when doneᴛ1.ꟷᐳ(out _): {
                    return;
                }
                case 1 when selᴛ2.ꟷᐳ(out _): {
                    Ꮡres.deleteExpired();
                    break;
                }}
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, Ꮡres.Value.done.AsRecvOnly());
    }
    return Ꮡres;
}

internal static void Purge⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    /* defer c.mu.Unlock() */ ᒐd1 = true;
    foreach (var (kᴛ1, v) in c.items) {
        var k = kᴛ1.ΔCopy();

        if (c.onEvict != nil) {
            c.onEvict(k, (~v).Value);
        }
        delete(c.items, k);
    }
    foreach (var (_, b) in range(c.buckets)) {
        foreach (var (_, ent) in b.entries) {
            delete(b.entries, ent.Key);
        }
    }
    c.evictList.Init();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡc.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static bool /*evicted*/ Add⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc, K key, V value) { bool evicted = default; GoFrame ᒐ = default; try {
    key = key.ΔCopy();
    value = value.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    defer(Ꮡc.Ꮡmu.Unlock, ref ᒐ);
    var now = time.Now();

    var (entΔ1, ok) = c.items[key, ꟷ]; if (ok) {
        c.evictList.MoveToFront(entΔ1);
        c.removeFromBucket(entΔ1);
        assign(ref entΔ1.Value.Value, value);
        entΔ1.ExpiresAt = now.Add(c.ttl);
        c.addToBucket(entΔ1);
        evicted = false; goto ᒐdone;
    }

    var evalᴛ1 = now.Add(c.ttl);
    var ent = c.evictList.PushFrontExpirable(key, value, evalᴛ1);
    c.items[key] = ent;
    c.addToBucket(ent);

    var evict = c.size > 0 && c.evictList.Length() > c.size;
    if (evict) {
        c.removeOldest();
    }
    evicted = evict;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return evicted; }

internal static (V value, bool ok) Get⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc, K key) { V value = builtin.GoZero<V>(); bool ok = default; GoFrame ᒐ = default; try {
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    defer(Ꮡc.Ꮡmu.Unlock, ref ᒐ);
    ж<@internal.Entry<K, V>> ent = default;
    (ent, ok) = c.items[key, ꟷ]; if (ok) {
        if (time.Now().After(ent.ExpiresAt)) {
            (value, ok) = (value, false); goto ᒐdone;
        }
        c.evictList.MoveToFront(ent);
        (value, ok) = ((~ent).Value.ΔCopy(), true); goto ᒐdone;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (value, ok); }

internal static bool /*ok*/ Contains⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc, K key) { bool ok = default; GoFrame ᒐ = default; try {
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    defer(Ꮡc.Ꮡmu.Unlock, ref ᒐ);
    (_, ok) = c.items[key, ꟷ];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return ok; }

internal static (V value, bool ok) Peek⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc, K key) { V value = builtin.GoZero<V>(); bool ok = default; GoFrame ᒐ = default; try {
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    defer(Ꮡc.Ꮡmu.Unlock, ref ᒐ);
    ж<@internal.Entry<K, V>> ent = default;
    (ent, ok) = c.items[key, ꟷ]; if (ok) {
        if (time.Now().After(ent.ExpiresAt)) {
            (value, ok) = (value, false); goto ᒐdone;
        }
        (value, ok) = ((~ent).Value.ΔCopy(), true); goto ᒐdone;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (value, ok); }

internal static bool Remove⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc, K key) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    key = key.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    /* defer c.mu.Unlock() */ ᒐd1 = true;
    var (ent, ok) = c.items[key, ꟷ]; if (ok) {
        c.removeElement(ent);
        return true;
    }
    return false;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static (K key, V value, bool ok) RemoveOldest⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc) { K key = builtin.GoZero<K>(); V value = builtin.GoZero<V>(); bool ok = default; GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    defer(Ꮡc.Ꮡmu.Unlock, ref ᒐ);
    var ent = c.evictList.Back(); if (ent != nil) {
        c.removeElement(ent);
        (key, value, ok) = (ent.Key.ΔCopy(), (~ent).Value.ΔCopy(), true); goto ᒐdone;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (key, value, ok); }

internal static (K key, V value, bool ok) GetOldest⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc) { K key = builtin.GoZero<K>(); V value = builtin.GoZero<V>(); bool ok = default; GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    defer(Ꮡc.Ꮡmu.Unlock, ref ᒐ);
    var ent = c.evictList.Back(); if (ent != nil) {
        (key, value, ok) = (ent.Key.ΔCopy(), (~ent).Value.ΔCopy(), true); goto ᒐdone;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (key, value, ok); }

internal static slice<K> Keys⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    /* defer c.mu.Unlock() */ ᒐd1 = true;
    var keys = new slice<K>(0, len(c.items));
    for (var ent = c.evictList.Back(); ent != nil; ent = ent.PrevEntry()) {
        keys = append(keys, ent.Key.ΔCopy());
    }
    return keys;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static slice<V> Values⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    /* defer c.mu.Unlock() */ ᒐd1 = true;
    var values = new slice<V>(len(c.items));
    nint i = 0;
    var now = time.Now();
    for (var ent = c.evictList.Back(); ent != nil; ent = ent.PrevEntry()) {
        if (now.After(ent.ExpiresAt)) {
            continue;
        }
        assign(ref values[i], ent.Value.Value);
        i++;
    }
    return values;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static nint Len⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    /* defer c.mu.Unlock() */ ᒐd1 = true;
    return c.evictList.Length();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static nint /*evicted*/ Resize⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc, nint size) { nint evicted = default; GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    defer(Ꮡc.Ꮡmu.Unlock, ref ᒐ);
    if (size <= 0) {
        c.size = 0;
        evicted = 0; goto ᒐdone;
    }
    nint diff = c.evictList.Length() - size;
    if (diff < 0) {
        diff = 0;
    }
    for (nint i = 0; i < diff; i++) {
        c.removeOldest();
    }
    c.size = size;
    evicted = diff;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return evicted; }

internal static void removeOldest⁔<K, V>(/*this*/ ref LRU<K, V> c) {
    var ent = c.evictList.Back(); if (ent != nil) {
        c.removeElement(ent);
    }
}

internal static partial void removeElement⁔<K, V>(/*this*/ ref LRU<K, V> c, ж<@internal.Entry<K, V>> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    c.evictList.Remove(Ꮡe);
    delete(c.items, e.Key);
    c.removeFromBucket(Ꮡe);
    if (c.onEvict != nil) {
        c.onEvict(e.Key, e.Value);
    }
}

internal static void deleteExpired⁔<K, V>(/*this*/ ж<LRU<K, V>> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    var bucketIdx = c.nextCleanupBucket;
    var timeToExpire = time.Until(c.buckets[bucketIdx].newestEntry);
    if (timeToExpire > 0) {
        c.mu.Unlock();
        time.Sleep(timeToExpire);
        c.mu.Lock();
    }
    foreach (var (_, ent) in c.buckets[bucketIdx].entries) {
        c.removeElement(ent);
    }
    c.nextCleanupBucket = (uint8)((uint8)(c.nextCleanupBucket + 1) % (uint8)numBuckets);
    c.mu.Unlock();
}

internal static void addToBucket⁔<K, V>(/*this*/ ref LRU<K, V> c, ж<@internal.Entry<K, V>> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    var bucketID = (uint8)((uint8)((uint8)numBuckets + c.nextCleanupBucket - 1) % (uint8)numBuckets);
    e.ExpireBucket = bucketID;
    c.buckets[bucketID].entries[e.Key] = Ꮡe;
    if (c.buckets[bucketID].newestEntry.Before(e.ExpiresAt)) {
        c.buckets[bucketID].newestEntry = e.ExpiresAt;
    }
}

internal static void removeFromBucket⁔<K, V>(/*this*/ ref LRU<K, V> c, ж<@internal.Entry<K, V>> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    delete(c.buckets[e.ExpireBucket].entries, e.Key);
}

} // end expirable_package
