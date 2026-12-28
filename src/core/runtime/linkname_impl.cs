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
// github.com/cockroachdb/pebble's write batches are mallocgc's bytes. A pull is a bodyless declaration in the module,
// which was a stub that throws NotImplementedException, an exception no recover catches.
//
// Each body is runtime's own, called under a public name, so the runtime's functions keep their Go access. Those that
// say so in their remarks have something of their own, because Go's body reads a P, an M's fields or a span, which a
// .NET program does not have. The converter's other table for them is linknamePullBodies (linknamePulls.go).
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

    /// <summary>
    /// <c>runtime.typehash</c>: the hash of the value of type <paramref name="t"/> that <paramref name="p"/> points at,
    /// from the seed <paramref name="h"/>. <paramref name="t"/> is the number of an interface's Type word.
    /// </summary>
    /// <remarks>
    /// Go walks the value's memory by its type. Here the value is hashed by the rule a map's key is hashed by
    /// (<see cref="GoEqualityComparer"/>), which gives equal values equal hashes for every type Go can compare and panics
    /// with Go's text on one it cannot hash. The hash then takes the seed as Go's 8-byte hash does. xsync passes an
    /// interface's Data word for a key type that is an interface. Where that word is itself a pointer or a chan, Go
    /// hashes the memory it points at; here the word's number is hashed.
    /// </remarks>
    public static uintptr GoLinknameTypehash(uintptr t, @unsafe.Pointer p, uintptr h)
    {
        if (!s_typehashTypes.TryGetValue(t.Value, out (System.Type type, object descriptor) known))
        {
            if (InterfaceHeaders.DescriptorNamed(t.Value) is not { } descriptor || InterfaceHeaders.SystemTypeOf(descriptor) is not { } named)
                throw RuntimeErrorPanic.RuntimeRaised("runtime.typehash: pulled by name with a type word that is no type descriptor this runtime minted");

            // The entry holds the descriptor, so the number keeps its meaning.
            s_typehashTypes[t.Value] = known = (named, descriptor);
        }

        return hashManagedBytes(System.BitConverter.GetBytes((long)GoEqualityComparer.InterfacePartHash(typehashValue(known.type, p))), h);
    }

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<nuint, (System.Type type, object descriptor)> s_typehashTypes = new();

    // The value of the type at p: the variable p was made from, or the one its number names.
    private static object? typehashValue(System.Type type, @unsafe.Pointer p)
    {
        nuint number = (nuint)(uintptr)p!;

        if ((GoReflect.ResolveNewAtSource(p?.RetainedSource, number, type) ?? GoReflect.ResolveNewAtPointee(number, type)) is IGoReflectBox box)
            return box.ReadBoxSlot();

        // The Data word of an interface that holds one pointer, map, chan or func: p is the value, not a pointer to it.
        if (GoReflect.GoIsDirectIface(type, null))
            return number;

        throw RuntimeErrorPanic.RuntimeRaised($"runtime.typehash: pulled by name with a pointer that names no {GoReflect.GoTypeName(type)}");
    }

    /// <summary><c>runtime.nanotime</c>: the monotonic clock, in nanoseconds.</summary>
    public static int64 GoLinknameNanotime() => nanotime();

    /// <summary><c>runtime.cputicks</c>: the tick clock.</summary>
    public static int64 GoLinknameCputicks() => cputicks();

    /// <summary><c>runtime.memclrNoHeapPointers</c>: clears <paramref name="n"/> bytes at <paramref name="p"/>.</summary>
    public static void GoLinknameMemclrNoHeapPointers(@unsafe.Pointer p, uintptr n) => memclrNoHeapPointers(p, n);

    /// <summary><c>runtime.memmove</c>: copies <paramref name="n"/> bytes, overlap safe.</summary>
    public static void GoLinknameMemmove(@unsafe.Pointer to, @unsafe.Pointer from, uintptr n) => memmove(to, from, n);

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

    /// <summary><c>runtime.cheaprand</c>: 32 random bits.</summary>
    /// <remarks>Go's body steps a state that each M is given at its start; here the numbers are .NET's.</remarks>
    public static uint32 GoLinknameCheaprand() => (uint32)System.Random.Shared.NextInt64(1L << 32);

    /// <summary><c>runtime.cheaprand64</c>: 63 random bits.</summary>
    public static int64 GoLinknameCheaprand64() => (int64)GoLinknameCheaprand() << 31 ^ (int64)GoLinknameCheaprand();

    /// <summary><c>runtime.cheaprandn</c>: a random number below <paramref name="n"/>, and 0 for 0.</summary>
    public static uint32 GoLinknameCheaprandn(uint32 n) => (uint32)(((uint64)GoLinknameCheaprand() * n) >> 32);

    /// <summary><c>runtime.wakep</c>: starts an M for an idle P. Every goroutine here has its thread already.</summary>
    public static void GoLinknameWakep() { }

    /// <summary><c>runtime.goyield</c>: lets another goroutine run.</summary>
    /// <remarks>Go's puts the caller at the end of its own P's queue rather than the global one. There is one queue here.</remarks>
    public static void GoLinknameGoyield() => Gosched();

    /// <summary><c>runtime.entersyscall</c>: the calling goroutine is about to make a system call.</summary>
    public static void GoLinknameEntersyscall() => entersyscall();

    /// <summary><c>runtime.entersyscallblock</c>: as entersyscall, for a call that is known to wait.</summary>
    public static void GoLinknameEntersyscallblock() => entersyscallblock();

    /// <summary><c>runtime.exitsyscall</c>: the system call has returned.</summary>
    public static void GoLinknameExitsyscall() => exitsyscall();

    /// <summary><c>runtime.procyield</c>: spins for <paramref name="cycles"/> pauses.</summary>
    public static void GoLinknameProcyield(uint32 cycles) => procyield(cycles);

    /// <summary><c>sync.runtime_canSpin</c>: no, as internal/sync answers its own Mutex (internal/sync/runtime_impl.cs).</summary>
    public static bool GoLinknameCanSpin(nint i) => false;

    /// <summary><c>sync.runtime_doSpin</c>: one round of active spinning.</summary>
    public static void GoLinknameDoSpin() => procyield(active_spin_cnt);

    /// <summary>
    /// <c>runtime.procPin</c>: keeps the calling goroutine on its P, and returns the P's number, which is below GOMAXPROCS.
    /// </summary>
    /// <remarks>
    /// What a program takes from it is that no other goroutine has the number until procUnpin, so that it may use an
    /// element of its own without a lock. So a number is taken here as a lock is: the one this thread had last if it is
    /// free, or the next free one. A second procPin before the procUnpin answers the same number, as in Go. A goroutine
    /// may not block while it is pinned, so a number is never held for long.
    /// </remarks>
    public static nint GoLinknameProcPin()
    {
        if (t_pins++ > 0)
            return t_pinned;

        for (System.Threading.SpinWait spin = default; ; spin.SpinOnce())
        {
            int count = (int)System.Math.Min(GOMAXPROCS(0), s_pinned.Length);

            for (int i = 0; i < count; i++)
            {
                int number = (t_pinned + i) % count;

                if (System.Threading.Interlocked.CompareExchange(ref s_pinned[number], 1, 0) == 0)
                    return t_pinned = number;
            }
        }
    }

    /// <summary><c>runtime.procUnpin</c>: the end of <see cref="GoLinknameProcPin"/>.</summary>
    public static void GoLinknameProcUnpin()
    {
        if (--t_pins == 0)
            System.Threading.Volatile.Write(ref s_pinned[t_pinned], 0);
    }

    private static readonly int[] s_pinned = new int[4096];
    [System.ThreadStatic] private static int t_pinned;
    [System.ThreadStatic] private static int t_pins;

    /// <summary><c>runtime.walltime</c>: the wall clock, in seconds since 1970 and nanoseconds of the second.</summary>
    public static (int64 sec, int32 nsec) GoLinknameWalltime()
    {
        long ticks = System.DateTime.UtcNow.Ticks - System.DateTime.UnixEpoch.Ticks;

        return (ticks / System.TimeSpan.TicksPerSecond, (int32)(ticks % System.TimeSpan.TicksPerSecond) * 100);
    }

    /// <summary>
    /// <c>runtime.callers</c>: the program counters of the calling goroutine's stack, where a <paramref name="skip"/> of 0
    /// is the function that calls it.
    /// </summary>
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining), System.Security.DynamicSecurityMethod]
    public static nint GoLinknameCallers(nint skip, slice<uintptr> pcbuf) => captureCallers(skip + 2, pcbuf);

    /// <summary>
    /// <c>runtime.callers</c> with the slice of program counters in its three words, as github.com/phuslu/log declares it to
    /// ask for a single one without a slice of its own.
    /// </summary>
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining), System.Security.DynamicSecurityMethod]
    public static nint GoLinknameCallersAt(nint skip, ж<uintptr> pc, nint len, nint cap) => captureCallers(skip + 2, @unsafe.Slice(pc, len));

    /// <summary><c>runtime.add</c>: the pointer <paramref name="x"/> bytes after <paramref name="p"/>.</summary>
    public static @unsafe.Pointer GoLinknameAdd(@unsafe.Pointer p, uintptr x) => add(p, x);

    /// <summary><c>runtime.noescape</c>: <paramref name="p"/>. What it hides from Go's escape analysis has no meaning here.</summary>
    public static @unsafe.Pointer GoLinknameNoescape(@unsafe.Pointer p) => p;

    /// <summary><c>runtime.memequal</c>: whether <paramref name="size"/> bytes at the two pointers are equal.</summary>
    public static bool GoLinknameMemequal(@unsafe.Pointer a, @unsafe.Pointer b, uintptr size) => memequal(a, b, size);

    /// <summary>
    /// <c>runtime.atomicwb</c>: the write barrier that goes before an atomic store of a pointer. The store is the caller's,
    /// and .NET's own barrier goes with it.
    /// </summary>
    public static void GoLinknameAtomicwb(ж<@unsafe.Pointer> ptr, @unsafe.Pointer @new) { }

    /// <summary><c>runtime.stringHash</c>: the hash of a string, from the seed <paramref name="seed"/>.</summary>
    public static uintptr GoLinknameStringHash(@string s, uintptr seed) => stringHash(s, seed);

    /// <summary><c>runtime.nilinterhash</c>: the hash of the empty interface that <paramref name="p"/> points at.</summary>
    /// <remarks>By the rule of <see cref="GoLinknameTypehash"/>. An interface that holds nothing answers the seed, as in Go.</remarks>
    public static uintptr GoLinknameNilinterhash(@unsafe.Pointer p, uintptr h) => (@unsafe.Pointer.To<object>(p)).Value is { } value
        ? hashManagedBytes(System.BitConverter.GetBytes((long)GoEqualityComparer.InterfacePartHash(value)), h)
        : h;

    /// <summary><c>runtime.cmpstring</c>: -1, 0 or 1, as <paramref name="a"/> sorts before, with or after <paramref name="b"/>.</summary>
    public static nint GoLinknameCmpstring(@string a, @string b) => System.Math.Sign(a.CompareTo(b));

    /// <summary><c>runtime.convT64</c>: a pointer to a copy of <paramref name="val"/>, the Data word of an interface that holds it.</summary>
    public static @unsafe.Pointer GoLinknameConvT64(uint64 val) => @unsafe.Pointer.FromPinnedBox(builtin.Ꮡ(val));

    /// <summary><c>runtime.convTstring</c>: as convT64, for a string.</summary>
    public static @unsafe.Pointer GoLinknameConvTstring(@string val) => @unsafe.Pointer.FromBox(builtin.Ꮡ(val));

    /// <summary><c>runtime.convTslice</c>: as convT64, for a slice.</summary>
    public static @unsafe.Pointer GoLinknameConvTslice(slice<byte> val) => @unsafe.Pointer.FromBox(builtin.Ꮡ(val));

    /// <summary><c>sync.runtime_Semacquire</c>: waits until the count at <paramref name="s"/> is above 0 and takes one.</summary>
    public static void GoLinknameSemacquire(ж<uint32> s) => sync_runtime_Semacquire(s);

    /// <summary><c>sync.runtime_Semrelease</c>: adds one to the count at <paramref name="s"/> and wakes a goroutine that waits.</summary>
    public static void GoLinknameSemrelease(ж<uint32> s, bool handoff, nint skipframes) => sync_runtime_Semrelease(s, handoff, skipframes);

    /// <summary><c>sync.runtime_registerPoolCleanup</c>: the function that each collection begins with.</summary>
    public static void GoLinknameRegisterPoolCleanup(System.Action cleanup) => sync_runtime_registerPoolCleanup(cleanup);

    /// <summary><c>runtime/pprof.runtime_FrameStartLine</c>: the line of the function's <c>func</c> keyword.</summary>
    public static nint GoLinknameFrameStartLine(ж<Frame> f) => f.Value.startLine;
}
