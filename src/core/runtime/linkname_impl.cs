// linkname_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// go2cs HAND-OWNED: the bodies that a published module's //go:linkname pull of a runtime function forwards to (the
// converter's linknameForwardBridges, visitFuncDecl.go). Go keeps these runtime functions linkable for the modules its
// own comments name (alg.go, malloc.go, stubs.go, time_nofake.go: "widely used packages access it using linkname"):
// github.com/dgraph-io/ristretto hashes every key with memhash, github.com/ethereum/go-ethereum's clock is nanotime,
// github.com/cockroachdb/pebble's write batches are mallocgc's bytes, golang.org/x/sys/unix's Auxv is getAuxv's. A pull
// is a bodyless declaration in the module, which was a stub that throws NotImplementedException, an exception no recover catches.
//
// Each body is runtime's own, called under a public name, so the runtime's functions keep their Go access. The one
// with something of its own is mallocgc.
using go.golib;

[module: go.GoManualConversion]

namespace go;

using @unsafe = unsafe_package;

partial class runtime_package
{
    /// <summary><c>runtime.memhash</c>: the hash of the <paramref name="s"/> bytes at <paramref name="p"/>.</summary>
    public static uintptr GoLinknameMemhash(@unsafe.Pointer p, uintptr h, uintptr s) => memhash(p, h, s);

    /// <summary><c>runtime.strhash</c>: the hash of the string <paramref name="p"/> points at.</summary>
    public static uintptr GoLinknameStrhash(@unsafe.Pointer p, uintptr h) => strhash(p, h);

    /// <summary><c>runtime.nanotime</c>: the monotonic clock, in nanoseconds.</summary>
    public static int64 GoLinknameNanotime() => nanotime();

    /// <summary><c>runtime.cputicks</c>: the tick clock.</summary>
    public static int64 GoLinknameCputicks() => cputicks();

    /// <summary><c>runtime.memclrNoHeapPointers</c>: clears <paramref name="n"/> bytes at <paramref name="p"/>.</summary>
    public static void GoLinknameMemclrNoHeapPointers(@unsafe.Pointer p, uintptr n) => memclrNoHeapPointers(p, n);

    /// <summary><c>runtime.memmove</c>: copies <paramref name="n"/> bytes, overlap safe.</summary>
    public static void GoLinknameMemmove(@unsafe.Pointer to, @unsafe.Pointer from, uintptr n) => memmove(to, from, n);

    /// <summary><c>runtime.getAuxv</c>: the auxiliary vector's (tag, value) pairs; empty where there is none.</summary>
    public static slice<uintptr> GoLinknameGetAuxv() => getAuxv();

    /// <summary><c>runtime.throw</c>: the fatal error report, which nothing recovers.</summary>
    public static void GoLinknameThrow(@string s) => @throw(s);

    /// <summary>
    /// <c>runtime.mallocgc</c> for a request with no type: <paramref name="size"/> bytes that hold no pointers, as the
    /// address of element 0 of a new byte slice, so the slice a puller takes over the address is that slice's storage.
    /// </summary>
    /// <remarks>
    /// The bytes are zero whatever <paramref name="needzero"/> says: Go promises nothing about them when it is false.
    /// Zero bytes are the zero base, as in Go. A request WITH a type is refused by name: its word is the address of a
    /// runtime type descriptor, and the storage it asks for holds pointers, which a byte slice cannot.
    /// </remarks>
    public static @unsafe.Pointer GoLinknameMallocgc(uintptr size, @unsafe.Pointer typ, bool needzero)
    {
        if (size.Value == 0)
            return @unsafe.Pointer.FromBox(Ꮡzerobase);

        if (typ is not null && typ != nil)
            throw RuntimeErrorPanic.RuntimeRaised("runtime.mallocgc: pulled by name with a type, and go2cs answers only a request for bytes with no type");

        // Go's own limit answer (mallocgcLarge) is the fatal "out of memory"; no managed array is longer than this.
        if (size.Value > (nuint)System.Array.MaxLength)
            @throw("out of memory");

        return @unsafe.Pointer.FromPinnedBox(builtin.Ꮡ(new slice<byte>((nint)size.Value), 0));
    }
}
