// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal;

using fmt = fmt_package;
using isync = go.@internal.sync_package;
using math = math_package;
using Δruntime = runtime_package;
using strconv = go.strconv_package;
using sync = go.sync_package;
using testing = testing_package;
using weak = weak_package;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using go;
using go.@internal;
using static go.@internal.sync_internal_test_package;

partial class sync_test_package {

public static void TestHashTrieMap(ж<testing.T> t) {
    testHashTrieMap(t, [GoFunc("TestHashTrieMap.func1")] () => {
        ref var m = ref heap(new isync.HashTrieMap<@string, nint>(), out var Ꮡm);
        return Ꮡm;
    });
}

public static void TestHashTrieMapBadHash(ж<testing.T> t) {
    testHashTrieMap(t, [GoFunc("TestHashTrieMapBadHash.func1")] () => sync_internal_test_package.NewBadHashTrieMap<@string, nint>());
}

public static void TestHashTrieMapTruncHash(ж<testing.T> t) {
    testHashTrieMap(t, [GoFunc("TestHashTrieMapTruncHash.func1")] () => {
        // Stub out the good hash function with a different terrible one
        // (truncated hash). Everything should still work as expected.
        // This is useful to test independently to catch issues with
        // near collisions, where only the last few bits of the hash differ.
        return sync_internal_test_package.NewTruncHashTrieMap<@string, nint>();
    });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string loadEmptyˢ => ref loadEmptyˢᵇ;
private static readonly @string loadEmptyˢᵇ = "LoadEmpty"u8;
internal static ref readonly @string loadOrStoreˢ => ref loadOrStoreˢᵇ;
private static readonly @string loadOrStoreˢᵇ = "LoadOrStore"u8;
internal static ref readonly @string allˢ => ref allˢᵇ;
private static readonly @string allˢᵇ = "All"u8;
internal static ref readonly @string clearˢ => ref clearˢᵇ;
private static readonly @string clearˢᵇ = "Clear"u8;
internal static ref readonly @string simpleˢ => ref simpleˢᵇ;
private static readonly @string simpleˢᵇ = "Simple"u8;
internal static ref readonly @string concurrentˢ => ref concurrentˢᵇ;
private static readonly @string concurrentˢᵇ = "Concurrent"u8;
internal static ref readonly @string compareAndDeleteˢ => ref compareAndDeleteˢᵇ;
private static readonly @string compareAndDeleteˢᵇ = "CompareAndDelete"u8;
internal static ref readonly @string oneˢ => ref oneˢᵇ;
private static readonly @string oneˢᵇ = "One"u8;
internal static ref readonly @string multipleˢ => ref multipleˢᵇ;
private static readonly @string multipleˢᵇ = "Multiple"u8;
internal static ref readonly @string iterateˢ => ref iterateˢᵇ;
private static readonly @string iterateˢᵇ = "Iterate"u8;
internal static ref readonly @string concurrentUnsharedKeysˢ => ref concurrentUnsharedKeysˢᵇ;
private static readonly @string concurrentUnsharedKeysˢᵇ = "ConcurrentUnsharedKeys"u8;
internal static ref readonly @string concurrentSharedKeysˢ => ref concurrentSharedKeysˢᵇ;
private static readonly @string concurrentSharedKeysˢᵇ = "ConcurrentSharedKeys"u8;
internal static ref readonly @string compareAndSwapˢ => ref compareAndSwapˢᵇ;
private static readonly @string compareAndSwapˢᵇ = "CompareAndSwap"u8;
internal static ref readonly @string swapˢ => ref swapˢᵇ;
private static readonly @string swapˢᵇ = "Swap"u8;
internal static ref readonly @string loadAndDeleteˢ => ref loadAndDeleteˢᵇ;
private static readonly @string loadAndDeleteˢᵇ = "LoadAndDelete"u8;

internal static void testHashTrieMap(ж<testing.T> t, Func<ж<isync.HashTrieMap<@string, nint>>> newMap) {
    t.Run(loadEmptyˢ, [GoFunc("testHashTrieMap.func1")] (ж<testing.T> tΔ1) => {
        var m = newMap();

        foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
            var evalᴛ1 = expectMissing(tΔ1, s, (nint)0);
            var (ᴛ1, ᴛ2) = m.Load(s);
            evalᴛ1(ᴛ1, ᴛ2);
        }
    });
    t.Run(loadOrStoreˢ, [GoFunc("testHashTrieMap.func2")] (ж<testing.T> tΔ2) => {
        var m = newMap();

        foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
            var evalᴛ2 = expectMissing(tΔ2, s, (nint)0);
            var (ᴛ3, ᴛ4) = m.Load(s);
            evalᴛ2(ᴛ3, ᴛ4);
            var evalᴛ3 = expectStored(tΔ2, s, i);
            var (ᴛ5, ᴛ6) = m.LoadOrStore(s, i);
            evalᴛ3(ᴛ5, ᴛ6);
            var evalᴛ4 = expectPresent(tΔ2, s, i);
            var (ᴛ7, ᴛ8) = m.Load(s);
            evalᴛ4(ᴛ7, ᴛ8);
            var evalᴛ5 = expectLoaded(tΔ2, s, i);
            var (ᴛ9, ᴛ10) = m.LoadOrStore(s, 0);
            evalᴛ5(ᴛ9, ᴛ10);
        }
        foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
            var evalᴛ6 = expectPresent(tΔ2, s, i);
            var (ᴛ11, ᴛ12) = m.Load(s);
            evalᴛ6(ᴛ11, ᴛ12);
            var evalᴛ7 = expectLoaded(tΔ2, s, i);
            var (ᴛ13, ᴛ14) = m.LoadOrStore(s, 0);
            evalᴛ7(ᴛ13, ᴛ14);
        }
    });
    t.Run(allˢ, [GoFunc("testHashTrieMap.func3")] (ж<testing.T> tΔ3) => {
        var m = newMap();

        testAll(tΔ3, m, testDataMap(testData[..]), [GoFunc("testHashTrieMap.func3.1")] (@string _Δp0, nint _Δp1) => true);
    });
    t.Run(clearˢ, [GoFunc("testHashTrieMap.func4")] (ж<testing.T> tΔ4) => {
        tΔ4.Run(simpleˢ, [GoFunc("testHashTrieMap.func4.1")] (ж<testing.T> tΔ5) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ8 = expectMissing(tΔ5, s, (nint)0);
                var (ᴛ15, ᴛ16) = m.Load(s);
                evalᴛ8(ᴛ15, ᴛ16);
                var evalᴛ9 = expectStored(tΔ5, s, i);
                var (ᴛ17, ᴛ18) = m.LoadOrStore(s, i);
                evalᴛ9(ᴛ17, ᴛ18);
                var evalᴛ10 = expectPresent(tΔ5, s, i);
                var (ᴛ19, ᴛ20) = m.Load(s);
                evalᴛ10(ᴛ19, ᴛ20);
                var evalᴛ11 = expectLoaded(tΔ5, s, i);
                var (ᴛ21, ᴛ22) = m.LoadOrStore(s, 0);
                evalᴛ11(ᴛ21, ᴛ22);
            }
            m.Clear();
            foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ12 = expectMissing(tΔ5, s, (nint)0);
                var (ᴛ23, ᴛ24) = m.Load(s);
                evalᴛ12(ᴛ23, ᴛ24);
            }
        });
        tΔ4.Run(concurrentˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func4.2")] (ж<testing.T> tΔ6) => {
            var m = newMap();

            // Load up the map.
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ13 = expectMissing(tΔ6, s, (nint)0);
                var (ᴛ25, ᴛ26) = m.Load(s);
                evalᴛ13(ᴛ25, ᴛ26);
                var evalᴛ14 = expectStored(tΔ6, s, i);
                var (ᴛ27, ᴛ28) = m.LoadOrStore(s, i);
                evalᴛ14(ᴛ27, ᴛ28);
            }
            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ1 = m;
                goǃ([GoFunc("testHashTrieMap.func4.2.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        // Try a couple things to interfere with the clear.
                        expectNotDeleted<@string, nint>(tΔ6, s, math.MaxInt)(mʗ1.CompareAndDelete(s, math.MaxInt));
                        mʗ1.CompareAndSwap(s, i, i + 1); // May succeed or fail; we don't care.
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }

            // Concurrently clear the map.
            Δruntime.Gosched();
            m.Clear();

            // Wait for workers to finish.
            Ꮡwg.Wait();

            // It should all be empty now.
            foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ15 = expectMissing(tΔ6, s, (nint)0);
                var (ᴛ29, ᴛ30) = m.Load(s);
                evalᴛ15(ᴛ29, ᴛ30);
            }
        });
    });
    t.Run(compareAndDeleteˢ, [GoFunc("testHashTrieMap.func5")] (ж<testing.T> tΔ7) => {
        tΔ7.Run(allˢ, [GoFunc("testHashTrieMap.func5.1")] (ж<testing.T> tΔ8) => {
            var m = newMap();

            foreach (var _ᴛ1 in range(3)) {
                foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                    var evalᴛ16 = expectMissing(tΔ8, s, (nint)0);
                    var (ᴛ31, ᴛ32) = m.Load(s);
                    evalᴛ16(ᴛ31, ᴛ32);
                    var evalᴛ17 = expectStored(tΔ8, s, i);
                    var (ᴛ33, ᴛ34) = m.LoadOrStore(s, i);
                    evalᴛ17(ᴛ33, ᴛ34);
                    var evalᴛ18 = expectPresent(tΔ8, s, i);
                    var (ᴛ35, ᴛ36) = m.Load(s);
                    evalᴛ18(ᴛ35, ᴛ36);
                    var evalᴛ19 = expectLoaded(tΔ8, s, i);
                    var (ᴛ37, ᴛ38) = m.LoadOrStore(s, 0);
                    evalᴛ19(ᴛ37, ᴛ38);
                }
                foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                    var evalᴛ20 = expectPresent(tΔ8, s, i);
                    var (ᴛ39, ᴛ40) = m.Load(s);
                    evalᴛ20(ᴛ39, ᴛ40);
                    expectNotDeleted<@string, nint>(tΔ8, s, math.MaxInt)(m.CompareAndDelete(s, math.MaxInt));
                    expectDeleted(tΔ8, s, i)(m.CompareAndDelete(s, i));
                    expectNotDeleted(tΔ8, s, i)(m.CompareAndDelete(s, i));
                    var evalᴛ21 = expectMissing(tΔ8, s, (nint)0);
                    var (ᴛ41, ᴛ42) = m.Load(s);
                    evalᴛ21(ᴛ41, ᴛ42);
                }
                foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                    var evalᴛ22 = expectMissing(tΔ8, s, (nint)0);
                    var (ᴛ43, ᴛ44) = m.Load(s);
                    evalᴛ22(ᴛ43, ᴛ44);
                }
            }
        });
        tΔ7.Run(oneˢ, [GoFunc("testHashTrieMap.func5.2")] (ж<testing.T> tΔ9) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ23 = expectMissing(tΔ9, s, (nint)0);
                var (ᴛ45, ᴛ46) = m.Load(s);
                evalᴛ23(ᴛ45, ᴛ46);
                var evalᴛ24 = expectStored(tΔ9, s, i);
                var (ᴛ47, ᴛ48) = m.LoadOrStore(s, i);
                evalᴛ24(ᴛ47, ᴛ48);
                var evalᴛ25 = expectPresent(tΔ9, s, i);
                var (ᴛ49, ᴛ50) = m.Load(s);
                evalᴛ25(ᴛ49, ᴛ50);
                var evalᴛ26 = expectLoaded(tΔ9, s, i);
                var (ᴛ51, ᴛ52) = m.LoadOrStore(s, 0);
                evalᴛ26(ᴛ51, ᴛ52);
            }
            expectNotDeleted<@string, nint>(tΔ9, testData[15], math.MaxInt)(m.CompareAndDelete(testData[15], math.MaxInt));
            expectDeleted<@string, nint>(tΔ9, testData[15], 15)(m.CompareAndDelete(testData[15], 15));
            expectNotDeleted<@string, nint>(tΔ9, testData[15], 15)(m.CompareAndDelete(testData[15], 15));
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                if (i == 15) {
                    var evalᴛ27 = expectMissing(tΔ9, s, (nint)0);
                    var (ᴛ53, ᴛ54) = m.Load(s);
                    evalᴛ27(ᴛ53, ᴛ54);
                } else {
                    var evalᴛ28 = expectPresent(tΔ9, s, i);
                    var (ᴛ55, ᴛ56) = m.Load(s);
                    evalᴛ28(ᴛ55, ᴛ56);
                }
            }
        });
        tΔ7.Run(multipleˢ, [GoFunc("testHashTrieMap.func5.3")] (ж<testing.T> tΔ10) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ29 = expectMissing(tΔ10, s, (nint)0);
                var (ᴛ57, ᴛ58) = m.Load(s);
                evalᴛ29(ᴛ57, ᴛ58);
                var evalᴛ30 = expectStored(tΔ10, s, i);
                var (ᴛ59, ᴛ60) = m.LoadOrStore(s, i);
                evalᴛ30(ᴛ59, ᴛ60);
                var evalᴛ31 = expectPresent(tΔ10, s, i);
                var (ᴛ61, ᴛ62) = m.Load(s);
                evalᴛ31(ᴛ61, ᴛ62);
                var evalᴛ32 = expectLoaded(tΔ10, s, i);
                var (ᴛ63, ᴛ64) = m.LoadOrStore(s, 0);
                evalᴛ32(ᴛ63, ᴛ64);
            }
            foreach (var (_, i) in range(slice<nint>([1, 105, 6, 85]))) {
                expectNotDeleted<@string, nint>(tΔ10, testData[i], math.MaxInt)(m.CompareAndDelete(testData[i], math.MaxInt));
                expectDeleted(tΔ10, testData[i], i)(m.CompareAndDelete(testData[i], i));
                expectNotDeleted(tΔ10, testData[i], i)(m.CompareAndDelete(testData[i], i));
            }
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                if (i == 1 || i == 105 || i == 6 || i == 85) {
                    var evalᴛ33 = expectMissing(tΔ10, s, (nint)0);
                    var (ᴛ65, ᴛ66) = m.Load(s);
                    evalᴛ33(ᴛ65, ᴛ66);
                } else {
                    var evalᴛ34 = expectPresent(tΔ10, s, i);
                    var (ᴛ67, ᴛ68) = m.Load(s);
                    evalᴛ34(ᴛ67, ᴛ68);
                }
            }
        });
        tΔ7.Run(iterateˢ, [GoFunc("testHashTrieMap.func5.4")] (ж<testing.T> tΔ11) => {
            var m = newMap();

            var evalᴛ35 = testData[..];
            var evalᴛ36 = testDataMap(evalᴛ35);
            var mʗ2 = m;
            testAll(tΔ11, m, evalᴛ36, [GoFunc("testHashTrieMap.func5.4.1")] (@string s, nint i) => {
                expectDeleted(tΔ11, s, i)(mʗ2.CompareAndDelete(s, i));
                return true;
            });
            foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ37 = expectMissing(tΔ11, s, (nint)0);
                var (ᴛ69, ᴛ70) = m.Load(s);
                evalᴛ37(ᴛ69, ᴛ70);
            }
        });
        tΔ7.Run(concurrentUnsharedKeysˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func5.5")] (ж<testing.T> tΔ12) => {
            var m = newMap();

            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ3 = m;
                goǃ([GoFunc("testHashTrieMap.func5.5.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    [GoFunc("testHashTrieMap.func5.5.1.1")] @string makeKey(@string s) => s + "-"u8 + strconv.Itoa(id);
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ38 = expectMissing(tΔ12, key, (nint)0);
                        var (ᴛ71, ᴛ72) = mʗ3.Load(key);
                        evalᴛ38(ᴛ71, ᴛ72);
                        var evalᴛ39 = expectStored(tΔ12, key, id);
                        var (ᴛ73, ᴛ74) = mʗ3.LoadOrStore(key, id);
                        evalᴛ39(ᴛ73, ᴛ74);
                        var evalᴛ40 = expectPresent(tΔ12, key, id);
                        var (ᴛ75, ᴛ76) = mʗ3.Load(key);
                        evalᴛ40(ᴛ75, ᴛ76);
                        var evalᴛ41 = expectLoaded(tΔ12, key, id);
                        var (ᴛ77, ᴛ78) = mʗ3.LoadOrStore(key, 0);
                        evalᴛ41(ᴛ77, ᴛ78);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ42 = expectPresent(tΔ12, key, id);
                        var (ᴛ79, ᴛ80) = mʗ3.Load(key);
                        evalᴛ42(ᴛ79, ᴛ80);
                        expectDeleted(tΔ12, key, id)(mʗ3.CompareAndDelete(key, id));
                        var evalᴛ43 = expectMissing(tΔ12, key, (nint)0);
                        var (ᴛ81, ᴛ82) = mʗ3.Load(key);
                        evalᴛ43(ᴛ81, ᴛ82);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ44 = expectMissing(tΔ12, key, (nint)0);
                        var (ᴛ83, ᴛ84) = mʗ3.Load(key);
                        evalᴛ44(ᴛ83, ᴛ84);
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }
            Ꮡwg.Wait();
        });
        tΔ7.Run(concurrentSharedKeysˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func5.6")] (ж<testing.T> tΔ13) => {
            var m = newMap();

            // Load up the map.
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ45 = expectMissing(tΔ13, s, (nint)0);
                var (ᴛ85, ᴛ86) = m.Load(s);
                evalᴛ45(ᴛ85, ᴛ86);
                var evalᴛ46 = expectStored(tΔ13, s, i);
                var (ᴛ87, ᴛ88) = m.LoadOrStore(s, i);
                evalᴛ46(ᴛ87, ᴛ88);
            }
            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ4 = m;
                goǃ([GoFunc("testHashTrieMap.func5.6.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    foreach (var (iΔ1, s) in range(testData.ΔRangeSnapshot())) {
                        expectNotDeleted<@string, nint>(tΔ13, s, math.MaxInt)(mʗ4.CompareAndDelete(s, math.MaxInt));
                        mʗ4.CompareAndDelete(s, iΔ1);
                        var evalᴛ47 = expectMissing(tΔ13, s, (nint)0);
                        var (ᴛ89, ᴛ90) = mʗ4.Load(s);
                        evalᴛ47(ᴛ89, ᴛ90);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        var evalᴛ48 = expectMissing(tΔ13, s, (nint)0);
                        var (ᴛ91, ᴛ92) = mʗ4.Load(s);
                        evalᴛ48(ᴛ91, ᴛ92);
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }
            Ꮡwg.Wait();
        });
    });
    t.Run(compareAndSwapˢ, [GoFunc("testHashTrieMap.func6")] (ж<testing.T> tΔ14) => {
        tΔ14.Run(allˢ, [GoFunc("testHashTrieMap.func6.1")] (ж<testing.T> tΔ15) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ49 = expectMissing(tΔ15, s, (nint)0);
                var (ᴛ93, ᴛ94) = m.Load(s);
                evalᴛ49(ᴛ93, ᴛ94);
                var evalᴛ50 = expectStored(tΔ15, s, i);
                var (ᴛ95, ᴛ96) = m.LoadOrStore(s, i);
                evalᴛ50(ᴛ95, ᴛ96);
                var evalᴛ51 = expectPresent(tΔ15, s, i);
                var (ᴛ97, ᴛ98) = m.Load(s);
                evalᴛ51(ᴛ97, ᴛ98);
                var evalᴛ52 = expectLoaded(tΔ15, s, i);
                var (ᴛ99, ᴛ100) = m.LoadOrStore(s, 0);
                evalᴛ52(ᴛ99, ᴛ100);
            }
            foreach (var j in range(3)) {
                foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                    var evalᴛ53 = expectPresent(tΔ15, s, i + j);
                    var (ᴛ101, ᴛ102) = m.Load(s);
                    evalᴛ53(ᴛ101, ᴛ102);
                    expectNotSwapped<@string, nint>(tΔ15, s, math.MaxInt, i + j + 1)(m.CompareAndSwap(s, math.MaxInt, i + j + 1));
                    expectSwapped(tΔ15, s, i, i + j + 1)(m.CompareAndSwap(s, i + j, i + j + 1));
                    expectNotSwapped(tΔ15, s, i + j, i + j + 1)(m.CompareAndSwap(s, i + j, i + j + 1));
                    var evalᴛ54 = expectPresent(tΔ15, s, i + j + 1);
                    var (ᴛ103, ᴛ104) = m.Load(s);
                    evalᴛ54(ᴛ103, ᴛ104);
                }
            }
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ55 = expectPresent(tΔ15, s, i + 3);
                var (ᴛ105, ᴛ106) = m.Load(s);
                evalᴛ55(ᴛ105, ᴛ106);
            }
        });
        tΔ14.Run(oneˢ, [GoFunc("testHashTrieMap.func6.2")] (ж<testing.T> tΔ16) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ56 = expectMissing(tΔ16, s, (nint)0);
                var (ᴛ107, ᴛ108) = m.Load(s);
                evalᴛ56(ᴛ107, ᴛ108);
                var evalᴛ57 = expectStored(tΔ16, s, i);
                var (ᴛ109, ᴛ110) = m.LoadOrStore(s, i);
                evalᴛ57(ᴛ109, ᴛ110);
                var evalᴛ58 = expectPresent(tΔ16, s, i);
                var (ᴛ111, ᴛ112) = m.Load(s);
                evalᴛ58(ᴛ111, ᴛ112);
                var evalᴛ59 = expectLoaded(tΔ16, s, i);
                var (ᴛ113, ᴛ114) = m.LoadOrStore(s, 0);
                evalᴛ59(ᴛ113, ᴛ114);
            }
            expectNotSwapped<@string, nint>(tΔ16, testData[15], math.MaxInt, 16)(m.CompareAndSwap(testData[15], math.MaxInt, 16));
            expectSwapped<@string, nint>(tΔ16, testData[15], 15, 16)(m.CompareAndSwap(testData[15], 15, 16));
            expectNotSwapped<@string, nint>(tΔ16, testData[15], 15, 16)(m.CompareAndSwap(testData[15], 15, 16));
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                if (i == 15) {
                    var evalᴛ60 = expectPresent(tΔ16, s, (nint)16);
                    var (ᴛ115, ᴛ116) = m.Load(s);
                    evalᴛ60(ᴛ115, ᴛ116);
                } else {
                    var evalᴛ61 = expectPresent(tΔ16, s, i);
                    var (ᴛ117, ᴛ118) = m.Load(s);
                    evalᴛ61(ᴛ117, ᴛ118);
                }
            }
        });
        tΔ14.Run(multipleˢ, [GoFunc("testHashTrieMap.func6.3")] (ж<testing.T> tΔ17) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ62 = expectMissing(tΔ17, s, (nint)0);
                var (ᴛ119, ᴛ120) = m.Load(s);
                evalᴛ62(ᴛ119, ᴛ120);
                var evalᴛ63 = expectStored(tΔ17, s, i);
                var (ᴛ121, ᴛ122) = m.LoadOrStore(s, i);
                evalᴛ63(ᴛ121, ᴛ122);
                var evalᴛ64 = expectPresent(tΔ17, s, i);
                var (ᴛ123, ᴛ124) = m.Load(s);
                evalᴛ64(ᴛ123, ᴛ124);
                var evalᴛ65 = expectLoaded(tΔ17, s, i);
                var (ᴛ125, ᴛ126) = m.LoadOrStore(s, 0);
                evalᴛ65(ᴛ125, ᴛ126);
            }
            foreach (var (_, i) in range(slice<nint>([1, 105, 6, 85]))) {
                expectNotSwapped<@string, nint>(tΔ17, testData[i], math.MaxInt, i + 1)(m.CompareAndSwap(testData[i], math.MaxInt, i + 1));
                expectSwapped(tΔ17, testData[i], i, i + 1)(m.CompareAndSwap(testData[i], i, i + 1));
                expectNotSwapped(tΔ17, testData[i], i, i + 1)(m.CompareAndSwap(testData[i], i, i + 1));
            }
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                if (i == 1 || i == 105 || i == 6 || i == 85) {
                    var evalᴛ66 = expectPresent(tΔ17, s, i + 1);
                    var (ᴛ127, ᴛ128) = m.Load(s);
                    evalᴛ66(ᴛ127, ᴛ128);
                } else {
                    var evalᴛ67 = expectPresent(tΔ17, s, i);
                    var (ᴛ129, ᴛ130) = m.Load(s);
                    evalᴛ67(ᴛ129, ᴛ130);
                }
            }
        });

        tΔ14.Run(concurrentUnsharedKeysˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func6.4")] (ж<testing.T> tΔ18) => {
            var m = newMap();

            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ5 = m;
                goǃ([GoFunc("testHashTrieMap.func6.4.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    [GoFunc("testHashTrieMap.func6.4.1.1")] @string makeKey(@string s) => s + "-"u8 + strconv.Itoa(id);
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ68 = expectMissing(tΔ18, key, (nint)0);
                        var (ᴛ131, ᴛ132) = mʗ5.Load(key);
                        evalᴛ68(ᴛ131, ᴛ132);
                        var evalᴛ69 = expectStored(tΔ18, key, id);
                        var (ᴛ133, ᴛ134) = mʗ5.LoadOrStore(key, id);
                        evalᴛ69(ᴛ133, ᴛ134);
                        var evalᴛ70 = expectPresent(tΔ18, key, id);
                        var (ᴛ135, ᴛ136) = mʗ5.Load(key);
                        evalᴛ70(ᴛ135, ᴛ136);
                        var evalᴛ71 = expectLoaded(tΔ18, key, id);
                        var (ᴛ137, ᴛ138) = mʗ5.LoadOrStore(key, 0);
                        evalᴛ71(ᴛ137, ᴛ138);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ72 = expectPresent(tΔ18, key, id);
                        var (ᴛ139, ᴛ140) = mʗ5.Load(key);
                        evalᴛ72(ᴛ139, ᴛ140);
                        expectSwapped(tΔ18, key, id, id + 1)(mʗ5.CompareAndSwap(key, id, id + 1));
                        var evalᴛ73 = expectPresent(tΔ18, key, id + 1);
                        var (ᴛ141, ᴛ142) = mʗ5.Load(key);
                        evalᴛ73(ᴛ141, ᴛ142);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ74 = expectPresent(tΔ18, key, id + 1);
                        var (ᴛ143, ᴛ144) = mʗ5.Load(key);
                        evalᴛ74(ᴛ143, ᴛ144);
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }
            Ꮡwg.Wait();
        });
        tΔ14.Run("ConcurrentUnsharedKeysWithDelete", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func6.5")] (ж<testing.T> tΔ19) => {
            var m = newMap();

            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ6 = m;
                goǃ([GoFunc("testHashTrieMap.func6.5.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    [GoFunc("testHashTrieMap.func6.5.1.1")] @string makeKey(@string s) => s + "-"u8 + strconv.Itoa(id);
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ75 = expectMissing(tΔ19, key, (nint)0);
                        var (ᴛ145, ᴛ146) = mʗ6.Load(key);
                        evalᴛ75(ᴛ145, ᴛ146);
                        var evalᴛ76 = expectStored(tΔ19, key, id);
                        var (ᴛ147, ᴛ148) = mʗ6.LoadOrStore(key, id);
                        evalᴛ76(ᴛ147, ᴛ148);
                        var evalᴛ77 = expectPresent(tΔ19, key, id);
                        var (ᴛ149, ᴛ150) = mʗ6.Load(key);
                        evalᴛ77(ᴛ149, ᴛ150);
                        var evalᴛ78 = expectLoaded(tΔ19, key, id);
                        var (ᴛ151, ᴛ152) = mʗ6.LoadOrStore(key, 0);
                        evalᴛ78(ᴛ151, ᴛ152);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ79 = expectPresent(tΔ19, key, id);
                        var (ᴛ153, ᴛ154) = mʗ6.Load(key);
                        evalᴛ79(ᴛ153, ᴛ154);
                        expectSwapped(tΔ19, key, id, id + 1)(mʗ6.CompareAndSwap(key, id, id + 1));
                        var evalᴛ80 = expectPresent(tΔ19, key, id + 1);
                        var (ᴛ155, ᴛ156) = mʗ6.Load(key);
                        evalᴛ80(ᴛ155, ᴛ156);
                        expectDeleted(tΔ19, key, id + 1)(mʗ6.CompareAndDelete(key, id + 1));
                        expectNotSwapped(tΔ19, key, id + 1, id + 2)(mʗ6.CompareAndSwap(key, id + 1, id + 2));
                        expectNotDeleted(tΔ19, key, id + 1)(mʗ6.CompareAndDelete(key, id + 1));
                        var evalᴛ81 = expectMissing(tΔ19, key, (nint)0);
                        var (ᴛ157, ᴛ158) = mʗ6.Load(key);
                        evalᴛ81(ᴛ157, ᴛ158);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ82 = expectMissing(tΔ19, key, (nint)0);
                        var (ᴛ159, ᴛ160) = mʗ6.Load(key);
                        evalᴛ82(ᴛ159, ᴛ160);
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }
            Ꮡwg.Wait();
        });
        tΔ14.Run(concurrentSharedKeysˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func6.6")] (ж<testing.T> tΔ20) => {
            var m = newMap();

            // Load up the map.
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ83 = expectMissing(tΔ20, s, (nint)0);
                var (ᴛ161, ᴛ162) = m.Load(s);
                evalᴛ83(ᴛ161, ᴛ162);
                var evalᴛ84 = expectStored(tΔ20, s, i);
                var (ᴛ163, ᴛ164) = m.LoadOrStore(s, i);
                evalᴛ84(ᴛ163, ᴛ164);
            }
            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ7 = m;
                goǃ([GoFunc("testHashTrieMap.func6.6.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    foreach (var (iΔ1, s) in range(testData.ΔRangeSnapshot())) {
                        expectNotSwapped<@string, nint>(tΔ20, s, math.MaxInt, iΔ1 + 1)(mʗ7.CompareAndSwap(s, math.MaxInt, iΔ1 + 1));
                        mʗ7.CompareAndSwap(s, iΔ1, iΔ1 + 1);
                        var evalᴛ85 = expectPresent(tΔ20, s, iΔ1 + 1);
                        var (ᴛ165, ᴛ166) = mʗ7.Load(s);
                        evalᴛ85(ᴛ165, ᴛ166);
                    }
                    foreach (var (iΔ2, s) in range(testData.ΔRangeSnapshot())) {
                        var evalᴛ86 = expectPresent(tΔ20, s, iΔ2 + 1);
                        var (ᴛ167, ᴛ168) = mʗ7.Load(s);
                        evalᴛ86(ᴛ167, ᴛ168);
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }
            Ꮡwg.Wait();
        });
    });
    t.Run(swapˢ, [GoFunc("testHashTrieMap.func7")] (ж<testing.T> tΔ21) => {
        tΔ21.Run(allˢ, [GoFunc("testHashTrieMap.func7.1")] (ж<testing.T> tΔ22) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ87 = expectMissing(tΔ22, s, (nint)0);
                var (ᴛ169, ᴛ170) = m.Load(s);
                evalᴛ87(ᴛ169, ᴛ170);
                var evalᴛ88 = expectNotLoadedFromSwap(tΔ22, s, i);
                var (ᴛ171, ᴛ172) = m.Swap(s, i);
                evalᴛ88(ᴛ171, ᴛ172);
                var evalᴛ89 = expectPresent(tΔ22, s, i);
                var (ᴛ173, ᴛ174) = m.Load(s);
                evalᴛ89(ᴛ173, ᴛ174);
                var evalᴛ90 = expectLoadedFromSwap(tΔ22, s, i, i);
                var (ᴛ175, ᴛ176) = m.Swap(s, i);
                evalᴛ90(ᴛ175, ᴛ176);
            }
            foreach (var j in range(3)) {
                foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                    var evalᴛ91 = expectPresent(tΔ22, s, i + j);
                    var (ᴛ177, ᴛ178) = m.Load(s);
                    evalᴛ91(ᴛ177, ᴛ178);
                    var evalᴛ92 = expectLoadedFromSwap(tΔ22, s, i + j, i + j + 1);
                    var (ᴛ179, ᴛ180) = m.Swap(s, i + j + 1);
                    evalᴛ92(ᴛ179, ᴛ180);
                    var evalᴛ93 = expectPresent(tΔ22, s, i + j + 1);
                    var (ᴛ181, ᴛ182) = m.Load(s);
                    evalᴛ93(ᴛ181, ᴛ182);
                }
            }
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ94 = expectLoadedFromSwap(tΔ22, s, i + 3, i + 3);
                var (ᴛ183, ᴛ184) = m.Swap(s, i + 3);
                evalᴛ94(ᴛ183, ᴛ184);
            }
        });
        tΔ21.Run(oneˢ, [GoFunc("testHashTrieMap.func7.2")] (ж<testing.T> tΔ23) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ95 = expectMissing(tΔ23, s, (nint)0);
                var (ᴛ185, ᴛ186) = m.Load(s);
                evalᴛ95(ᴛ185, ᴛ186);
                var evalᴛ96 = expectNotLoadedFromSwap(tΔ23, s, i);
                var (ᴛ187, ᴛ188) = m.Swap(s, i);
                evalᴛ96(ᴛ187, ᴛ188);
                var evalᴛ97 = expectPresent(tΔ23, s, i);
                var (ᴛ189, ᴛ190) = m.Load(s);
                evalᴛ97(ᴛ189, ᴛ190);
                var evalᴛ98 = expectLoadedFromSwap(tΔ23, s, i, i);
                var (ᴛ191, ᴛ192) = m.Swap(s, i);
                evalᴛ98(ᴛ191, ᴛ192);
            }
            var evalᴛ99 = expectLoadedFromSwap(tΔ23, testData[15], (nint)15, (nint)16);
            var (ᴛ193, ᴛ194) = m.Swap(testData[15], 16);
            evalᴛ99(ᴛ193, ᴛ194);
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                if (i == 15) {
                    var evalᴛ100 = expectPresent(tΔ23, s, (nint)16);
                    var (ᴛ195, ᴛ196) = m.Load(s);
                    evalᴛ100(ᴛ195, ᴛ196);
                } else {
                    var evalᴛ101 = expectPresent(tΔ23, s, i);
                    var (ᴛ197, ᴛ198) = m.Load(s);
                    evalᴛ101(ᴛ197, ᴛ198);
                }
            }
        });
        tΔ21.Run(multipleˢ, [GoFunc("testHashTrieMap.func7.3")] (ж<testing.T> tΔ24) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ102 = expectMissing(tΔ24, s, (nint)0);
                var (ᴛ199, ᴛ200) = m.Load(s);
                evalᴛ102(ᴛ199, ᴛ200);
                var evalᴛ103 = expectNotLoadedFromSwap(tΔ24, s, i);
                var (ᴛ201, ᴛ202) = m.Swap(s, i);
                evalᴛ103(ᴛ201, ᴛ202);
                var evalᴛ104 = expectPresent(tΔ24, s, i);
                var (ᴛ203, ᴛ204) = m.Load(s);
                evalᴛ104(ᴛ203, ᴛ204);
                var evalᴛ105 = expectLoadedFromSwap(tΔ24, s, i, i);
                var (ᴛ205, ᴛ206) = m.Swap(s, i);
                evalᴛ105(ᴛ205, ᴛ206);
            }
            foreach (var (_, i) in range(slice<nint>([1, 105, 6, 85]))) {
                var evalᴛ106 = expectLoadedFromSwap(tΔ24, testData[i], i, i + 1);
                var (ᴛ207, ᴛ208) = m.Swap(testData[i], i + 1);
                evalᴛ106(ᴛ207, ᴛ208);
            }
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                if (i == 1 || i == 105 || i == 6 || i == 85) {
                    var evalᴛ107 = expectPresent(tΔ24, s, i + 1);
                    var (ᴛ209, ᴛ210) = m.Load(s);
                    evalᴛ107(ᴛ209, ᴛ210);
                } else {
                    var evalᴛ108 = expectPresent(tΔ24, s, i);
                    var (ᴛ211, ᴛ212) = m.Load(s);
                    evalᴛ108(ᴛ211, ᴛ212);
                }
            }
        });
        tΔ21.Run(concurrentUnsharedKeysˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func7.4")] (ж<testing.T> tΔ25) => {
            var m = newMap();

            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ8 = m;
                goǃ([GoFunc("testHashTrieMap.func7.4.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    [GoFunc("testHashTrieMap.func7.4.1.1")] @string makeKey(@string s) => s + "-"u8 + strconv.Itoa(id);
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ109 = expectMissing(tΔ25, key, (nint)0);
                        var (ᴛ213, ᴛ214) = mʗ8.Load(key);
                        evalᴛ109(ᴛ213, ᴛ214);
                        var evalᴛ110 = expectNotLoadedFromSwap(tΔ25, key, id);
                        var (ᴛ215, ᴛ216) = mʗ8.Swap(key, id);
                        evalᴛ110(ᴛ215, ᴛ216);
                        var evalᴛ111 = expectPresent(tΔ25, key, id);
                        var (ᴛ217, ᴛ218) = mʗ8.Load(key);
                        evalᴛ111(ᴛ217, ᴛ218);
                        var evalᴛ112 = expectLoadedFromSwap(tΔ25, key, id, id);
                        var (ᴛ219, ᴛ220) = mʗ8.Swap(key, id);
                        evalᴛ112(ᴛ219, ᴛ220);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ113 = expectPresent(tΔ25, key, id);
                        var (ᴛ221, ᴛ222) = mʗ8.Load(key);
                        evalᴛ113(ᴛ221, ᴛ222);
                        var evalᴛ114 = expectLoadedFromSwap(tΔ25, key, id, id + 1);
                        var (ᴛ223, ᴛ224) = mʗ8.Swap(key, id + 1);
                        evalᴛ114(ᴛ223, ᴛ224);
                        var evalᴛ115 = expectPresent(tΔ25, key, id + 1);
                        var (ᴛ225, ᴛ226) = mʗ8.Load(key);
                        evalᴛ115(ᴛ225, ᴛ226);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ116 = expectPresent(tΔ25, key, id + 1);
                        var (ᴛ227, ᴛ228) = mʗ8.Load(key);
                        evalᴛ116(ᴛ227, ᴛ228);
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }
            Ꮡwg.Wait();
        });
        tΔ21.Run("ConcurrentUnsharedKeysWithDelete", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func7.5")] (ж<testing.T> tΔ26) => {
            var m = newMap();

            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ9 = m;
                goǃ([GoFunc("testHashTrieMap.func7.5.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    [GoFunc("testHashTrieMap.func7.5.1.1")] @string makeKey(@string s) => s + "-"u8 + strconv.Itoa(id);
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ117 = expectMissing(tΔ26, key, (nint)0);
                        var (ᴛ229, ᴛ230) = mʗ9.Load(key);
                        evalᴛ117(ᴛ229, ᴛ230);
                        var evalᴛ118 = expectNotLoadedFromSwap(tΔ26, key, id);
                        var (ᴛ231, ᴛ232) = mʗ9.Swap(key, id);
                        evalᴛ118(ᴛ231, ᴛ232);
                        var evalᴛ119 = expectPresent(tΔ26, key, id);
                        var (ᴛ233, ᴛ234) = mʗ9.Load(key);
                        evalᴛ119(ᴛ233, ᴛ234);
                        var evalᴛ120 = expectLoadedFromSwap(tΔ26, key, id, id);
                        var (ᴛ235, ᴛ236) = mʗ9.Swap(key, id);
                        evalᴛ120(ᴛ235, ᴛ236);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ121 = expectPresent(tΔ26, key, id);
                        var (ᴛ237, ᴛ238) = mʗ9.Load(key);
                        evalᴛ121(ᴛ237, ᴛ238);
                        var evalᴛ122 = expectLoadedFromSwap(tΔ26, key, id, id + 1);
                        var (ᴛ239, ᴛ240) = mʗ9.Swap(key, id + 1);
                        evalᴛ122(ᴛ239, ᴛ240);
                        var evalᴛ123 = expectPresent(tΔ26, key, id + 1);
                        var (ᴛ241, ᴛ242) = mʗ9.Load(key);
                        evalᴛ123(ᴛ241, ᴛ242);
                        expectDeleted(tΔ26, key, id + 1)(mʗ9.CompareAndDelete(key, id + 1));
                        var evalᴛ124 = expectNotLoadedFromSwap(tΔ26, key, id + 2);
                        var (ᴛ243, ᴛ244) = mʗ9.Swap(key, id + 2);
                        evalᴛ124(ᴛ243, ᴛ244);
                        var evalᴛ125 = expectPresent(tΔ26, key, id + 2);
                        var (ᴛ245, ᴛ246) = mʗ9.Load(key);
                        evalᴛ125(ᴛ245, ᴛ246);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ126 = expectPresent(tΔ26, key, id + 2);
                        var (ᴛ247, ᴛ248) = mʗ9.Load(key);
                        evalᴛ126(ᴛ247, ᴛ248);
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }
            Ꮡwg.Wait();
        });
        tΔ21.Run(concurrentSharedKeysˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func7.6")] (ж<testing.T> tΔ27) => {
            var m = newMap();

            // Load up the map.
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ127 = expectMissing(tΔ27, s, (nint)0);
                var (ᴛ249, ᴛ250) = m.Load(s);
                evalᴛ127(ᴛ249, ᴛ250);
                var evalᴛ128 = expectStored(tΔ27, s, i);
                var (ᴛ251, ᴛ252) = m.LoadOrStore(s, i);
                evalᴛ128(ᴛ251, ᴛ252);
            }
            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ10 = m;
                goǃ([GoFunc("testHashTrieMap.func7.6.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    foreach (var (iΔ1, s) in range(testData.ΔRangeSnapshot())) {
                        mʗ10.Swap(s, iΔ1 + 1);
                        var evalᴛ129 = expectPresent(tΔ27, s, iΔ1 + 1);
                        var (ᴛ253, ᴛ254) = mʗ10.Load(s);
                        evalᴛ129(ᴛ253, ᴛ254);
                    }
                    foreach (var (iΔ2, s) in range(testData.ΔRangeSnapshot())) {
                        var evalᴛ130 = expectPresent(tΔ27, s, iΔ2 + 1);
                        var (ᴛ255, ᴛ256) = mʗ10.Load(s);
                        evalᴛ130(ᴛ255, ᴛ256);
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }
            Ꮡwg.Wait();
        });
    });
    t.Run(loadAndDeleteˢ, [GoFunc("testHashTrieMap.func8")] (ж<testing.T> tΔ28) => {
        tΔ28.Run(allˢ, [GoFunc("testHashTrieMap.func8.1")] (ж<testing.T> tΔ29) => {
            var m = newMap();

            foreach (var _ᴛ2 in range(3)) {
                foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                    var evalᴛ131 = expectMissing(tΔ29, s, (nint)0);
                    var (ᴛ257, ᴛ258) = m.Load(s);
                    evalᴛ131(ᴛ257, ᴛ258);
                    var evalᴛ132 = expectStored(tΔ29, s, i);
                    var (ᴛ259, ᴛ260) = m.LoadOrStore(s, i);
                    evalᴛ132(ᴛ259, ᴛ260);
                    var evalᴛ133 = expectPresent(tΔ29, s, i);
                    var (ᴛ261, ᴛ262) = m.Load(s);
                    evalᴛ133(ᴛ261, ᴛ262);
                    var evalᴛ134 = expectLoaded(tΔ29, s, i);
                    var (ᴛ263, ᴛ264) = m.LoadOrStore(s, 0);
                    evalᴛ134(ᴛ263, ᴛ264);
                }
                foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                    var evalᴛ135 = expectPresent(tΔ29, s, i);
                    var (ᴛ265, ᴛ266) = m.Load(s);
                    evalᴛ135(ᴛ265, ᴛ266);
                    var evalᴛ136 = expectLoadedFromDelete(tΔ29, s, i);
                    var (ᴛ267, ᴛ268) = m.LoadAndDelete(s);
                    evalᴛ136(ᴛ267, ᴛ268);
                    var evalᴛ137 = expectMissing(tΔ29, s, (nint)0);
                    var (ᴛ269, ᴛ270) = m.Load(s);
                    evalᴛ137(ᴛ269, ᴛ270);
                    var evalᴛ138 = expectNotLoadedFromDelete(tΔ29, s, (nint)0);
                    var (ᴛ271, ᴛ272) = m.LoadAndDelete(s);
                    evalᴛ138(ᴛ271, ᴛ272);
                }
                foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                    var evalᴛ139 = expectMissing(tΔ29, s, (nint)0);
                    var (ᴛ273, ᴛ274) = m.Load(s);
                    evalᴛ139(ᴛ273, ᴛ274);
                }
            }
        });
        tΔ28.Run(oneˢ, [GoFunc("testHashTrieMap.func8.2")] (ж<testing.T> tΔ30) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ140 = expectMissing(tΔ30, s, (nint)0);
                var (ᴛ275, ᴛ276) = m.Load(s);
                evalᴛ140(ᴛ275, ᴛ276);
                var evalᴛ141 = expectStored(tΔ30, s, i);
                var (ᴛ277, ᴛ278) = m.LoadOrStore(s, i);
                evalᴛ141(ᴛ277, ᴛ278);
                var evalᴛ142 = expectPresent(tΔ30, s, i);
                var (ᴛ279, ᴛ280) = m.Load(s);
                evalᴛ142(ᴛ279, ᴛ280);
                var evalᴛ143 = expectLoaded(tΔ30, s, i);
                var (ᴛ281, ᴛ282) = m.LoadOrStore(s, 0);
                evalᴛ143(ᴛ281, ᴛ282);
            }
            var evalᴛ144 = expectPresent(tΔ30, testData[15], (nint)15);
            var (ᴛ283, ᴛ284) = m.Load(testData[15]);
            evalᴛ144(ᴛ283, ᴛ284);
            var evalᴛ145 = expectLoadedFromDelete(tΔ30, testData[15], (nint)15);
            var (ᴛ285, ᴛ286) = m.LoadAndDelete(testData[15]);
            evalᴛ145(ᴛ285, ᴛ286);
            var evalᴛ146 = expectMissing(tΔ30, testData[15], (nint)0);
            var (ᴛ287, ᴛ288) = m.Load(testData[15]);
            evalᴛ146(ᴛ287, ᴛ288);
            var evalᴛ147 = expectNotLoadedFromDelete(tΔ30, testData[15], (nint)0);
            var (ᴛ289, ᴛ290) = m.LoadAndDelete(testData[15]);
            evalᴛ147(ᴛ289, ᴛ290);
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                if (i == 15) {
                    var evalᴛ148 = expectMissing(tΔ30, s, (nint)0);
                    var (ᴛ291, ᴛ292) = m.Load(s);
                    evalᴛ148(ᴛ291, ᴛ292);
                } else {
                    var evalᴛ149 = expectPresent(tΔ30, s, i);
                    var (ᴛ293, ᴛ294) = m.Load(s);
                    evalᴛ149(ᴛ293, ᴛ294);
                }
            }
        });
        tΔ28.Run(multipleˢ, [GoFunc("testHashTrieMap.func8.3")] (ж<testing.T> tΔ31) => {
            var m = newMap();

            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ150 = expectMissing(tΔ31, s, (nint)0);
                var (ᴛ295, ᴛ296) = m.Load(s);
                evalᴛ150(ᴛ295, ᴛ296);
                var evalᴛ151 = expectStored(tΔ31, s, i);
                var (ᴛ297, ᴛ298) = m.LoadOrStore(s, i);
                evalᴛ151(ᴛ297, ᴛ298);
                var evalᴛ152 = expectPresent(tΔ31, s, i);
                var (ᴛ299, ᴛ300) = m.Load(s);
                evalᴛ152(ᴛ299, ᴛ300);
                var evalᴛ153 = expectLoaded(tΔ31, s, i);
                var (ᴛ301, ᴛ302) = m.LoadOrStore(s, 0);
                evalᴛ153(ᴛ301, ᴛ302);
            }
            foreach (var (_, i) in range(slice<nint>([1, 105, 6, 85]))) {
                var evalᴛ154 = expectPresent(tΔ31, testData[i], i);
                var (ᴛ303, ᴛ304) = m.Load(testData[i]);
                evalᴛ154(ᴛ303, ᴛ304);
                var evalᴛ155 = expectLoadedFromDelete(tΔ31, testData[i], i);
                var (ᴛ305, ᴛ306) = m.LoadAndDelete(testData[i]);
                evalᴛ155(ᴛ305, ᴛ306);
                var evalᴛ156 = expectMissing(tΔ31, testData[i], (nint)0);
                var (ᴛ307, ᴛ308) = m.Load(testData[i]);
                evalᴛ156(ᴛ307, ᴛ308);
                var evalᴛ157 = expectNotLoadedFromDelete(tΔ31, testData[i], (nint)0);
                var (ᴛ309, ᴛ310) = m.LoadAndDelete(testData[i]);
                evalᴛ157(ᴛ309, ᴛ310);
            }
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                if (i == 1 || i == 105 || i == 6 || i == 85) {
                    var evalᴛ158 = expectMissing(tΔ31, s, (nint)0);
                    var (ᴛ311, ᴛ312) = m.Load(s);
                    evalᴛ158(ᴛ311, ᴛ312);
                } else {
                    var evalᴛ159 = expectPresent(tΔ31, s, i);
                    var (ᴛ313, ᴛ314) = m.Load(s);
                    evalᴛ159(ᴛ313, ᴛ314);
                }
            }
        });
        tΔ28.Run(iterateˢ, [GoFunc("testHashTrieMap.func8.4")] (ж<testing.T> tΔ32) => {
            var m = newMap();

            var evalᴛ160 = testData[..];
            var evalᴛ161 = testDataMap(evalᴛ160);
            var mʗ11 = m;
            testAll(tΔ32, m, evalᴛ161, [GoFunc("testHashTrieMap.func8.4.1")] (@string s, nint i) => {
                var evalᴛ162 = expectLoadedFromDelete(tΔ32, s, i);
                var (ᴛ315, ᴛ316) = mʗ11.LoadAndDelete(s);
                evalᴛ162(ᴛ315, ᴛ316);
                return true;
            });
            foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ163 = expectMissing(tΔ32, s, (nint)0);
                var (ᴛ317, ᴛ318) = m.Load(s);
                evalᴛ163(ᴛ317, ᴛ318);
            }
        });
        tΔ28.Run(concurrentUnsharedKeysˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func8.5")] (ж<testing.T> tΔ33) => {
            var m = newMap();

            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ12 = m;
                goǃ([GoFunc("testHashTrieMap.func8.5.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    [GoFunc("testHashTrieMap.func8.5.1.1")] @string makeKey(@string s) => s + "-"u8 + strconv.Itoa(id);
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ164 = expectMissing(tΔ33, key, (nint)0);
                        var (ᴛ319, ᴛ320) = mʗ12.Load(key);
                        evalᴛ164(ᴛ319, ᴛ320);
                        var evalᴛ165 = expectStored(tΔ33, key, id);
                        var (ᴛ321, ᴛ322) = mʗ12.LoadOrStore(key, id);
                        evalᴛ165(ᴛ321, ᴛ322);
                        var evalᴛ166 = expectPresent(tΔ33, key, id);
                        var (ᴛ323, ᴛ324) = mʗ12.Load(key);
                        evalᴛ166(ᴛ323, ᴛ324);
                        var evalᴛ167 = expectLoaded(tΔ33, key, id);
                        var (ᴛ325, ᴛ326) = mʗ12.LoadOrStore(key, 0);
                        evalᴛ167(ᴛ325, ᴛ326);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ168 = expectPresent(tΔ33, key, id);
                        var (ᴛ327, ᴛ328) = mʗ12.Load(key);
                        evalᴛ168(ᴛ327, ᴛ328);
                        var evalᴛ169 = expectLoadedFromDelete(tΔ33, key, id);
                        var (ᴛ329, ᴛ330) = mʗ12.LoadAndDelete(key);
                        evalᴛ169(ᴛ329, ᴛ330);
                        var evalᴛ170 = expectMissing(tΔ33, key, (nint)0);
                        var (ᴛ331, ᴛ332) = mʗ12.Load(key);
                        evalᴛ170(ᴛ331, ᴛ332);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        @string key = makeKey(s);
                        var evalᴛ171 = expectMissing(tΔ33, key, (nint)0);
                        var (ᴛ333, ᴛ334) = mʗ12.Load(key);
                        evalᴛ171(ᴛ333, ᴛ334);
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }
            Ꮡwg.Wait();
        });
        tΔ28.Run(concurrentSharedKeysˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("testHashTrieMap.func8.6")] (ж<testing.T> tΔ34) => {
            var m = newMap();

            // Load up the map.
            foreach (var (i, s) in range(testData.ΔRangeSnapshot())) {
                var evalᴛ172 = expectMissing(tΔ34, s, (nint)0);
                var (ᴛ335, ᴛ336) = m.Load(s);
                evalᴛ172(ᴛ335, ᴛ336);
                var evalᴛ173 = expectStored(tΔ34, s, i);
                var (ᴛ337, ᴛ338) = m.LoadOrStore(s, i);
                evalᴛ173(ᴛ337, ᴛ338);
            }
            nint gmp = Δruntime.GOMAXPROCS(-1);
            ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
            foreach (var i in range(gmp)) {
                Ꮡwg.Add(1);
                var mʗ13 = m;
                goǃ([GoFunc("testHashTrieMap.func8.6.1")] (nint id) => { GoFrame ᒐ = default; try {
                    defer(Ꮡwg.Done, ref ᒐ);

                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        mʗ13.LoadAndDelete(s);
                        var evalᴛ174 = expectMissing(tΔ34, s, (nint)0);
                        var (ᴛ339, ᴛ340) = mʗ13.Load(s);
                        evalᴛ174(ᴛ339, ᴛ340);
                    }
                    foreach (var (_, s) in range(testData.ΔRangeSnapshot())) {
                        var evalᴛ175 = expectMissing(tΔ34, s, (nint)0);
                        var (ᴛ341, ᴛ342) = mʗ13.Load(s);
                        evalᴛ175(ᴛ341, ᴛ342);
                    }
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, i);
            }
            Ꮡwg.Wait();
        });
    });
}

internal static void testAll<K, V>(ж<testing.T> t, ж<isync.HashTrieMap<K, V>> m, map<K, V> testData, Func<K, V, bool> yield) {
    foreach (var (kᴛ1, vᴛ1) in testData) {
        var k = kᴛ1.ΔCopy();
        var v = vᴛ1.ΔCopy();

        var evalᴛ1 = expectStored(t, k, v);
        var (ᴛ343, ᴛ344) = m.LoadOrStore(k, v);
        evalᴛ1(ᴛ343, ᴛ344);
    }
    var visited = new map<K, nint>();
    var testDataʗ1 = testData;
    var visitedʗ1 = visited;
    m.All()([GoFunc("testAll[...].func1")] (K key, V got) => {
        key = key.ΔCopy();
        got = got.ΔCopy();
        var (want, ok) = testDataʗ1[key, builtin.GoZero<V>, ꟷ];
        if (!ok) {
            t.Errorf("unexpected key %v in map", (key.ΔCopy()).OrTypedNilOf());
            return false;
        }
        if (!AreEqual(got, want)) {
            t.Errorf("expected key %v to have value %v, got %v", (key.ΔCopy()).OrTypedNilOf(), (want.ΔCopy()).OrTypedNilOf(), (got.ΔCopy()).OrTypedNilOf());
            return false;
        }
        visitedʗ1[key]++;
        return yield(key, got);
    });
    foreach (var (kᴛ2, n) in visited) {
        var key = kᴛ2.ΔCopy();

        if (n > 1) {
            t.Errorf("visited key %v more than once", (key).OrTypedNilOf());
        }
    }
}

internal static Action<V, bool> expectPresent<K, V>(ж<testing.T> t, K key, V want) {
    key = key.ΔCopy();
    want = want.ΔCopy();

    t.Helper();
    return [GoFunc("expectPresent[...].func1")] (V got, bool ok) => {
        got = got.ΔCopy();
        t.Helper();

        if (!ok) {
            t.Errorf("expected key %v to be present in map", (key.ΔCopy()).OrTypedNilOf());
        }
        if (ok && !AreEqual(got, want)) {
            t.Errorf("expected key %v to have value %v, got %v", (key.ΔCopy()).OrTypedNilOf(), (want.ΔCopy()).OrTypedNilOf(), (got).OrTypedNilOf());
        }
    };
}

internal static Action<V, bool> expectMissing<K, V>(ж<testing.T> t, K key, V want) {
    key = key.ΔCopy();
    want = want.ΔCopy();

    t.Helper();
    if (!AreEqual(want, @new<V>().ValueSlot)) {
        // This is awkward, but the want argument is necessary to smooth over type inference.
        // Just make sure the want argument always looks the same.
        throw panic("expectMissing must always have a zero value variable");
    }
    return [GoFunc("expectMissing[...].func1")] (V got, bool ok) => {
        got = got.ΔCopy();
        t.Helper();

        if (ok) {
            t.Errorf("expected key %v to be missing from map, got value %v", (key.ΔCopy()).OrTypedNilOf(), (got.ΔCopy()).OrTypedNilOf());
        }
        if (!ok && !AreEqual(got, want)) {
            t.Errorf("expected missing key %v to be paired with the zero value; got %v", (key.ΔCopy()).OrTypedNilOf(), (got).OrTypedNilOf());
        }
    };
}

internal static Action<V, bool> expectLoaded<K, V>(ж<testing.T> t, K key, V want) {
    key = key.ΔCopy();
    want = want.ΔCopy();

    t.Helper();
    return [GoFunc("expectLoaded[...].func1")] (V got, bool loaded) => {
        got = got.ΔCopy();
        t.Helper();

        if (!loaded) {
            t.Errorf("expected key %v to have been loaded, not stored", (key.ΔCopy()).OrTypedNilOf());
        }
        if (!AreEqual(got, want)) {
            t.Errorf("expected key %v to have value %v, got %v", (key.ΔCopy()).OrTypedNilOf(), (want.ΔCopy()).OrTypedNilOf(), (got).OrTypedNilOf());
        }
    };
}

internal static Action<V, bool> expectStored<K, V>(ж<testing.T> t, K key, V want) {
    key = key.ΔCopy();
    want = want.ΔCopy();

    t.Helper();
    return [GoFunc("expectStored[...].func1")] (V got, bool loaded) => {
        got = got.ΔCopy();
        t.Helper();

        if (loaded) {
            t.Errorf("expected inserted key %v to have been stored, not loaded", (key.ΔCopy()).OrTypedNilOf());
        }
        if (!AreEqual(got, want)) {
            t.Errorf("expected inserted key %v to have value %v, got %v", (key.ΔCopy()).OrTypedNilOf(), (want.ΔCopy()).OrTypedNilOf(), (got).OrTypedNilOf());
        }
    };
}

internal static Action<bool> expectDeleted<K, V>(ж<testing.T> t, K key, V old) {
    key = key.ΔCopy();
    old = old.ΔCopy();

    t.Helper();
    return [GoFunc("expectDeleted[...].func1")] (bool deleted) => {
        t.Helper();

        if (!deleted) {
            t.Errorf("expected key %v with value %v to be in map and deleted", (key.ΔCopy()).OrTypedNilOf(), (old.ΔCopy()).OrTypedNilOf());
        }
    };
}

internal static Action<bool> expectNotDeleted<K, V>(ж<testing.T> t, K key, V old) {
    key = key.ΔCopy();
    old = old.ΔCopy();

    t.Helper();
    return [GoFunc("expectNotDeleted[...].func1")] (bool deleted) => {
        t.Helper();

        if (deleted) {
            t.Errorf("expected key %v with value %v to not be in map and thus not deleted", (key.ΔCopy()).OrTypedNilOf(), (old.ΔCopy()).OrTypedNilOf());
        }
    };
}

internal static Action<bool> expectSwapped<K, V>(ж<testing.T> t, K key, V old, V @new) {
    key = key.ΔCopy();
    old = old.ΔCopy();
    @new = @new.ΔCopy();

    t.Helper();
    return [GoFunc("expectSwapped[...].func1")] (bool swapped) => {
        t.Helper();

        if (!swapped) {
            t.Errorf("expected key %v with value %v to be in map and swapped for %v", (key.ΔCopy()).OrTypedNilOf(), (old.ΔCopy()).OrTypedNilOf(), (@new.ΔCopy()).OrTypedNilOf());
        }
    };
}

internal static Action<bool> expectNotSwapped<K, V>(ж<testing.T> t, K key, V old, V @new) {
    key = key.ΔCopy();
    old = old.ΔCopy();
    @new = @new.ΔCopy();

    t.Helper();
    return [GoFunc("expectNotSwapped[...].func1")] (bool swapped) => {
        t.Helper();

        if (swapped) {
            t.Errorf("expected key %v with value %v to not be in map or not swapped for %v", (key.ΔCopy()).OrTypedNilOf(), (old.ΔCopy()).OrTypedNilOf(), (@new.ΔCopy()).OrTypedNilOf());
        }
    };
}

internal static Action<V, bool> expectLoadedFromSwap<K, V>(ж<testing.T> t, K key, V want, V @new) {
    key = key.ΔCopy();
    want = want.ΔCopy();
    @new = @new.ΔCopy();

    t.Helper();
    return [GoFunc("expectLoadedFromSwap[...].func1")] (V got, bool loaded) => {
        got = got.ΔCopy();
        t.Helper();

        if (!loaded) {
            t.Errorf("expected key %v to be in map and for %v to have been swapped for %v", (key.ΔCopy()).OrTypedNilOf(), (want.ΔCopy()).OrTypedNilOf(), (@new.ΔCopy()).OrTypedNilOf());
        } else if (!AreEqual(want, got)) {
            t.Errorf("key %v had its value %v swapped for %v, but expected it to have value %v", (key.ΔCopy()).OrTypedNilOf(), (got).OrTypedNilOf(), (@new.ΔCopy()).OrTypedNilOf(), (want.ΔCopy()).OrTypedNilOf());
        }
    };
}

internal static Action<V, bool> expectNotLoadedFromSwap<K, V>(ж<testing.T> t, K key, V @new) {
    key = key.ΔCopy();

    t.Helper();
    return [GoFunc("expectNotLoadedFromSwap[...].func1")] (V old, bool loaded) => {
        old = old.ΔCopy();
        t.Helper();

        if (loaded) {
            t.Errorf("expected key %v to not be in map, but found value %v for it", (key.ΔCopy()).OrTypedNilOf(), (old).OrTypedNilOf());
        }
    };
}

internal static Action<V, bool> expectLoadedFromDelete<K, V>(ж<testing.T> t, K key, V want) {
    key = key.ΔCopy();
    want = want.ΔCopy();

    t.Helper();
    return [GoFunc("expectLoadedFromDelete[...].func1")] (V got, bool loaded) => {
        got = got.ΔCopy();
        t.Helper();

        if (!loaded) {
            t.Errorf("expected key %v to be in map to be deleted", (key.ΔCopy()).OrTypedNilOf());
        } else if (!AreEqual(want, got)) {
            t.Errorf("key %v was deleted with value %v, but expected it to have value %v", (key.ΔCopy()).OrTypedNilOf(), (got).OrTypedNilOf(), (want.ΔCopy()).OrTypedNilOf());
        }
    };
}

internal static Action<V, bool> expectNotLoadedFromDelete<K, V>(ж<testing.T> t, K key, V _) {
    key = key.ΔCopy();

    t.Helper();
    return [GoFunc("expectNotLoadedFromDelete[...].func1")] (V old, bool loaded) => {
        old = old.ΔCopy();
        t.Helper();

        if (loaded) {
            t.Errorf("expected key %v to not be in map, but found value %v for it", (key.ΔCopy()).OrTypedNilOf(), (old).OrTypedNilOf());
        }
    };
}

internal static map<@string, nint> testDataMap(slice<@string> data) {
    var m = new map<@string, nint>();
    foreach (var (i, s) in range(data)) {
        m[s] = i;
    }
    return m;
}

internal static array<@string> testDataSmall = new(8);
internal static array<@string> testData = new(128);
internal static array<@string> testDataLarge = new(131072);

[GoInit] internal static void init() {
    foreach (var i in range(len(testDataSmall))) {
        testDataSmall[i] = fmt.Sprintf("%b"u8, i);
    }
    foreach (var i in range(len(testData))) {
        testData[i] = fmt.Sprintf("%b"u8, i);
    }
    foreach (var i in range(len(testDataLarge))) {
        testDataLarge[i] = fmt.Sprintf("%b"u8, i);
    }
}

internal partial struct TestConcurrentCache_dummy /*[32]byte*/;

internal partial struct TestConcurrentCache_cleanupArg /*dyn*/ {
    internal nint key;
    internal weak.Pointer<TestConcurrentCache_dummy> value;
}

// TestConcurrentCache tests HashTrieMap in a scenario where it is used as
// the basis of a memory-efficient concurrent cache. We're specifically
// looking to make sure that CompareAndSwap and CompareAndDelete are
// atomic with respect to one another. When competing for the same
// key-value pair, they must not both succeed.
//
// This test is a regression test for issue #70970.
public static partial void TestConcurrentCache(ж<testing.T> t) {
    ref var m = ref heap(new isync.HashTrieMap<nint, weak.Pointer<TestConcurrentCache_dummy>>(), out var Ꮡm);
    var cleanup = [GoFunc("TestConcurrentCache.func1")] (TestConcurrentCache_cleanupArg arg) => {
        Ꮡm.CompareAndDelete(arg.key, arg.value);
    };
    var cleanupʗ1 = cleanup;
    [GoFunc("TestConcurrentCache.func2")] ж<TestConcurrentCache_dummy> get(ж<isync.HashTrieMap<nint, weak.Pointer<TestConcurrentCache_dummy>>> mΔ1, nint key) {
        var nv = @new<TestConcurrentCache_dummy>();
        var nw = weak.Make<TestConcurrentCache_dummy>(nv);
        for (;;) {
            var (w, loaded) = mΔ1.LoadOrStore(key, nw);
            if (!loaded) {
                Δruntime.AddCleanup(nv, cleanupʗ1, new TestConcurrentCache_cleanupArg(key, nw));
                return nv;
            }
            var v = w.Value(); if (v != nil) {
                return v;
            }

            // Weak pointer was reclaimed, try to replace it with nw.
            if (mΔ1.CompareAndSwap(key, w, nw)) {
                Δruntime.AddCleanup(nv, cleanupʗ1, new TestConcurrentCache_cleanupArg(key, nw));
                return nv;
            }
        }
    }

    const nint N = 100_000;
    const nint P = 5_000;

    ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(N);
    foreach (var i in range(N)) {
        var getʗ1 = get;
        goǃ([GoFunc("TestConcurrentCache.func3")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            var a = getʗ1(Ꮡm, i % P);
            var b = getʗ1(Ꮡm, i % P);
            if (a != b) {
                t.Errorf("consecutive cache reads returned different values: a != b (%p vs %p)\n", a.OrTypedNil(32L), b.OrTypedNil(32L));
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡwg.Wait();
}

} // end sync_test_package
