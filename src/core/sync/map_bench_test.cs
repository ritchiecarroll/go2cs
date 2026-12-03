// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using fmt = fmt_package;
using isync = @internal.sync_package;
using reflect = reflect_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using Δtesting = testing_package;
using go.sync;
using static go.sync_internal_test_package;

partial class sync_test_package {

partial struct bench {
    internal Action<ж<Δtesting.B>, mapInterface> setup;
    internal Action<ж<Δtesting.B>, ж<Δtesting.PB>, nint, mapInterface> perG;
}

internal static void benchMap(ж<Δtesting.B> b, bench bench) {
    foreach (var (_, vᴛ1) in range(array<mapInterface>([new sync_test_package.DeepCopyMapжmapInterface(Ꮡ(new DeepCopyMap())), new sync_test_package.RWMutexMapжmapInterface(Ꮡ(new RWMutexMap())), new sync_test_package.sync_HashTrieMapжmapInterface(Ꮡ(new isync.HashTrieMap<any, any>())), new sync_test_package.sync_MapжmapInterface(Ꮡ(new Δsync.Map()))]))) {
        ref var m = ref heap<mapInterface>(out var Ꮡm);
        m = vᴛ1;

        var benchʗ1 = bench;
        b.Run(fmt.Sprintf("%T"u8, m), [GoFunc("benchMap.func1")] (ж<Δtesting.B> bΔ1) => {
            Ꮡm.ValueSlot = reflect.New(reflect.TypeOf(Ꮡm.ValueSlot).Elem()).Interface()._<mapInterface>();
            if (benchʗ1.setup != nil) {
                benchʗ1.setup(bΔ1, Ꮡm.ValueSlot);
            }

            bΔ1.ReportAllocs();
            bΔ1.ResetTimer();

            ref var i = ref heap(new int64(), out var Ꮡi);
            var benchʗ2 = benchʗ1;
            bΔ1.RunParallel([GoFunc("benchMap.func1.1")] (ж<Δtesting.PB> pb) => {
                nint id = (nint)(atomic.AddInt64(Ꮡi, 1) - 1);
                benchʗ2.perG(bΔ1, pb, id * (~bΔ1).N, Ꮡm.ValueSlot);
            });
        });
    }
}

public static void BenchmarkMapLoadMostlyHits(ж<Δtesting.B> b) {
    UntypedInt hits = 1023;
    UntypedInt misses = 1;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapLoadMostlyHits.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            for (nint i = 0; i < hits; i++) {
                m.LoadOrStore(i, i);
            }
            // Prime the map to get it into a steady state.
            for (nint i = 0; i < (nint)(hits * 2); i++) {
                m.Load(i % (nint)hits);
            }
        },

        perG: [GoFunc("BenchmarkMapLoadMostlyHits.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                m.Load(i % (nint)(hits + misses));
            }
        }
    ));
}

public static void BenchmarkMapLoadMostlyMisses(ж<Δtesting.B> b) {
    UntypedInt hits = 1;
    UntypedInt misses = 1023;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapLoadMostlyMisses.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            for (nint i = 0; i < hits; i++) {
                m.LoadOrStore(i, i);
            }
            // Prime the map to get it into a steady state.
            for (nint i = 0; i < (nint)(hits * 2); i++) {
                m.Load(i % (nint)hits);
            }
        },

        perG: [GoFunc("BenchmarkMapLoadMostlyMisses.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                m.Load(i % (nint)(hits + misses));
            }
        }
    ));
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object deepCopyMapHasQuadraticˢ = (@string)"DeepCopyMap has quadratic running time."u8;

public static void BenchmarkMapLoadOrStoreBalanced(ж<Δtesting.B> b) {
    UntypedInt hits = 128;
    UntypedInt misses = 128;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapLoadOrStoreBalanced.func1")] (ж<Δtesting.B> bΔ1, mapInterface m) => {
            var (_, ok) = m._<ж<DeepCopyMap>>(ᐧ); if (ok) {
                bΔ1.Skip(deepCopyMapHasQuadraticˢ);
            }
            for (nint i = 0; i < hits; i++) {
                m.LoadOrStore(i, i);
            }
            // Prime the map to get it into a steady state.
            for (nint i = 0; i < (nint)(hits * 2); i++) {
                m.Load(i % (nint)hits);
            }
        },

        perG: [GoFunc("BenchmarkMapLoadOrStoreBalanced.func2")] (ж<Δtesting.B> bΔ2, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                nint j = i % (nint)(hits + misses);
                if (j < hits) {
                    var (_, ok) = m.LoadOrStore(j, i); if (!ok) {
                        bΔ2.Fatalf("unexpected miss for %v", j);
                    }
                } else {
                    var (v, loaded) = m.LoadOrStore(i, i); if (loaded) {
                        bΔ2.Fatalf("failed to store %v: existing value %v", i, v);
                    }
                }
            }
        }
    ));
}

public static void BenchmarkMapLoadOrStoreUnique(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapLoadOrStoreUnique.func1")] (ж<Δtesting.B> bΔ1, mapInterface m) => {
            var (_, ok) = m._<ж<DeepCopyMap>>(ᐧ); if (ok) {
                bΔ1.Skip(deepCopyMapHasQuadraticˢ);
            }
        },

        perG: [GoFunc("BenchmarkMapLoadOrStoreUnique.func2")] (ж<Δtesting.B> bΔ2, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                m.LoadOrStore(i, i);
            }
        }
    ));
}

public static void BenchmarkMapLoadOrStoreCollision(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapLoadOrStoreCollision.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            m.LoadOrStore((nint)0, (nint)0);
        },

        perG: [GoFunc("BenchmarkMapLoadOrStoreCollision.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                m.LoadOrStore((nint)0, (nint)0);
            }
        }
    ));
}

public static void BenchmarkMapLoadAndDeleteBalanced(ж<Δtesting.B> b) {
    UntypedInt hits = 128;
    UntypedInt misses = 128;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapLoadAndDeleteBalanced.func1")] (ж<Δtesting.B> bΔ1, mapInterface m) => {
            var (_, ok) = m._<ж<DeepCopyMap>>(ᐧ); if (ok) {
                bΔ1.Skip(deepCopyMapHasQuadraticˢ);
            }
            for (nint i = 0; i < hits; i++) {
                m.LoadOrStore(i, i);
            }
            // Prime the map to get it into a steady state.
            for (nint i = 0; i < (nint)(hits * 2); i++) {
                m.Load(i % (nint)hits);
            }
        },

        perG: [GoFunc("BenchmarkMapLoadAndDeleteBalanced.func2")] (ж<Δtesting.B> bΔ2, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                nint j = i % (nint)(hits + misses);
                if (j < hits) {
                    m.LoadAndDelete(j);
                } else {
                    m.LoadAndDelete(i);
                }
            }
        }
    ));
}

public static void BenchmarkMapLoadAndDeleteUnique(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapLoadAndDeleteUnique.func1")] (ж<Δtesting.B> bΔ1, mapInterface m) => {
            var (_, ok) = m._<ж<DeepCopyMap>>(ᐧ); if (ok) {
                bΔ1.Skip(deepCopyMapHasQuadraticˢ);
            }
        },

        perG: [GoFunc("BenchmarkMapLoadAndDeleteUnique.func2")] (ж<Δtesting.B> bΔ2, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                m.LoadAndDelete(i);
            }
        }
    ));
}

public static void BenchmarkMapLoadAndDeleteCollision(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapLoadAndDeleteCollision.func1")] (ж<Δtesting.B> _Δp0, mapInterface m) => {
            m.LoadOrStore((nint)0, (nint)0);
        },

        perG: [GoFunc("BenchmarkMapLoadAndDeleteCollision.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                var (_, loaded) = m.LoadAndDelete((nint)0); if (loaded) {
                    m.Store((nint)0, (nint)0);
                }
            }
        }
    ));
}

public static void BenchmarkMapRange(ж<Δtesting.B> b) {
    const nint mapSize = /* 1 << 10 */ 1024;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapRange.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            for (nint i = 0; i < mapSize; i++) {
                m.Store(i, i);
            }
        },

        perG: [GoFunc("BenchmarkMapRange.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                m.Range([GoFunc("BenchmarkMapRange.func2.1")] (any _Δp0, any _Δp1) => true);
            }
        }
    ));
}

// BenchmarkMapAdversarialAlloc tests performance when we store a new value
// immediately whenever the map is promoted to clean and otherwise load a
// unique, missing key.
//
// This forces the Load calls to always acquire the map's mutex.
public static void BenchmarkMapAdversarialAlloc(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        perG: [GoFunc("BenchmarkMapAdversarialAlloc.func1")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            int64 stores = default, loadsSinceStore = default;
            for (; pb.Next(); i++) {
                m.Load(i);
                loadsSinceStore++; if (loadsSinceStore > stores) {
                    m.LoadOrStore(i, stores);
                    loadsSinceStore = 0;
                    stores++;
                }
            }
        }
    ));
}

// BenchmarkMapAdversarialDelete tests performance when we periodically delete
// one key and add a different one in a large map.
//
// This forces the Load calls to always acquire the map's mutex and periodically
// makes a full copy of the map despite changing only one entry.
public static void BenchmarkMapAdversarialDelete(ж<Δtesting.B> b) {
    const nint mapSize = /* 1 << 10 */ 1024;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapAdversarialDelete.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            for (nint i = 0; i < mapSize; i++) {
                m.Store(i, i);
            }
        },

        perG: [GoFunc("BenchmarkMapAdversarialDelete.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                m.Load(i);

                if (i % mapSize == 0) {
                    m.Range([GoFunc("BenchmarkMapAdversarialDelete.func2.1")] (any k, any _) => {
                        m.Delete(k);
                        return false;
                    });
                    m.Store(i, i);
                }
            }
        }
    ));
}

public static void BenchmarkMapDeleteCollision(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapDeleteCollision.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            m.LoadOrStore((nint)0, (nint)0);
        },

        perG: [GoFunc("BenchmarkMapDeleteCollision.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                m.Delete((nint)0);
            }
        }
    ));
}

public static void BenchmarkMapSwapCollision(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapSwapCollision.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            m.LoadOrStore((nint)0, (nint)0);
        },

        perG: [GoFunc("BenchmarkMapSwapCollision.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                m.Swap((nint)0, (nint)0);
            }
        }
    ));
}

public static void BenchmarkMapSwapMostlyHits(ж<Δtesting.B> b) {
    UntypedInt hits = 1023;
    UntypedInt misses = 1;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapSwapMostlyHits.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            for (nint i = 0; i < hits; i++) {
                m.LoadOrStore(i, i);
            }
            // Prime the map to get it into a steady state.
            for (nint i = 0; i < (nint)(hits * 2); i++) {
                m.Load(i % (nint)hits);
            }
        },

        perG: [GoFunc("BenchmarkMapSwapMostlyHits.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                if (i % (nint)(hits + misses) < hits) {
                    nint v = i % (nint)(hits + misses);
                    m.Swap(v, v);
                } else {
                    m.Swap(i, i);
                    m.Delete(i);
                }
            }
        }
    ));
}

public static void BenchmarkMapSwapMostlyMisses(ж<Δtesting.B> b) {
    UntypedInt hits = 1;
    UntypedInt misses = 1023;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapSwapMostlyMisses.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            for (nint i = 0; i < hits; i++) {
                m.LoadOrStore(i, i);
            }
            // Prime the map to get it into a steady state.
            for (nint i = 0; i < (nint)(hits * 2); i++) {
                m.Load(i % (nint)hits);
            }
        },

        perG: [GoFunc("BenchmarkMapSwapMostlyMisses.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                if (i % (nint)(hits + misses) < hits) {
                    nint v = i % (nint)(hits + misses);
                    m.Swap(v, v);
                } else {
                    m.Swap(i, i);
                    m.Delete(i);
                }
            }
        }
    ));
}

public static void BenchmarkMapCompareAndSwapCollision(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapCompareAndSwapCollision.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            m.LoadOrStore((nint)0, (nint)0);
        },

        perG: [GoFunc("BenchmarkMapCompareAndSwapCollision.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            while (pb.Next()) {
                if (m.CompareAndSwap((nint)0, (nint)0, (nint)42)) {
                    m.CompareAndSwap((nint)0, (nint)42, (nint)0);
                }
            }
        }
    ));
}

public static void BenchmarkMapCompareAndSwapNoExistingKey(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        perG: [GoFunc("BenchmarkMapCompareAndSwapNoExistingKey.func1")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                if (m.CompareAndSwap(i, (nint)0, (nint)0)) {
                    m.Delete(i);
                }
            }
        }
    ));
}

public static void BenchmarkMapCompareAndSwapValueNotEqual(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapCompareAndSwapValueNotEqual.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            m.Store((nint)0, (nint)0);
        },

        perG: [GoFunc("BenchmarkMapCompareAndSwapValueNotEqual.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                m.CompareAndSwap((nint)0, (nint)1, (nint)2);
            }
        }
    ));
}

public static void BenchmarkMapCompareAndSwapMostlyHits(ж<Δtesting.B> b) {
    UntypedInt hits = 1023;
    UntypedInt misses = 1;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapCompareAndSwapMostlyHits.func1")] (ж<Δtesting.B> bΔ1, mapInterface m) => {
            var (_, ok) = m._<ж<DeepCopyMap>>(ᐧ); if (ok) {
                bΔ1.Skip(deepCopyMapHasQuadraticˢ);
            }

            for (nint i = 0; i < hits; i++) {
                m.LoadOrStore(i, i);
            }
            // Prime the map to get it into a steady state.
            for (nint i = 0; i < (nint)(hits * 2); i++) {
                m.Load(i % (nint)hits);
            }
        },

        perG: [GoFunc("BenchmarkMapCompareAndSwapMostlyHits.func2")] (ж<Δtesting.B> bΔ2, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                nint v = i;
                if (i % (nint)(hits + misses) < hits) {
                    v = i % (nint)(hits + misses);
                }
                m.CompareAndSwap(v, v, v);
            }
        }
    ));
}

public static void BenchmarkMapCompareAndSwapMostlyMisses(ж<Δtesting.B> b) {
    UntypedInt hits = 1;
    UntypedInt misses = 1023;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapCompareAndSwapMostlyMisses.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            for (nint i = 0; i < hits; i++) {
                m.LoadOrStore(i, i);
            }
            // Prime the map to get it into a steady state.
            for (nint i = 0; i < (nint)(hits * 2); i++) {
                m.Load(i % (nint)hits);
            }
        },

        perG: [GoFunc("BenchmarkMapCompareAndSwapMostlyMisses.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                nint v = i;
                if (i % (nint)(hits + misses) < hits) {
                    v = i % (nint)(hits + misses);
                }
                m.CompareAndSwap(v, v, v);
            }
        }
    ));
}

public static void BenchmarkMapCompareAndDeleteCollision(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapCompareAndDeleteCollision.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            m.LoadOrStore((nint)0, (nint)0);
        },

        perG: [GoFunc("BenchmarkMapCompareAndDeleteCollision.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                if (m.CompareAndDelete((nint)0, (nint)0)) {
                    m.Store((nint)0, (nint)0);
                }
            }
        }
    ));
}

public static void BenchmarkMapCompareAndDeleteMostlyHits(ж<Δtesting.B> b) {
    UntypedInt hits = 1023;
    UntypedInt misses = 1;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapCompareAndDeleteMostlyHits.func1")] (ж<Δtesting.B> bΔ1, mapInterface m) => {
            var (_, ok) = m._<ж<DeepCopyMap>>(ᐧ); if (ok) {
                bΔ1.Skip(deepCopyMapHasQuadraticˢ);
            }

            for (nint i = 0; i < hits; i++) {
                m.LoadOrStore(i, i);
            }
            // Prime the map to get it into a steady state.
            for (nint i = 0; i < (nint)(hits * 2); i++) {
                m.Load(i % (nint)hits);
            }
        },

        perG: [GoFunc("BenchmarkMapCompareAndDeleteMostlyHits.func2")] (ж<Δtesting.B> bΔ2, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                nint v = i;
                if (i % (nint)(hits + misses) < hits) {
                    v = i % (nint)(hits + misses);
                }
                if (m.CompareAndDelete(v, v)) {
                    m.Store(v, v);
                }
            }
        }
    ));
}

public static void BenchmarkMapCompareAndDeleteMostlyMisses(ж<Δtesting.B> b) {
    UntypedInt hits = 1;
    UntypedInt misses = 1023;

    benchMap(b, new bench(
        setup: [GoFunc("BenchmarkMapCompareAndDeleteMostlyMisses.func1")] (ж<Δtesting.B> _, mapInterface m) => {
            for (nint i = 0; i < hits; i++) {
                m.LoadOrStore(i, i);
            }
            // Prime the map to get it into a steady state.
            for (nint i = 0; i < (nint)(hits * 2); i++) {
                m.Load(i % (nint)hits);
            }
        },

        perG: [GoFunc("BenchmarkMapCompareAndDeleteMostlyMisses.func2")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                nint v = i;
                if (i % (nint)(hits + misses) < hits) {
                    v = i % (nint)(hits + misses);
                }
                if (m.CompareAndDelete(v, v)) {
                    m.Store(v, v);
                }
            }
        }
    ));
}

public static void BenchmarkMapClear(ж<Δtesting.B> b) {
    benchMap(b, new bench(
        perG: [GoFunc("BenchmarkMapClear.func1")] (ж<Δtesting.B> bΔ1, ж<Δtesting.PB> pb, nint i, mapInterface m) => {
            for (; pb.Next(); i++) {
                nint k = i % 256;
                nint v = i % 256;
                m.Clear();
                m.Store(k, v);
            }
        }
    ));
}

} // end sync_test_package
