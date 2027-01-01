// Copyright 2018, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp;

using cmp = go.github.com.google.go_cmp.cmp_package;
using go.github.com.google.go_cmp;

partial class cmpopts_package {

partial struct xformFilter {
    internal cmp.Option xform;
}

internal static bool filter⁔(/*this*/ xformFilter xf, cmp.Path p) {
    foreach (var (_, ps) in range<cmp.PathStep>(p)) {
        var (t, ok) = ps._<cmp.Transform>(ᐧ); if (ok && AreEqual(t.Option(), xf.xform)) {
            return false;
        }
    }
    return true;
}

public static cmp.Option AcyclicTransformer(@string name, any xformFunc) {
    var xf = new xformFilter(cmp.Transformer(name, xformFunc));
    var xfʗ1 = xf;
    return cmp.FilterPath([GoWrapper("xformFilter.filter-fm")] (cmp.Path p1) => xfʗ1.filter(p1), xf.xform);
}

} // end cmpopts_package
