// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.crypto.@internal.fips140test;

using cryptotest = go.crypto.@internal.cryptotest_package;
using static go.crypto.@internal.fips140.edwards25519_package;
using testing = testing_package;
using edwards25519 = go.crypto.@internal.fips140.edwards25519_package;
using go.crypto.@internal;
using go.crypto.@internal.fips140;

partial class fipstest_internal_test_package {

internal static byte testAllocationsSink;

public static void TestEdwards25519Allocations(ж<testing.T> t) {
    cryptotest.SkipTestAllocations(t);
    {
        var allocs = testing.AllocsPerRun(100, [GoFunc("TestEdwards25519Allocations.func1")] () => {
            var p = NewIdentityPoint();
            p.Add(p, NewGeneratorPoint());
            var s = NewScalar();
            var evalᴛ1 = s.Bytes();
            testAllocationsSink ^= (byte)(evalᴛ1[0]);
            var evalᴛ2 = p.Bytes();
            testAllocationsSink ^= (byte)(evalᴛ2[0]);
        }); if (allocs > 0D) {
            t.Errorf("expected zero allocations, got %0.1v", allocs);
        }
    }
}

} // end fipstest_internal_test_package
