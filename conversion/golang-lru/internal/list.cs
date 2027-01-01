// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE_list file.

namespace go.github.com.hashicorp.golang_lru.v2;

using time = time_package;

partial class internal_package {

partial struct Entry<K, V> {
    internal ж<Entry<K, V>> next, prev;
    internal ж<LruList<K, V>> list;
    public K Key;
    public V Value;
    public time.Time ExpiresAt;
    public uint8 ExpireBucket;
}

internal static ж<Entry<K, V>> PrevEntry⁔<K, V>(/*this*/ ref Entry<K, V> e) {
    var p = e.prev; if (e.list != nil && p != e.list.Ꮡroot) {
        return p;
    }
    return default;
}

partial struct LruList<K, V> {
    internal Entry<K, V> root;
    internal nint len;
}

internal static ж<LruList<K, V>> Init⁔<K, V>(/*this*/ ж<LruList<K, V>> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.root.next = Ꮡl.Ꮡroot;
    l.root.prev = Ꮡl.Ꮡroot;
    l.len = 0;
    return Ꮡl;
}

public static ж<LruList<K, V>> NewList<K, V>() { return @new<LruList<K, V>, K, V>().Init(); }

internal static nint Length⁔<K, V>(/*this*/ ref LruList<K, V> l) { return l.len; }

internal static ж<Entry<K, V>> Back⁔<K, V>(/*this*/ ref LruList<K, V> l) {
    if (l.len == 0) {
        return default;
    }
    return l.root.prev;
}

internal static void lazyInit⁔<K, V>(/*this*/ ж<LruList<K, V>> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    if (l.root.next == nil) {
        Ꮡl.Init();
    }
}

internal static ж<Entry<K, V>> insert⁔<K, V>(/*this*/ ж<LruList<K, V>> Ꮡl, ж<Entry<K, V>> Ꮡe, ж<Entry<K, V>> Ꮡat) {
    ref var l = ref Ꮡl.DerefOrNull();
    ref var e = ref Ꮡe.DerefOrNull();
    ref var at = ref Ꮡat.DerefOrNull();

    e.prev = Ꮡat;
    e.next = at.next;
    e.prev.next = Ꮡe;
    e.next.prev = Ꮡe;
    e.list = Ꮡl;
    l.len++;
    return Ꮡe;
}

internal static ж<Entry<K, V>> insertValue⁔<K, V>(/*this*/ ж<LruList<K, V>> Ꮡl, K k, V v, time.Time expiresAt, ж<Entry<K, V>> at) {
    return Ꮡl.insert(Ꮡ(new Entry<K, V>(Value: v.ΔCopy(), Key: k.ΔCopy(), ExpiresAt: expiresAt)), at);
}

internal static V Remove⁔<K, V>(/*this*/ ref LruList<K, V> l, ж<Entry<K, V>> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    e.prev.next = e.next;
    e.next.prev = e.prev;
    e.next = default;
    e.prev = default;
    e.list = default;
    l.len--;

    return e.Value.ΔCopy();
}

internal static void move⁔<K, V>(/*this*/ ref LruList<K, V> l, ж<Entry<K, V>> Ꮡe, ж<Entry<K, V>> Ꮡat) {
    ref var e = ref Ꮡe.DerefOrNull();
    ref var at = ref Ꮡat.DerefOrNull();

    if (Ꮡe == Ꮡat) {
        return;
    }
    e.prev.next = e.next;
    e.next.prev = e.prev;

    e.prev = Ꮡat;
    e.next = at.next;
    e.prev.next = Ꮡe;
    e.next.prev = Ꮡe;
}

internal static ж<Entry<K, V>> PushFront⁔<K, V>(/*this*/ ж<LruList<K, V>> Ꮡl, K k, V v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    Ꮡl.lazyInit();
    return Ꮡl.insertValue(k, v, new time.Time(), Ꮡl.Ꮡroot);
}

internal static ж<Entry<K, V>> PushFrontExpirable⁔<K, V>(/*this*/ ж<LruList<K, V>> Ꮡl, K k, V v, time.Time expiresAt) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    Ꮡl.lazyInit();
    return Ꮡl.insertValue(k, v, expiresAt, Ꮡl.Ꮡroot);
}

internal static void MoveToFront⁔<K, V>(/*this*/ ж<LruList<K, V>> Ꮡl, ж<Entry<K, V>> Ꮡe) {
    ref var l = ref Ꮡl.DerefOrNull();
    ref var e = ref Ꮡe.DerefOrNull();

    if (e.list != Ꮡl || l.root.next == Ꮡe) {
        return;
    }
    l.move(Ꮡe, Ꮡl.Ꮡroot);
}

} // end internal_package
