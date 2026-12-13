// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.math;

using static go.math.rand_package;

partial class rand_internal_test_package {

public static int32 Int31nForTest(ж<global::go.math.rand_package.Rand> Ꮡr, int32 n) {
    ref var r = ref Ꮡr.DerefOrNull();

    return r.int31n(n);
}

public static (float64, /*[128]*/ array<uint32>, /*[128]*/ array<float32>, /*[128]*/ array<float32>) GetNormalDistributionParameters() {
    return (rn, kn.Clone(), wn.Clone(), fn.Clone());
}

public static (float64, /*[256]*/ array<uint32>, /*[256]*/ array<float32>, /*[256]*/ array<float32>) GetExponentialDistributionParameters() {
    return (re, ke.Clone(), we.Clone(), fe.Clone());
}

} // end rand_internal_test_package
