// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

namespace go.github.com.hashicorp.golang_lru.v2;

partial class simplelru_package {

partial interface LRUCache<K, V> {
    bool Add(K key, V value);
    (V value, bool ok) Get(K key);
    bool /*ok*/ Contains(K key);
    (V value, bool ok) Peek(K key);
    bool Remove(K key);
    (K, V, bool) RemoveOldest();
    (K, V, bool) GetOldest();
    slice<K> Keys();
    slice<V> Values();
    nint Len();
    void Purge();
    nint Resize(nint _);
}

} // end simplelru_package
