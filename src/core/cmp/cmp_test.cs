// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using cmp = cmp_package;
using fmt = fmt_package;
using Δmath = math_package;
using slices = slices_package;
using sort = sort_package;
using strings = strings_package;
using testing = testing_package;
using @unsafe = unsafe_package;

partial class cmp_test_package {

internal static readonly ж<float64> Ꮡnegzero = new StaticBox<float64>(Δmath.Copysign(0D, -1D));
internal static ref float64 negzero => ref ((StaticBox<float64>)Ꮡnegzero).ValueSlot;
internal static uintptr nonnilptr = (uintptr)Ꮡnegzero;
internal static uintptr nilptr = (uintptr)(@unsafe.Pointer)default;

partial struct testsᴛ1 /*dyn*/ {
    internal any x, y;
    internal nint compare;
}
internal static slice<testsᴛ1> tests = slice<testsᴛ1>([
    new((nint)1, (nint)2, -1),
    new((nint)1, (nint)1, 0),
    new((nint)2, (nint)1, +1),
    new((@string)"a", (@string)"aa", -1),
    new((@string)"a", (@string)"a", 0),
    new((@string)"aa", (@string)"a", +1),
    new(1.0D, 1.1D, -1),
    new(1.1D, 1.1D, 0),
    new(1.1D, 1.0D, +1),
    new(Δmath.Inf(1), Δmath.Inf(1), 0),
    new(Δmath.Inf(-1), Δmath.Inf(-1), 0),
    new(Δmath.Inf(-1), 1.0D, -1),
    new(1.0D, Δmath.Inf(-1), +1),
    new(Δmath.Inf(1), 1.0D, +1),
    new(1.0D, Δmath.Inf(1), -1),
    new(Δmath.NaN(), Δmath.NaN(), 0),
    new(0.0D, Δmath.NaN(), +1),
    new(Δmath.NaN(), 0.0D, -1),
    new(Δmath.NaN(), Δmath.Inf(-1), -1),
    new(Δmath.Inf(-1), Δmath.NaN(), +1),
    new(0.0D, 0.0D, 0),
    new(negzero, negzero, 0),
    new(negzero, 0.0D, 0),
    new(0.0D, negzero, 0),
    new(negzero, 1.0D, -1),
    new(negzero, -1.0D, +1),
    new(nilptr, nonnilptr, -1),
    new(nonnilptr, nilptr, 1),
    new(nonnilptr, nonnilptr, 0)
]);

public static void TestLess(ж<testing.T> t) {
    foreach (var (_, test) in range(tests)) {
        bool b = default;
        switch (test.x.type()) {
        case nint: {
            b = cmp.Less(test.x._<nint>(), test.y._<nint>());
            break;
        }
        case @string: {
            b = cmp.Less(test.x._<@string>(), test.y._<@string>());
            break;
        }
        case float64: {
            b = cmp.Less(test.x._<float64>(), test.y._<float64>());
            break;
        }
        case uintptr: {
            b = cmp.Less(test.x._<uintptr>(), test.y._<uintptr>());
            break;
        }}
        if (b != (test.compare < 0)) {
            t.Errorf("Less(%v, %v) == %t, want %t", test.x, test.y, b, test.compare < 0);
        }
    }
}

public static void TestCompare(ж<testing.T> t) {
    foreach (var (_, test) in range(tests)) {
        nint c = default;
        switch (test.x.type()) {
        case nint: {
            c = cmp.Compare(test.x._<nint>(), test.y._<nint>());
            break;
        }
        case @string: {
            c = cmp.Compare(test.x._<@string>(), test.y._<@string>());
            break;
        }
        case float64: {
            c = cmp.Compare(test.x._<float64>(), test.y._<float64>());
            break;
        }
        case uintptr: {
            c = cmp.Compare(test.x._<uintptr>(), test.y._<uintptr>());
            break;
        }}
        if (c != test.compare) {
            t.Errorf("Compare(%v, %v) == %d, want %d", test.x, test.y, c, test.compare);
        }
    }
}

public static void TestSort(ж<testing.T> t) {
    // Test that our comparison function is consistent with
    // sort.Float64s.
    var evalᴛ1 = Δmath.Inf(1);
    var evalᴛ2 = Δmath.Inf(-1);
    var evalᴛ3 = Δmath.NaN();
    var input = slice<float64>([1.0D, 0.0D, negzero, evalᴛ1, evalᴛ2, evalᴛ3]);
    sort.Float64s(input);
    for (nint i = 0; i < len(input) - 1; i++) {
        if (cmp.Less(input[i + 1], input[i])) {
            t.Errorf("Less sort mismatch at %d in %v", i, input);
        }
        if (cmp.Compare(input[i], input[i + 1]) > 0) {
            t.Errorf("Compare sort mismatch at %d in %v", i, input);
        }
    }
}

internal partial struct TestOr_cases /*dyn*/ {
    internal slice<nint> @in;
    internal nint want;
}

public static void TestOr(ж<testing.T> t) {
    var cases = slice<TestOr_cases>([
        new(default, 0),
        new([0], 0),
        new([1], 1),
        new([0, 2], 2),
        new([3, 0], 3),
        new([4, 5], 4),
        new([0, 6, 7], 6)
    ]);
    foreach (var (_, tc) in range(cases)) {
        nint got = cmp.Or(tc.@in.ꓸꓸꓸ); if (got != tc.want) {
            t.Errorf("cmp.Or(%v) = %v; want %v", tc.@in, got, tc.want);
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string someTextˢ => ref someTextˢᵇ;
private static readonly @string someTextˢᵇ = "some text"u8;
private static ref readonly @string defaultˢ => ref defaultˢᵇ;
private static readonly @string defaultˢᵇ = "default"u8;

public static void ExampleOr() {
    // Suppose we have some user input
    // that may or may not be an empty string
    @string userInput1 = ""u8;
    @string userInput2 = someTextˢ;

    fmt.Println(cmp.Or(userInput1, defaultˢ));
    fmt.Println(cmp.Or(userInput2, defaultˢ));
    fmt.Println(cmp.Or(userInput1, userInput2, defaultˢ));
    // Output:
    // default
    // some text
    // some text
}

internal partial struct ExampleOr_sort_Order /*dyn*/ {
    public @string Product;
    public @string Customer;
    public float64 Price;
}

public static void ExampleOr_sort() {
    var orders = slice<ExampleOr_sort_Order>([
        new("foo", "alice", 1.00D),
        new("bar", "bob", 3.00D),
        new("baz", "carol", 4.00D),
        new("foo", "alice", 2.00D),
        new("bar", "carol", 1.00D),
        new("foo", "bob", 4.00D)
    ]);
    // Sort by customer first, product second, and last by higher price
    slices.SortFunc(orders, [GoFunc("ExampleOr_sort.func1")] (ExampleOr_sort_Order a, ExampleOr_sort_Order b) => cmp.Or(
            strings.Compare(a.Customer, b.Customer),
            strings.Compare(a.Product, b.Product),
            cmp.Compare(b.Price, a.Price)));
    foreach (var (_, order) in range(orders)) {
        fmt.Printf("%s %s %.2f\n"u8, order.Product, order.Customer, order.Price);
    }

    // Output:
    // foo alice 2.00
    // foo alice 1.00
    // bar bob 3.00
    // foo bob 4.00
    // bar carol 1.00
    // baz carol 4.00
}

public static void ExampleLess() {
    fmt.Println(cmp.Less<nint>(1, 2));
    fmt.Println(cmp.Less((@string)"a", (@string)"aa"));
    fmt.Println(cmp.Less(1.0D, Δmath.NaN()));
    fmt.Println(cmp.Less(Δmath.NaN(), 1.0D));
    // Output:
    // true
    // true
    // false
    // true
}

public static void ExampleCompare() {
    fmt.Println(cmp.Compare<nint>(1, 2));
    fmt.Println(cmp.Compare((@string)"a", (@string)"aa"));
    fmt.Println(cmp.Compare(1.5D, 1.5D));
    fmt.Println(cmp.Compare(Δmath.NaN(), 1.0D));
    // Output:
    // -1
    // -1
    // 0
    // -1
}

} // end cmp_test_package
