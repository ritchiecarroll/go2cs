// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal.runtime.gc;

using scan = go.@internal.runtime.gc.scan_package;
using testing = testing_package;
using go.@internal.runtime.gc;

partial class scan_test_package {

public static void TestScanSpanPackedGo(ж<testing.T> t) {
    testScanSpanPacked(t, new scanFunc(scan.ScanSpanPackedGo));
}

} // end scan_test_package
