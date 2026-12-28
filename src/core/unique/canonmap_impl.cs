// canonmap_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Parts of this file are derived from Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - newCanonMap: DERIVED FROM src/unique/canonmap.go, Go 1.26.12, func newCanonMap.
// - runtime_rand, keyHash: original go2cs code.
//
// newCanonMap has a hash of its own. Go takes the one of the type descriptor of map[T]struct{}, which hashes the key at an address.
// A descriptor here has no such function: its Hasher answers the seed for every key (MapType in internal/abi/type_impl.cs says
// why). With that hash the whole map was one chain: a Make took time in proportion to the values made before it, and a value
// that Go cannot hash (`unique.Make[any]([]int{1})`) got a handle where Go panics.
//
// Hand-written implementation of canonmap.go's //go:linkname runtime primitive (`runtime_rand`, new at
// Go 1.26), which seeds each canonMap's hash. In Go, runtime.rand is the runtime's per-m ChaCha8
// generator, seeded from OS entropy. go2cs emits the linkname as a bodyless `partial`; without a body here
// the PartialStubGenerator fills it with a throwing stub and every unique.Make dies at its first map.
//
// It is not forwarded to the converted runtime.rand: that reads getg().m.chacha8, and the managed getg
// mints a fresh m per goroutine without mrandinit, so its ChaCha8 state is unseeded and every goroutine
// would draw the same seed. Random.Shared is OS-entropy seeded and thread-safe, as net, os, math/rand and
// math/rand/v2 already use for the same hook.

using System;
using System.Buffers.Binary;
using System.Collections.Generic;

// Hand-owned (no canonmap_impl.go exists, so a reconvert never regenerates it); marked for consistency
// with the other hand-owned companions.
[module: go.GoManualConversion]

namespace go;

using @unsafe = unsafe_package;
using go.golib;
using weak = weak_package;
using go.sync;

partial class unique_package
{
    internal static ж<canonMap<T>> newCanonMap<T>()
    {
        ж<canonMap<T>> cm = @new<canonMap<T>>();
        cm.Ꮡroot.Store(newIndirectNode<T>(nil));
        cm.hash = keyHash<T>;
        cm.seed = (uintptr)runtime_rand();
        return cm;
    }

    // The hash of the key at p, by the comparer that a map[T] of the program has: equal keys hash alike, a NaN hashes at random,
    // and a key that holds a slice, a map or a func is refused with Go's panic. The seed and the multiplications spread the 32
    // bits it gives over all 64, since the map reads the highest first.
    private static uintptr keyHash<T>(@unsafe.Pointer p, uintptr seed)
    {
        // A nil interface is a key like another: the slot is read as it is, since the pointer's Value refuses one.
        T key = @unsafe.Pointer.To<T>(p).ValueSlot;
        ulong hash = key is null ? 0 : (uint)(GoEqualityComparer.ForKeys<T>() ?? EqualityComparer<T>.Default).GetHashCode(key);

        hash = (hash ^ (ulong)seed) * 0x9E3779B97F4A7C15;
        hash = (hash ^ hash >> 32) * 0xD6E8FEB86659FD93;
        return (uintptr)(hash ^ hash >> 32);
    }

    // As converted, but for Exempt: the canonical value is seen through Handle.Value alone, which copies it.
    internal static (ж<entry<T>>, ж<T>, weak.Pointer<T>) newEntryNode<T>(T key, uintptr hash)
    {
        ж<T> k = Ꮡ(key.ΔCopy());
        ArrayOwners.Exempt(k);
        weak.Pointer<T> wp = weak.Make(k);
        return (Ꮡ(new entry<T>(node: new node<T>(isEntry: true), key: wp, hash: hash)), k, wp);
    }

    internal static partial uint64 runtime_rand()
    {
        Span<byte> bytes = stackalloc byte[8];
        Random.Shared.NextBytes(bytes);
        return BinaryPrimitives.ReadUInt64LittleEndian(bytes);
    }
}
