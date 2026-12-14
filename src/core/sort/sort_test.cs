// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using cmp = cmp_package;
using fmt = fmt_package;
using testenv = @internal.testenv_package;
using Δmath = math_package;
using rand = go.math.rand.v2.rand_package;
using slices = slices_package;
using static sort_package;
using strconv = strconv_package;
using strings = strings_package;
using testing = testing_package;
using @internal;
using go.math.rand.v2;
using sort = sort_package;
using static go.sort_internal_test_package;

partial class sort_test_package {

internal static array<nint> ints = array<nint>([74, 59, 238, -784, 9845, 959, 905, 0, 0, 42, 7586, -5467984, 7586]);
internal static array<float64> float64s = array<float64>([74.3D, 59.0D, Δmath.Inf(1), 238.2D, -784.0D, 2.3D, Δmath.NaN(), Δmath.NaN(), Δmath.Inf(-1), 9845.768D, -959.7485D, 905D, 7.8D, 7.8D]);
internal static array<@string> stringsData = array<@string>(["", "Hello", "foo", "bar", "foo", "f00", "%*&^*&^&", "***"]);

public static void TestSortIntSlice(ж<testing.T> t) {
    var data = ints.Clone();
    var a = (sort.IntSlice)(data[0..]);
    Sort(a);
    if (!IsSorted(a)) {
        t.Errorf("sorted %v", ints.Clone());
        t.Errorf("   got %v", data.Clone());
    }
}

public static void TestSortFloat64Slice(ж<testing.T> t) {
    var data = float64s.Clone();
    var a = (sort.Float64Slice)(data[0..]);
    Sort(a);
    if (!IsSorted(a)) {
        t.Errorf("sorted %v", float64s.Clone());
        t.Errorf("   got %v", data.Clone());
    }
}

// Compare Sort with slices.Sort sorting a float64 slice containing NaNs.
public static void TestSortFloat64sCompareSlicesSort(ж<testing.T> t) {
    var slice1 = slices.Clone<slice<float64>, float64>(float64s[..]);
    var slice2 = slices.Clone<slice<float64>, float64>(float64s[..]);

    Sort((sort.Float64Slice)slice1);
    slices.Sort<slice<float64>, float64>(slice2);

    // Compare for equality using cmp.Compare, which considers NaNs equal.
    if (!slices.EqualFunc(slice1, slice2, [GoFunc("TestSortFloat64sCompareSlicesSort.func1")] (float64 a, float64 b) => cmp.Compare(a, b) == 0)) {
        t.Errorf("mismatch between Sort and slices.Sort: got %v, want %v", slice1, slice2);
    }
}

public static void TestSortStringSlice(ж<testing.T> t) {
    var data = stringsData.Clone();
    var a = (sort.StringSlice)(data[0..]);
    Sort(a);
    if (!IsSorted(a)) {
        t.Errorf("sorted %v", stringsData.Clone());
        t.Errorf("   got %v", data.Clone());
    }
}

public static void TestInts(ж<testing.T> t) {
    var data = ints.Clone();
    Ints(data[0..]);
    if (!IntsAreSorted(data[0..])) {
        t.Errorf("sorted %v", ints.Clone());
        t.Errorf("   got %v", data.Clone());
    }
}

public static void TestFloat64s(ж<testing.T> t) {
    var data = float64s.Clone();
    Float64s(data[0..]);
    if (!Float64sAreSorted(data[0..])) {
        t.Errorf("sorted %v", float64s.Clone());
        t.Errorf("   got %v", data.Clone());
    }
}

public static void TestStrings(ж<testing.T> t) {
    var data = stringsData.Clone();
    Strings(data[0..]);
    if (!StringsAreSorted(data[0..])) {
        t.Errorf("sorted %v", stringsData.Clone());
        t.Errorf("   got %v", data.Clone());
    }
}

public static void TestSlice(ж<testing.T> t) {
    ref var data = ref heap<array<@string>>(stringsData.Clone(), out var Ꮡdata);
    var dataʗ1 = data;
    Slice(data[..], [GoFunc("TestSlice.func1")] (nint i, nint j) => dataʗ1[i] < dataʗ1[j]);
    var dataʗ2 = data;
    if (!SliceIsSorted(data[..], [GoFunc("TestSlice.func2")] (nint i, nint j) => dataʗ2[i] < dataʗ2[j])) {
        t.Errorf("sorted %v", stringsData.Clone());
        t.Errorf("   got %v", data.Clone());
    }
}

public static void TestSortLarge_Random(ж<testing.T> t) {
    nint n = 1000000;
    if (testing.Short()) {
        n /= 100;
    }
    var data = new slice<nint>(n);
    for (nint i = 0; i < len(data); i++) {
        data[i] = rand.IntN(100);
    }
    if (IntsAreSorted(data)) {
        t.Fatalf("terrible rand.rand");
    }
    Ints(data);
    if (!IntsAreSorted(data)) {
        t.Errorf("sort didn't sort - 1M ints");
    }
}

public static void TestReverseSortIntSlice(ж<testing.T> t) {
    var data = ints.Clone();
    var data1 = ints.Clone();
    var a = (sort.IntSlice)(data[0..]);
    Sort(a);
    var r = (sort.IntSlice)(data1[0..]);
    Sort(Reverse(r));
    for (nint i = 0; i < len(data); i++) {
        if (a[i] != r[len(data) - 1 - i]) {
            t.Errorf("reverse sort didn't sort");
        }
        if (i > len(data) / 2) {
            break;
        }
    }
}

public static void TestBreakPatterns(ж<testing.T> t) {
    // Special slice used to trigger breakPatterns.
    var data = new slice<nint>(30);
    foreach (var i in range(len(data))) {
        data[i] = 10;
    }
    data[(len(data) / 4) * 1] = 0;
    data[(len(data) / 4) * 2] = 1;
    data[(len(data) / 4) * 3] = 2;
    Sort((sort.IntSlice)data);
}

public static void TestReverseRange(ж<testing.T> t) {
    var data = slice<nint>([1, 2, 3, 4, 5, 6, 7]);
    sort_internal_test_package.ReverseRange((sort.IntSlice)data, 0, len(data));
    for (nint i = len(data) - 1; i > 0; i--) {
        if (data[i] > data[i - 1]) {
            t.Fatalf("reverseRange didn't work");
        }
    }

    var data1 = slice<nint>([1, 2, 3, 4, 5, 6, 7]);
    var data2 = slice<nint>([1, 2, 5, 4, 3, 6, 7]);
    sort_internal_test_package.ReverseRange((sort.IntSlice)data1, 2, 5);
    foreach (var (i, v) in range(data1)) {
        if (v != data2[i]) {
            t.Fatalf("reverseRange didn't work");
        }
    }
}

partial struct nonDeterministicTestingData {
    internal ж<rand.Rand> r;
}

internal static nint Len⁔(/*this*/ ref nonDeterministicTestingData t) {
    return 500;
}
internal static bool Less⁔(/*this*/ ref nonDeterministicTestingData t, nint i, nint j) {
    if (i < 0 || j < 0 || i >= t.Len() || j >= t.Len()) {
        throw panic("nondeterministic comparison out of bounds");
    }
    return t.r.Float32() < 0.5F;
}
internal static void Swap⁔(/*this*/ ref nonDeterministicTestingData t, nint i, nint j) {
    if (i < 0 || j < 0 || i >= t.Len() || j >= t.Len()) {
        throw panic("nondeterministic comparison out of bounds");
    }
}

public static void TestNonDeterministicComparison(ж<testing.T> t) { GoFrame ᒐ = default; try {
    // Ensure that sort.Sort does not panic when Less returns inconsistent results.
    // See https://golang.org/issue/14377.
    defer([GoFunc("TestNonDeterministicComparison.func1")] () => {
        var r = recover(); if (r != nil) {
            t.Error(r);
        }
    }, ref ᒐ);

    var td = Ꮡ(new nonDeterministicTestingData(
        r: rand.New(new rand.PCGжSource(rand.NewPCG(0, 0)))
    ));

    for (nint i = 0; i < 10; i++) {
        Sort(new sort_test_package.nonDeterministicTestingDataжInterface(td));
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void BenchmarkSortString1K(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    var unsorted = new slice<@string>((1 << 10));
    foreach (var i in range(len(unsorted))) {
        unsorted[i] = strconv.Itoa(i ^ 0x2cc);
    }
    var data = new slice<@string>(len(unsorted));

    for (nint i = 0; i < b.N; i++) {
        copy(data, unsorted);
        b.StartTimer();
        Strings(data);
        b.StopTimer();
    }
}

public static void BenchmarkSortString1K_Slice(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    var unsorted = new slice<@string>((1 << 10));
    foreach (var i in range(len(unsorted))) {
        unsorted[i] = strconv.Itoa(i ^ 0x2cc);
    }
    var data = new slice<@string>(len(unsorted));

    for (nint i = 0; i < b.N; i++) {
        copy(data, unsorted);
        b.StartTimer();
        var dataʗ1 = data;
        Slice(data, [GoFunc("BenchmarkSortString1K_Slice.func1")] (nint iΔ1, nint j) => dataʗ1[iΔ1] < dataʗ1[j]);
        b.StopTimer();
    }
}

public static void BenchmarkStableString1K(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    var unsorted = new slice<@string>((1 << 10));
    foreach (var i in range(len(unsorted))) {
        unsorted[i] = strconv.Itoa(i ^ 0x2cc);
    }
    var data = new slice<@string>(len(unsorted));

    for (nint i = 0; i < b.N; i++) {
        copy(data, unsorted);
        b.StartTimer();
        Stable((sort.StringSlice)data);
        b.StopTimer();
    }
}

public static void BenchmarkSortInt1K(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    for (nint i = 0; i < b.N; i++) {
        var data = new slice<nint>((1 << 10));
        for (nint iΔ1 = 0; iΔ1 < len(data); iΔ1++) {
            data[iΔ1] = iΔ1 ^ 0x2cc;
        }
        b.StartTimer();
        Ints(data);
        b.StopTimer();
    }
}

public static void BenchmarkSortInt1K_Sorted(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    for (nint i = 0; i < b.N; i++) {
        var data = new slice<nint>((1 << 10));
        for (nint iΔ1 = 0; iΔ1 < len(data); iΔ1++) {
            data[iΔ1] = iΔ1;
        }
        b.StartTimer();
        Ints(data);
        b.StopTimer();
    }
}

public static void BenchmarkSortInt1K_Reversed(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    for (nint i = 0; i < b.N; i++) {
        var data = new slice<nint>((1 << 10));
        for (nint iΔ1 = 0; iΔ1 < len(data); iΔ1++) {
            data[iΔ1] = len(data) - iΔ1;
        }
        b.StartTimer();
        Ints(data);
        b.StopTimer();
    }
}

public static void BenchmarkSortInt1K_Mod8(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    for (nint i = 0; i < b.N; i++) {
        var data = new slice<nint>((1 << 10));
        for (nint iΔ1 = 0; iΔ1 < len(data); iΔ1++) {
            data[iΔ1] = iΔ1 % 8;
        }
        b.StartTimer();
        Ints(data);
        b.StopTimer();
    }
}

public static void BenchmarkStableInt1K(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    var unsorted = new slice<nint>((1 << 10));
    foreach (var i in range(len(unsorted))) {
        unsorted[i] = i ^ 0x2cc;
    }
    var data = new slice<nint>(len(unsorted));
    for (nint i = 0; i < b.N; i++) {
        copy(data, unsorted);
        b.StartTimer();
        Stable((sort.IntSlice)data);
        b.StopTimer();
    }
}

public static void BenchmarkStableInt1K_Slice(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    var unsorted = new slice<nint>((1 << 10));
    foreach (var i in range(len(unsorted))) {
        unsorted[i] = i ^ 0x2cc;
    }
    var data = new slice<nint>(len(unsorted));
    for (nint i = 0; i < b.N; i++) {
        copy(data, unsorted);
        b.StartTimer();
        var dataʗ1 = data;
        SliceStable(data, [GoFunc("BenchmarkStableInt1K_Slice.func1")] (nint iΔ1, nint j) => dataʗ1[iΔ1] < dataʗ1[j]);
        b.StopTimer();
    }
}

public static void BenchmarkSortInt64K(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    for (nint i = 0; i < b.N; i++) {
        var data = new slice<nint>((1 << 16));
        for (nint iΔ1 = 0; iΔ1 < len(data); iΔ1++) {
            data[iΔ1] = iΔ1 ^ 0xcccc;
        }
        b.StartTimer();
        Ints(data);
        b.StopTimer();
    }
}

public static void BenchmarkSortInt64K_Slice(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    for (nint i = 0; i < b.N; i++) {
        var data = new slice<nint>((1 << 16));
        for (nint iΔ1 = 0; iΔ1 < len(data); iΔ1++) {
            data[iΔ1] = iΔ1 ^ 0xcccc;
        }
        b.StartTimer();
        var dataʗ1 = data;
        Slice(data, [GoFunc("BenchmarkSortInt64K_Slice.func1")] (nint iΔ2, nint j) => dataʗ1[iΔ2] < dataʗ1[j]);
        b.StopTimer();
    }
}

public static void BenchmarkStableInt64K(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.StopTimer();
    for (nint i = 0; i < b.N; i++) {
        var data = new slice<nint>((1 << 16));
        for (nint iΔ1 = 0; iΔ1 < len(data); iΔ1++) {
            data[iΔ1] = iΔ1 ^ 0xcccc;
        }
        b.StartTimer();
        Stable((sort.IntSlice)data);
        b.StopTimer();
    }
}

internal static UntypedInt _Sawtooth => iota;
internal static UntypedInt _Rand => 1;
internal static UntypedInt _Stagger => 2;
internal static UntypedInt _Plateau => 3;
internal static UntypedInt _Shuffle => 4;
internal static UntypedInt _NDist => 5;

internal static UntypedInt _Copy => iota;
internal static UntypedInt _Reverse => 1;
internal static UntypedInt _ReverseFirstHalf => 2;
internal static UntypedInt _ReverseSecondHalf => 3;
internal static UntypedInt _Sorted => 4;
internal static UntypedInt _Dither => 5;
internal static UntypedInt _NMode => 6;

partial struct testingData {
    internal @string desc;
    internal ж<testing.T> t;
    internal slice<nint> data;
    internal nint maxswap; // number of swaps allowed
    internal nint ncmp, nswap;
}

internal static nint Len⁔(/*this*/ ref testingData d) { return len(d.data); }
internal static bool Less⁔(/*this*/ ref testingData d, nint i, nint j) {
    d.ncmp++;
    return d.data[i] < d.data[j];
}
internal static void Swap⁔(/*this*/ ref testingData d, nint i, nint j) {
    if (d.nswap >= d.maxswap) {
        d.t.Fatalf("%s: used %d swaps sorting slice of %d", d.desc, d.nswap, len(d.data));
    }
    d.nswap++;
    (d.data[i], d.data[j]) = (d.data[j], d.data[i]);
}

internal static nint lg(nint n) {
    nint i = 0;
    while (((nint)1).Lsh((nuint)i) < n) {
        i++;
    }
    return i;
}

internal static void testBentleyMcIlroy(ж<testing.T> t, Action<sort.Interface> sort, Func<nint, nint> maxswap) {
    var sizes = slice<nint>([100, 1023, 1024, 1025]);
    if (testing.Short()) {
        sizes = [100, 127, 128, 129];
    }
    var dists = slice<@string>(["sawtooth", "rand", "stagger", "plateau", "shuffle"]);
    var modes = slice<@string>(["copy", "reverse", "reverse1", "reverse2", "sort", "dither"]);
    array<nint> tmp1 = new(1025), tmp2 = new(1025);
    foreach (var (_, n) in range(sizes)) {
        for (nint m = 1; m < 2 * n; m *= 2) {
            for (nint dist = 0; dist < _NDist; dist++) {
                nint j = 0;
                nint k = 1;
                var data = tmp1.slice(0, n);
                for (nint i = 0; i < n; i++) {
                    switch (dist) {
                    case var ᴛ when ᴛ == _Sawtooth: {
                        data[i] = rem(i, m);
                        break;
                    }
                    case var ᴛ when ᴛ == _Rand: {
                        data[i] = rand.IntN(m);
                        break;
                    }
                    case var ᴛ when ᴛ == _Stagger: {
                        data[i] = rem((i * m + i), n);
                        break;
                    }
                    case var ᴛ when ᴛ == _Plateau: {
                        data[i] = min(i, m);
                        break;
                    }
                    case var ᴛ when ᴛ == _Shuffle: {
                        if (rand.IntN(m) != 0) {
                            j += 2;
                            data[i] = j;
                        } else {
                            k += 2;
                            data[i] = k;
                        }
                        break;
                    }}
                }

                var mdata = tmp2.slice(0, n);
                for (nint mode = 0; mode < _NMode; mode++) {
                    switch (mode) {
                    case var ᴛ when ᴛ == _Copy: {
                        for (nint i = 0; i < n; i++) {
                            mdata[i] = data[i];
                        }
                        break;
                    }
                    case var ᴛ when ᴛ == _Reverse: {
                        for (nint i = 0; i < n; i++) {
                            mdata[i] = data[n - i - 1];
                        }
                        break;
                    }
                    case var ᴛ when ᴛ == _ReverseFirstHalf: {
                        for (nint i = 0; i < n / 2; i++) {
                            mdata[i] = data[n / 2 - i - 1];
                        }
                        for (nint i = n / 2; i < n; i++) {
                            mdata[i] = data[i];
                        }
                        break;
                    }
                    case var ᴛ when ᴛ == _ReverseSecondHalf: {
                        for (nint i = 0; i < n / 2; i++) {
                            mdata[i] = data[i];
                        }
                        for (nint i = n / 2; i < n; i++) {
                            mdata[i] = data[n - (i - n / 2) - 1];
                        }
                        break;
                    }
                    case var ᴛ when ᴛ == _Sorted: {
                        for (nint i = 0; i < n; i++) {
                            mdata[i] = data[i];
                        }
                        // Ints is known to be correct
                        // because mode Sort runs after mode _Copy.
                        Ints(mdata);
                        break;
                    }
                    case var ᴛ when ᴛ == _Dither: {
                        for (nint i = 0; i < n; i++) {
                            mdata[i] = data[i] + i % 5;
                        }
                        break;
                    }}

                    ref var desc = ref heap<@string>(fmt.Sprintf("n=%d m=%d dist=%s mode=%s"u8, n, m, dists[dist], modes[mode]), out var Ꮡdesc);
                    var d = Ꮡ(new testingData(desc: desc, t: t, data: mdata.slice(0, n), maxswap: maxswap(n)));
                    sort(new sort_test_package.testingDataжInterface(d));
                    // Uncomment if you are trying to improve the number of compares/swaps.
                    //t.Logf("%s: ncmp=%d, nswp=%d", desc, d.ncmp, d.nswap)

                    // If we were testing C qsort, we'd have to make a copy
                    // of the slice and sort it ourselves and then compare
                    // x against it, to ensure that qsort was only permuting
                    // the data, not (for example) overwriting it with zeros.
                    //
                    // In go, we don't have to be so paranoid: since the only
                    // mutating method Sort can call is TestingData.swap,
                    // it suffices here just to check that the final slice is sorted.
                    if (!IntsAreSorted(mdata)) {
                        t.Fatalf("%s: ints not sorted\n\t%v", desc, mdata);
                    }
                }
            }
        }
    }
}

public static void TestSortBM(ж<testing.T> t) {
    testBentleyMcIlroy(t, Sort, [GoFunc("TestSortBM.func1")] (nint n) => n * lg(n) * 12 / 10);
}

public static void TestHeapsortBM(ж<testing.T> t) {
    testBentleyMcIlroy(t, sort_internal_test_package.Heapsort, [GoFunc("TestHeapsortBM.func1")] (nint n) => n * lg(n) * 12 / 10);
}

public static void TestStableBM(ж<testing.T> t) {
    testBentleyMcIlroy(t, Stable, [GoFunc("TestStableBM.func1")] (nint n) => n * lg(n) * lg(n) / 3);
}

// This is based on the "antiquicksort" implementation by M. Douglas McIlroy.
// See https://www.cs.dartmouth.edu/~doug/mdmspe.pdf for more info.
partial struct adversaryTestingData {
    internal ж<testing.T> t;
    internal slice<nint> data; // item values, initialized to special gas value and changed by Less
    internal nint maxcmp;      // number of comparisons allowed
    internal nint ncmp;        // number of comparisons (calls to Less)
    internal nint nsolid;      // number of elements that have been set to non-gas values
    internal nint candidate;   // guess at current pivot
    internal nint gas;         // special value for unset elements, higher than everything else
}

internal static nint Len⁔(/*this*/ ref adversaryTestingData d) { return len(d.data); }

internal static bool Less⁔(/*this*/ ref adversaryTestingData d, nint i, nint j) {
    if (d.ncmp >= d.maxcmp) {
        d.t.Fatalf("used %d comparisons sorting adversary data with size %d", d.ncmp, len(d.data));
    }
    d.ncmp++;

    if (d.data[i] == d.gas && d.data[j] == d.gas) {
        if (i == d.candidate) {
            // freeze i
            d.data[i] = d.nsolid;
            d.nsolid++;
        } else {
            // freeze j
            d.data[j] = d.nsolid;
            d.nsolid++;
        }
    }

    if (d.data[i] == d.gas) {
        d.candidate = i;
    } else if (d.data[j] == d.gas) {
        d.candidate = j;
    }

    return d.data[i] < d.data[j];
}

internal static void Swap⁔(/*this*/ ref adversaryTestingData d, nint i, nint j) {
    (d.data[i], d.data[j]) = (d.data[j], d.data[i]);
}

internal static ж<adversaryTestingData> newAdversaryTestingData(ж<testing.T> t, nint size, nint maxcmp) {
    ref var gas = ref heap<nint>(size - 1, out var Ꮡgas);
    var data = new slice<nint>(size);
    for (nint i = 0; i < size; i++) {
        data[i] = gas;
    }
    return Ꮡ(new adversaryTestingData(t: t, data: data, maxcmp: maxcmp, gas: gas));
}

public static void TestAdversary(ж<testing.T> t) {
    const nint size = 10000;           // large enough to distinguish between O(n^2) and O(n*log(n))
    nint maxcmp = size * lg(size) * 4; // the factor 4 was found by trial and error
    var d = newAdversaryTestingData(t, size, maxcmp);
    Sort(new sort_test_package.adversaryTestingDataжInterface(d)); // This should degenerate to heapsort.
    // Check data is fully populated and sorted.
    foreach (var (i, v) in range(d.data)) {
        if (v != i) {
            t.Fatalf("adversary data not fully sorted");
        }
    }
}

public static void TestStableInts(ж<testing.T> t) {
    var data = ints.Clone();
    Stable((sort.IntSlice)(data[0..]));
    if (!IntsAreSorted(data[0..])) {
        t.Errorf("nsorted %v\n   got %v", ints.Clone(), data.Clone());
    }
}

partial struct intPairsᴛ1 /*dyn*/ {
    internal nint a, b;
}

partial struct intPairs /*[]intPairsᴛ1*/;

// IntPairs compare on a only.
internal static nint Len⁔(/*this*/ intPairs d) { return len(d); }
internal static bool Less⁔(/*this*/ intPairs d, nint i, nint j) { return d[i].a < d[j].a; }
internal static void Swap⁔(/*this*/ intPairs d, nint i, nint j) { (d[i], d[j]) = (d[j], d[i]); }

// Record initial order in B.
internal static void initB⁔(/*this*/ intPairs d) {
    foreach (var i in range(len(d))) {
        d[i].b = i;
    }
}

// InOrder checks if a-equal elements were not reordered.
internal static bool inOrder⁔(/*this*/ intPairs d) {
    nint lastA = -1;
    nint lastB = 0;
    for (nint i = 0; i < len(d); i++) {
        if (lastA != d[i].a) {
            lastA = d[i].a;
            lastB = d[i].b;
            continue;
        }
        if (d[i].b <= lastB) {
            return false;
        }
        lastB = d[i].b;
    }
    return true;
}

public static void TestStability(ж<testing.T> t) {
    nint n = 100000;
    nint m = 1000;
    if (testing.Short()) {
        (n, m) = (1000, 100);
    }
    var data = new intPairs(n);

    // random distribution
    for (nint i = 0; i < len(data); i++) {
        data[i].a = rand.IntN(m);
    }
    if (IsSorted(data)) {
        t.Fatalf("terrible rand.rand");
    }
    data.initB();
    Stable(data);
    if (!IsSorted(data)) {
        t.Errorf("Stable didn't sort %d ints", n);
    }
    if (!data.inOrder()) {
        t.Errorf("Stable wasn't stable on %d ints", n);
    }

    // already sorted
    data.initB();
    Stable(data);
    if (!IsSorted(data)) {
        t.Errorf("Stable shuffled sorted %d ints (order)", n);
    }
    if (!data.inOrder()) {
        t.Errorf("Stable shuffled sorted %d ints (stability)", n);
    }

    // sorted reversed
    for (nint i = 0; i < len(data); i++) {
        data[i].a = len(data) - i;
    }
    data.initB();
    Stable(data);
    if (!IsSorted(data)) {
        t.Errorf("Stable didn't sort %d ints", n);
    }
    if (!data.inOrder()) {
        t.Errorf("Stable wasn't stable on %d ints", n);
    }
}

internal static slice<nint> countOpsSizes = [100, 300, 1000, 3000, 10000, 30000, 100000, 300000, 1000000];

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object countingSkippedAsNonˢ = (@string)"Counting skipped as non-verbose mode."u8;

internal static void countOps(ж<testing.T> t, Action<sort.Interface> algo, @string name) {
    var sizes = countOpsSizes;
    if (testing.Short()) {
        sizes = sizes[..5];
    }
    if (!testing.Verbose()) {
        t.Skip(countingSkippedAsNonˢ);
    }
    foreach (var (_, n) in range(sizes)) {
        ref var td = ref heap<testingData>(new testingData(
            desc: name,
            t: t,
            data: new slice<nint>(n),
            maxswap: (nint)(2147483648L - 1)
        ), out var Ꮡtd);
        for (nint i = 0; i < n; i++) {
            var evalᴛ1 = rand.IntN(n / 5);
            td.data[i] = evalᴛ1;
        }
        algo(new sort_test_package.testingDataжInterface(Ꮡtd));
        t.Logf("%s %8d elements: %11d Swap, %10d Less", name, n, td.nswap, td.ncmp);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string stableˢ => ref stableˢᵇ;
private static readonly @string stableˢᵇ = "Stable"u8;

public static void TestCountStableOps(ж<testing.T> t) { countOps(t, Stable, stableˢ); }
// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string sortˢ => ref sortˢᵇ;
private static readonly @string sortˢᵇ = "Sort  "u8;

public static void TestCountSortOps(ж<testing.T> t) { countOps(t, Sort, sortˢ); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string raceˢ => ref raceˢᵇ;
private static readonly @string raceˢᵇ = "-race"u8;
internal static readonly object skippingSlowBenchmarkOnˢ = (@string)"skipping slow benchmark on race builder"u8;

internal static void bench(ж<testing.B> Ꮡb, nint size, Action<sort.Interface> algo, @string name) {
    ref var b = ref Ꮡb.DerefOrNull();

    if (strings.HasSuffix(testenv.Builder(), raceˢ) && size > 10000) {
        Ꮡb.Skip(skippingSlowBenchmarkOnˢ);
    }
    b.StopTimer();
    var data = new intPairs(size);
    var x = ~(uint32)0;
    for (nint i = 0; i < b.N; i++) {
        for (nint n = size - 3; n <= size + 3; n++) {
            for (nint iΔ1 = 0; iΔ1 < len(data); iΔ1++) {
                x += x;
                x ^= (uint32)(1);
                if ((int32)x < 0) {
                    x ^= (uint32)(0x88888eefU);
                }
                data[iΔ1].a = (nint)(x % (uint32)(n / 5));
            }
            data.initB();
            b.StartTimer();
            algo(data);
            b.StopTimer();
            if (!IsSorted(data)) {
                Ꮡb.Errorf("%s did not sort %d ints", name, n);
            }
            if (name == "Stable"u8 && !data.inOrder()) {
                Ꮡb.Errorf("%s unstable on %d ints", name, n);
            }
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string sortˢ2 => ref sortˢ2ᵇ;
private static readonly @string sortˢ2ᵇ = "Sort"u8;

public static void BenchmarkSort1e2(ж<testing.B> b) { bench(b, 100, Sort, sortˢ2); }
public static void BenchmarkStable1e2(ж<testing.B> b) { bench(b, 100, Stable, stableˢ); }
public static void BenchmarkSort1e4(ж<testing.B> b) { bench(b, 10000, Sort, sortˢ2); }
public static void BenchmarkStable1e4(ж<testing.B> b) { bench(b, 10000, Stable, stableˢ); }
public static void BenchmarkSort1e6(ж<testing.B> b) { bench(b, 1000000, Sort, sortˢ2); }
public static void BenchmarkStable1e6(ж<testing.B> b) { bench(b, 1000000, Stable, stableˢ); }

} // end sort_test_package
