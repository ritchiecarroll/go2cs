// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp;

using errors = errors_package;
using fmt = fmt_package;
using math = math_package;
using reflect = reflect_package;
using time = time_package;
using cmp = go.github.com.google.go_cmp.cmp_package;
using go.github.com.google.go_cmp;
using ꓸꓸꓸany = variadic<any>;

partial class cmpopts_package {

internal static bool equateAlways(any _Δp0, any _Δp1) { return true; }

public static partial cmp.Option EquateEmpty() {
    return cmp.FilterValues(isEmpty, cmp.Comparer(equateAlways));
}

internal static bool isEmpty(any x, any y) {
    var (vx, vy) = (reflect.ValueOf(x), reflect.ValueOf(y));
    return (x != nil && y != nil && AreEqual(vx.Type(), vy.Type())) && (vx.Kind() == reflect.Slice || vx.Kind() == reflect.Map) && (vx.Len() == 0 && vy.Len() == 0);
}

public static cmp.Option EquateApprox(float64 fraction, float64 margin) {
    if (margin < 0D || fraction < 0D || math.IsNaN(margin) || math.IsNaN(fraction)) {
        throw panic("margin or fraction must be a non-negative number");
    }
    var a = new approximator(fraction, margin);
    var aʗ1 = a;
    var evalᴛ1 = cmp.FilterValues(areRealF64s, cmp.Comparer([GoWrapper("approximator.compareF64-fm")] (float64 p1, float64 p2) => aʗ1.compareF64(p1, p2)));
    var aʗ2 = a;
    return new cmp_OptionsᴠOption(new cmp.Options(new cmp.Option[]{evalᴛ1, cmp.FilterValues(areRealF32s, cmp.Comparer([GoWrapper("approximator.compareF32-fm")] (float32 p1, float32 p2) => aʗ2.compareF32(p1, p2)))
    }.slice()));
}

partial struct approximator {
    internal float64 frac, marg;
}

internal static bool areRealF64s(float64 x, float64 y) {
    return !math.IsNaN(x) && !math.IsNaN(y) && !math.IsInf(x, 0) && !math.IsInf(y, 0);
}
internal static bool areRealF32s(float32 x, float32 y) {
    return areRealF64s((float64)x, (float64)y);
}
internal static bool compareF64⁔(/*this*/ approximator a, float64 x, float64 y) {
    var relMarg = a.frac * math.Min(math.Abs(x), math.Abs(y));
    return math.Abs(x - y) <= math.Max(a.marg, relMarg);
}
internal static bool compareF32⁔(/*this*/ approximator a, float32 x, float32 y) {
    return a.compareF64((float64)x, (float64)y);
}

public static cmp.Option EquateNaNs() {
    return new cmp_OptionsᴠOption(new cmp.Options(new cmp.Option[]{cmp.FilterValues(areNaNsF64s, cmp.Comparer(equateAlways)), cmp.FilterValues(areNaNsF32s, cmp.Comparer(equateAlways))
    }.slice()));
}

internal static bool areNaNsF64s(float64 x, float64 y) {
    return math.IsNaN(x) && math.IsNaN(y);
}
internal static bool areNaNsF32s(float32 x, float32 y) {
    return areNaNsF64s((float64)x, (float64)y);
}

public static cmp.Option EquateApproxTime(time.Duration margin) {
    if (margin < 0) {
        throw panic("margin must be a non-negative number");
    }
    var a = new timeApproximator(margin);
    var aʗ1 = a;
    return cmp.FilterValues(areNonZeroTimes, cmp.Comparer([GoWrapper("timeApproximator.compare-fm")] (time.Time p1, time.Time p2) => aʗ1.compare(p1, p2)));
}

internal static bool areNonZeroTimes(time.Time x, time.Time y) {
    return !x.IsZero() && !y.IsZero();
}

partial struct timeApproximator {
    internal time.Duration margin;
}

internal static bool compare⁔(/*this*/ timeApproximator a, time.Time x, time.Time y) {
    if (x.After(y)) {
        (x, y) = (y, x);
    }
    return !x.Add(a.margin).Before(y);
}

public static readonly ж<anyError> ᏑAnyError = new StaticBox<anyError>(default(anyError));
public static ref anyError AnyError => ref ((StaticBox<anyError>)ᏑAnyError).ValueSlot;

public partial struct anyError {
}

internal static @string Error⁔(/*this*/ anyError _) { return "any error"; }
internal static bool Is⁔(/*this*/ anyError _, error err) { return err != nil; }

public static partial cmp.Option EquateErrors() {
    return cmp.FilterValues(areConcreteErrors, cmp.Comparer(compareErrors));
}

internal static bool areConcreteErrors(any x, any y) {
    var (_, ok1) = x._<error>(ᐧ);
    var (_, ok2) = y._<error>(ᐧ);
    return ok1 && ok2;
}

internal static bool compareErrors(any x, any y) {
    var xe = x._<error>();
    var ye = y._<error>();
    return errors.Is(xe, ye) || errors.Is(ye, xe);
}

public static cmp.Option EquateComparable(params ꓸꓸꓸany typsʗp) {
    var typs = typsʗp.sslice();

    var types = new typesFilter(0);
    foreach (var (_, typ) in range(typs)) {
        var t = reflect.TypeOf(typ);
        switch (ᐧ) {
        case {} when !t.Comparable(): {
            throw panic(fmt.Sprintf("%T is not a comparable Go type"u8, typ));
            break;
        }
        case {} when types[t]: {
            throw panic(fmt.Sprintf("%T is already specified"u8, typ));
            break;
        }
        default: {
            types[t] = true;
            break;
        }}

    }
    var typesʗ1 = types;
    return cmp.FilterPath([GoWrapper("typesFilter.filter-fm")] (cmp.Path p1) => typesʗ1.filter(p1), cmp.Comparer(equateAny));
}

partial struct typesFilter /*map[reflect.Type, bool]*/;

internal static partial bool filter⁔(/*this*/ typesFilter tf, cmp.Path p) { return tf[p.Last().Type()]; }

internal static bool equateAny(any x, any y) { return AreEqual(x, y); }

} // end cmpopts_package
