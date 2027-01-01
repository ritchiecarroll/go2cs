// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

partial class cmp_package {

partial struct defaultReporter {
    internal ж<valueNode> root;
    internal ж<valueNode> curr;
}

internal static void PushStep⁔(/*this*/ ref defaultReporter r, PathStep ps) {
    r.curr = r.curr.PushStep(ps);
    if (r.root == nil) {
        r.root = r.curr;
    }
}
internal static void Report⁔(/*this*/ ref defaultReporter r, Result rs) {
    r.curr.Report(rs);
}
internal static void PopStep⁔(/*this*/ ref defaultReporter r) {
    r.curr = r.curr.PopStep();
}

internal static partial @string String⁔(/*this*/ ref defaultReporter r) {
    assert(r.root != nil && r.curr == nil);
    if (r.root.NumDiff == 0) {
        return "";
    }
    var ptrs = @newOfDims<pointerReferences>(2L);
    var text = new formatOptions().FormatDiff(r.root, ptrs);
    resolveReferences(text);
    return text.String();
}

internal static void assert(bool ok) {
    if (!ok) {
        throw panic("assertion failure");
    }
}

} // end cmp_package
