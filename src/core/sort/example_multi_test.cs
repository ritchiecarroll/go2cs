// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using fmt = fmt_package;
using sort = sort_package;
using static go.sort_internal_test_package;
using ꓸꓸꓸlessFunc = variadic<sort_test_package.lessFunc>;

partial class sort_test_package {

// A Change is a record of source code changes, recording user, language, and delta size.
partial struct Change {
    internal @string user;
    internal @string language;
    internal nint lines;
}

public delegate bool lessFunc(ж<Change> p1, ж<Change> p2);

// multiSorter implements the Sort interface, sorting the changes within.
public partial struct multiSorter {
    internal slice<Change> changes;
    internal slice<lessFunc> less;
}

// Sort sorts the argument slice according to the less functions passed to OrderedBy.
internal static void Sort⁔(/*this*/ ж<multiSorter> Ꮡms, slice<Change> changes) {
    ref var ms = ref Ꮡms.DerefOrNull();

    ms.changes = changes;
    sort.Sort(new sort_test_package.multiSorterжInterface(Ꮡms));
}

// OrderedBy returns a Sorter that sorts using the less functions, in order.
// Call its Sort method to sort the data.
public static ж<multiSorter> OrderedBy(params ꓸꓸꓸlessFunc lessʗp) {
    var less = lessʗp.slice();

    return Ꮡ(new multiSorter(
        less: less
    ));
}

// Len is part of sort.Interface.
internal static nint Len⁔(/*this*/ ref multiSorter ms) {
    return len(ms.changes);
}

// Swap is part of sort.Interface.
internal static void Swap⁔(/*this*/ ref multiSorter ms, nint i, nint j) {
    (ms.changes[i], ms.changes[j]) = (ms.changes[j], ms.changes[i]);
}

// Less is part of sort.Interface. It is implemented by looping along the
// less functions until it finds a comparison that discriminates between
// the two items (one is less than the other). Note that it can call the
// less functions twice per call. We could change the functions to return
// -1, 0, 1 and reduce the number of calls for greater efficiency: an
// exercise for the reader.
internal static bool Less⁔(/*this*/ ref multiSorter ms, nint i, nint j) {
    var (p, q) = (Ꮡ(ms.changes, i), Ꮡ(ms.changes, j));
    // Try all but the last comparison.
    nint k = default;
    for (k = 0; k < len(ms.less) - 1; k++) {
        var less = ms.less[k];
        switch (ᐧ) {
        case {} when less(p, q): {
            // p < q, so we have a decision.
            return true;
        }
        case {} when less(q, p): {
            // p > q, so we have a decision.
            return false;
        }}
        // p == q; try the next comparison.
    }
    // All comparisons to here said "equal", so just return whatever
    // the final comparison reports.
    return ms.less[k](p, q);
}

internal static slice<Change> changes = [
    new("gri", "Go", 100),
    new("ken", "C", 150),
    new("glenda", "Go", 200),
    new("rsc", "Go", 200),
    new("r", "Go", 100),
    new("ken", "Go", 200),
    new("dmr", "C", 100),
    new("r", "C", 150),
    new("gri", "Smalltalk", 80)
];

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object byUserˢ = (@string)"By user:"u8;
internal static readonly object byUserLinesˢ = (@string)"By user,<lines:"u8;
internal static readonly object byUserLinesˢ2 = (@string)"By user,>lines:"u8;
internal static readonly object byLanguageLinesˢ = (@string)"By language,<lines:"u8;
internal static readonly object byLanguageLinesUserˢ = (@string)"By language,<lines,user:"u8;

// Example_sortMultiKeys demonstrates a technique for sorting a struct type using different
// sets of multiple fields in the comparison. We chain together "Less" functions, each of
// which compares a single field.
public static void Example_sortMultiKeys() {
    // Closures that order the Change structure.
    var user = [GoFunc("Example_sortMultiKeys.func1")] (ж<Change> c1, ж<Change> c2) => c1.user < c2.user;
    var language = [GoFunc("Example_sortMultiKeys.func2")] (ж<Change> c1, ж<Change> c2) => c1.language < c2.language;
    var increasingLines = [GoFunc("Example_sortMultiKeys.func3")] (ж<Change> c1, ж<Change> c2) => c1.lines < c2.lines;
    var decreasingLines = [GoFunc("Example_sortMultiKeys.func4")] (ж<Change> c1, ж<Change> c2) => {
        return c1.lines > c2.lines; // Note: > orders downwards.
    };

    // Simple use: Sort by user.
    OrderedBy(builtin.NilSafeDelegateConversion<lessFunc, Func<ж<Change>, ж<Change>, bool>>(user)).Sort(changes);
    fmt.Println(byUserˢ, changes);

    // More examples.
    OrderedBy(builtin.NilSafeDelegateConversion<lessFunc, Func<ж<Change>, ж<Change>, bool>>(user), builtin.NilSafeDelegateConversion<lessFunc, Func<ж<Change>, ж<Change>, bool>>(increasingLines)).Sort(changes);
    fmt.Println(byUserLinesˢ, changes);

    OrderedBy(builtin.NilSafeDelegateConversion<lessFunc, Func<ж<Change>, ж<Change>, bool>>(user), builtin.NilSafeDelegateConversion<lessFunc, Func<ж<Change>, ж<Change>, bool>>(decreasingLines)).Sort(changes);
    fmt.Println(byUserLinesˢ2, changes);

    OrderedBy(builtin.NilSafeDelegateConversion<lessFunc, Func<ж<Change>, ж<Change>, bool>>(language), builtin.NilSafeDelegateConversion<lessFunc, Func<ж<Change>, ж<Change>, bool>>(increasingLines)).Sort(changes);
    fmt.Println(byLanguageLinesˢ, changes);

    OrderedBy(builtin.NilSafeDelegateConversion<lessFunc, Func<ж<Change>, ж<Change>, bool>>(language), builtin.NilSafeDelegateConversion<lessFunc, Func<ж<Change>, ж<Change>, bool>>(increasingLines), builtin.NilSafeDelegateConversion<lessFunc, Func<ж<Change>, ж<Change>, bool>>(user)).Sort(changes);
    fmt.Println(byLanguageLinesUserˢ, changes);

    // Output:
    // By user: [{dmr C 100} {glenda Go 200} {gri Go 100} {gri Smalltalk 80} {ken C 150} {ken Go 200} {r Go 100} {r C 150} {rsc Go 200}]
    // By user,<lines: [{dmr C 100} {glenda Go 200} {gri Smalltalk 80} {gri Go 100} {ken C 150} {ken Go 200} {r Go 100} {r C 150} {rsc Go 200}]
    // By user,>lines: [{dmr C 100} {glenda Go 200} {gri Go 100} {gri Smalltalk 80} {ken Go 200} {ken C 150} {r C 150} {r Go 100} {rsc Go 200}]
    // By language,<lines: [{dmr C 100} {ken C 150} {r C 150} {gri Go 100} {r Go 100} {glenda Go 200} {ken Go 200} {rsc Go 200} {gri Smalltalk 80}]
    // By language,<lines,user: [{dmr C 100} {ken C 150} {r C 150} {gri Go 100} {r Go 100} {glenda Go 200} {ken Go 200} {rsc Go 200} {gri Smalltalk 80}]
}

} // end sort_test_package
