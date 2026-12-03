// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.crypto.@internal.boring;

using fmt = fmt_package;
using runtime = runtime_package;
using sync = sync_package;
using atomic = go.sync.atomic_package;
using testing = testing_package;
using go.sync;
using static go.crypto.@internal.boring.bcache_package;

partial class bcache_internal_test_package {

internal static readonly ж<global::go.crypto.@internal.boring.bcache_package.Cache<nint, int32>> ᏑregisteredCache = new StaticBox<global::go.crypto.@internal.boring.bcache_package.Cache<nint, int32>>(default(global::go.crypto.@internal.boring.bcache_package.Cache<nint, int32>));
internal static ref global::go.crypto.@internal.boring.bcache_package.Cache<nint, int32> registeredCache => ref ((StaticBox<global::go.crypto.@internal.boring.bcache_package.Cache<nint, int32>>)ᏑregisteredCache).ValueSlot;

[GoInit] internal static void init() {
    ᏑregisteredCache.Register();
}

internal static readonly ж<atomic.Uint32> Ꮡseq = new StaticBox<atomic.Uint32>(default(atomic.Uint32));
internal static ref atomic.Uint32 seq => ref ((StaticBox<atomic.Uint32>)Ꮡseq).ValueSlot;

internal static ж<T> next<T>()
    where T : /* int | int32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var x = @new<T>();
    x.ValueSlot = builtin.ConvertToType<T>(Ꮡseq.Add(1));
    return x;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string nilˢ => ref nilˢᵇ;
private static readonly @string nilˢᵇ = "nil"u8;

internal static @string str<T>(ж<T> Ꮡx)
    where T : /* int | int32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    ref var x = ref Ꮡx.DerefOrNull();

    if (Ꮡx == nil) {
        return nilˢ;
    }
    return fmt.Sprint(x);
}

public static partial void TestCache(ж<testing.T> t) {
    // Use unregistered cache for functionality tests,
    // to keep the runtime from clearing behind our backs.
    var c = @new<global::go.crypto.@internal.boring.bcache_package.Cache<nint, int32>>();

    // Create many entries.
    var m = new map<ж<nint>, ж<int32>>();
    for (nint i = 0; i < 10000; i++) {
        var k = next<nint>();
        var v = next<int32>();
        m[k] = v;
        c.Put(k, v);
    }

    // Overwrite a random 20% of those.
    nint n = 0;
    foreach (var (k, _) in m) {
        var v = next<int32>();
        m[k] = v;
        c.Put(k, v);
        n++; if (n >= 2000) {
            break;
        }
    }

    // Check results.
    foreach (var (k, v) in m) {
        var cv = c.Get(k); if (cv != v) {
            var evalᴛ1 = str(k);
            var evalᴛ2 = str(cv);
            var evalᴛ3 = str(v);
            t.Fatalf("c.Get(%v) = %v, want %v", evalᴛ1, evalᴛ2, evalᴛ3);
        }
    }

    c.Clear();
    foreach (var (k, _) in m) {
        var cv = c.Get(k); if (cv != nil) {
            var evalᴛ4 = str(k);
            var evalᴛ5 = str(cv);
            t.Fatalf("after GC, c.Get(%v) = %v, want nil", evalᴛ4, evalᴛ5);
        }
    }

    // Check that registered cache is cleared at GC.
    c = ᏑregisteredCache;
    foreach (var (k, v) in m) {
        c.Put(k, v);
    }
    runtime.GC();
    foreach (var (k, _) in m) {
        var cv = c.Get(k); if (cv != nil) {
            var evalᴛ6 = str(k);
            var evalᴛ7 = str(cv);
            t.Fatalf("after Clear, c.Get(%v) = %v, want nil", evalᴛ6, evalᴛ7);
        }
    }

    // Check that cache works for concurrent access.
    // Lists are discarded if they reach 1000 entries,
    // and there are cacheSize list heads, so we should be
    // able to do 100 * cacheSize entries with no problem at all.
    c = @new<global::go.crypto.@internal.boring.bcache_package.Cache<nint, int32>>();
    ref var barrier = ref heap(new sync.WaitGroup(), out var Ꮡbarrier);
    ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
    const nint N = 100;
    Ꮡbarrier.Add(N);
    Ꮡwg.Add(N);
    ref var lost = ref heap(new int32(), out var Ꮡlost);
    for (nint i = 0; i < N; i++) {
        var cʗ1 = c;
        goǃ([GoFunc("TestCache.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);

            var mΔ1 = new map<ж<nint>, ж<int32>>();
            for (nint j = 0; j < cacheSize; j++) {
                var (k, v) = (next<nint>(), next<int32>());
                mΔ1[k] = v;
                cʗ1.Put(k, v);
            }
            Ꮡbarrier.Done();
            Ꮡbarrier.Wait();

            foreach (var (k, v) in mΔ1) {
                var cv = cʗ1.Get(k); if (cv != v) {
                    var evalᴛ8 = str(k);
                    var evalᴛ9 = str(cv);
                    var evalᴛ10 = str(v);
                    t.Errorf("c.Get(%v) = %v, want %v", evalᴛ8, evalᴛ9, evalᴛ10);
                    atomic.AddInt32(Ꮡlost, +1);
                }
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡwg.Wait();
    if (lost != 0) {
        t.Errorf("lost %d entries", lost);
    }
}

} // end bcache_internal_test_package
