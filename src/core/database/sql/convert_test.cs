// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.database;

using driver = go.database.sql.driver_package;
using fmt = fmt_package;
using asan = @internal.asan_package;
using reflect = reflect_package;
using runtime = runtime_package;
using strings = strings_package;
using sync = sync_package;
using testing = testing_package;
using time = time_package;
using @internal;
using go.database.sql;
using static go.database.sql_package;
using ꓸꓸꓸany = variadic<any>;

partial class sql_internal_test_package {

internal static time.Time someTime = time.Unix(123, 0);
internal static readonly ж<int64> Ꮡanswer = new StaticBox<int64>(42);
internal static ref int64 answer => ref ((StaticBox<int64>)Ꮡanswer).ValueSlot;

internal partial struct userDefined /*num:float64*/;

internal partial struct userDefinedSlice /*[]nint*/;

internal partial struct userDefinedString /*@string*/;

internal partial struct conversionTest {
    internal any s, d; // source and destination
    // following are used if they're non-zero
    internal int64 wantint;
    internal uint64 wantuint;
    internal @string wantstr;
    internal slice<byte> wantbytes;
    internal global::go.database.sql_package.RawBytes wantraw;
    internal float32 wantf32;
    internal float64 wantf64;
    internal time.Time wanttime;
    internal bool wantbool; // used if d is of type *bool
    internal @string wanterr;
    internal any wantiface;
    internal ж<int64> wantptr; // if non-nil, *d's pointed value must be equal to *wantptr
    internal bool wantnil;     // if true, *d must be *int64(nil)
    internal userDefined wantusrdef;
    internal userDefinedString wantusrstr;
}

// Target variables for scanning into.
internal static readonly ж<@string> Ꮡscanstr = new StaticBox<@string>(default(@string));
internal static ref @string scanstr => ref ((StaticBox<@string>)Ꮡscanstr).ValueSlot;
internal static readonly ж<slice<byte>> Ꮡscanbytes = new StaticBox<slice<byte>>(default(slice<byte>));
internal static ref slice<byte> scanbytes => ref ((StaticBox<slice<byte>>)Ꮡscanbytes).ValueSlot;
internal static readonly ж<global::go.database.sql_package.RawBytes> Ꮡscanraw = new StaticBox<global::go.database.sql_package.RawBytes>(default(global::go.database.sql_package.RawBytes));
internal static ref global::go.database.sql_package.RawBytes scanraw => ref ((StaticBox<global::go.database.sql_package.RawBytes>)Ꮡscanraw).ValueSlot;
internal static readonly ж<nint> Ꮡscanint = new StaticBox<nint>(default(nint));
internal static ref nint scanint => ref ((StaticBox<nint>)Ꮡscanint).ValueSlot;
internal static readonly ж<uint8> Ꮡscanuint8 = new StaticBox<uint8>(default(uint8));
internal static ref uint8 scanuint8 => ref ((StaticBox<uint8>)Ꮡscanuint8).ValueSlot;
internal static readonly ж<uint16> Ꮡscanuint16 = new StaticBox<uint16>(default(uint16));
internal static ref uint16 scanuint16 => ref ((StaticBox<uint16>)Ꮡscanuint16).ValueSlot;
internal static readonly ж<bool> Ꮡscanbool = new StaticBox<bool>(default(bool));
internal static ref bool scanbool => ref ((StaticBox<bool>)Ꮡscanbool).ValueSlot;
internal static readonly ж<float32> Ꮡscanf32 = new StaticBox<float32>(default(float32));
internal static ref float32 scanf32 => ref ((StaticBox<float32>)Ꮡscanf32).ValueSlot;
internal static readonly ж<float64> Ꮡscanf64 = new StaticBox<float64>(default(float64));
internal static ref float64 scanf64 => ref ((StaticBox<float64>)Ꮡscanf64).ValueSlot;
internal static readonly ж<time.Time> Ꮡscantime = new StaticBox<time.Time>(default(time.Time));
internal static ref time.Time scantime => ref ((StaticBox<time.Time>)Ꮡscantime).ValueSlot;
internal static readonly ж<ж<int64>> Ꮡscanptr = new StaticBox<ж<int64>>(default(ж<int64>));
internal static ref ж<int64> scanptr => ref ((StaticBox<ж<int64>>)Ꮡscanptr).ValueSlot;
internal static readonly ж<any> Ꮡscaniface = new StaticBox<any>(default(any));
internal static ref any scaniface => ref ((StaticBox<any>)Ꮡscaniface).ValueSlot;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string fooˢ => ref fooˢᵇ;
private static readonly @string fooˢᵇ = "foo"u8;
internal static ref readonly @string stringˢ => ref stringˢᵇ;
private static readonly @string stringˢᵇ = "string"u8;
internal static ref readonly @string hereˢ => ref hereˢᵇ;
private static readonly @string hereˢᵇ = "here"u8;
internal static readonly object trueˢ = (@string)"True"u8;
internal static readonly object trueˢ2 = (@string)"TRUE"u8;
internal static readonly object falseˢ = (@string)"false"u8;
internal static readonly object falseˢ2 = (@string)"FALSE"u8;
internal static readonly object yupˢ = (@string)"yup"u8;
internal static readonly object strˢ = (@string)"str"u8;

internal static slice<conversionTest> conversionTests() {
    // Return a fresh instance to test so "go test -count 2" works correctly.
    var evalᴛ1 = slice<byte>("byteslice"u8);
    var evalᴛ2 = time.Unix(1, 0);
    var evalᴛ3 = evalᴛ2.UTC();
    var evalᴛ4 = time.Unix(1453874597, 0);
    var evalᴛ5 = time.FixedZone(hereˢ, -3600 * 8);
    var evalᴛ6 = evalᴛ4.In(evalᴛ5);
    var evalᴛ7 = time.Unix(1, 2);
    var evalᴛ8 = evalᴛ7.UTC();
    var evalᴛ9 = new time.Time();
    var evalᴛ10 = time.Unix(1, 2);
    var evalᴛ11 = evalᴛ10.UTC();
    var evalᴛ12 = slice<byte>("1970-01-01T00:00:01.000000002Z"u8);
    var evalᴛ13 = time.Unix(1, 2);
    var evalᴛ14 = evalᴛ13.UTC();
    var evalᴛ15 = time.Unix(1, 2);
    var evalᴛ16 = evalᴛ15.UTC();
    var evalᴛ17 = slice<byte>("string"u8);
    var evalᴛ18 = slice<byte>("byteslice"u8);
    var evalᴛ19 = slice<byte>("byteslice"u8);
    var evalᴛ20 = slice<byte>("123"u8);
    var evalᴛ21 = slice<byte>("123"u8);
    var evalᴛ22 = slice<byte>("123"u8);
    var evalᴛ23 = slice<byte>("123"u8);
    var evalᴛ24 = slice<byte>("123"u8);
    var evalᴛ25 = slice<byte>("123"u8);
    var evalᴛ26 = slice<byte>("123"u8);
    var evalᴛ27 = slice<byte>("1.5"u8);
    var evalᴛ28 = slice<byte>("byteslice"u8);
    var evalᴛ29 = ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"byteslice"u8));
    var evalᴛ30 = ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"string"u8));
    var evalᴛ31 = ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"123"u8));
    var evalᴛ32 = ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"123"u8));
    var evalᴛ33 = ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"123"u8));
    var evalᴛ34 = ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"123"u8));
    var evalᴛ35 = ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"123"u8));
    var evalᴛ36 = ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"123"u8));
    var evalᴛ37 = ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"123"u8));
    var evalᴛ38 = ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"1.5"u8));
    var evalᴛ39 = time.Unix(2, 5);
    var evalᴛ40 = evalᴛ39.UTC();
    return slice<conversionTest>([
        // Exact conversions (destination pointer type matches source type)
        new(s: fooˢ, d: Ꮡscanstr, wantstr: "foo"),
        new(s: (nint)123, d: Ꮡscanint, wantint: 123),
        new(s: someTime, d: Ꮡscantime, wanttime: someTime),

        // To strings
        new(s: stringˢ, d: Ꮡscanstr, wantstr: "string"),
        new(s: evalᴛ1, d: Ꮡscanstr, wantstr: "byteslice"),
        new(s: (nint)123, d: Ꮡscanstr, wantstr: "123"),
        new(s: (int8)123, d: Ꮡscanstr, wantstr: "123"),
        new(s: (int64)123, d: Ꮡscanstr, wantstr: "123"),
        new(s: (uint8)123, d: Ꮡscanstr, wantstr: "123"),
        new(s: (uint16)123, d: Ꮡscanstr, wantstr: "123"),
        new(s: (uint32)123, d: Ꮡscanstr, wantstr: "123"),
        new(s: (uint64)123, d: Ꮡscanstr, wantstr: "123"),
        new(s: 1.5D, d: Ꮡscanstr, wantstr: "1.5"),

        // From time.Time:
        new(s: evalᴛ3, d: Ꮡscanstr, wantstr: "1970-01-01T00:00:01Z"),
        new(s: evalᴛ6, d: Ꮡscanstr, wantstr: "2016-01-26T22:03:17-08:00"),
        new(s: evalᴛ8, d: Ꮡscanstr, wantstr: "1970-01-01T00:00:01.000000002Z"),
        new(s: evalᴛ9, d: Ꮡscanstr, wantstr: "0001-01-01T00:00:00Z"),
        new(s: evalᴛ11, d: Ꮡscanbytes, wantbytes: evalᴛ12),
        new(s: evalᴛ14, d: Ꮡscaniface, wantiface: evalᴛ16),

        // To []byte
        new(s: default, d: Ꮡscanbytes, wantbytes: default),
        new(s: stringˢ, d: Ꮡscanbytes, wantbytes: evalᴛ17),
        new(s: evalᴛ18, d: Ꮡscanbytes, wantbytes: evalᴛ19),
        new(s: (nint)123, d: Ꮡscanbytes, wantbytes: evalᴛ20),
        new(s: (int8)123, d: Ꮡscanbytes, wantbytes: evalᴛ21),
        new(s: (int64)123, d: Ꮡscanbytes, wantbytes: evalᴛ22),
        new(s: (uint8)123, d: Ꮡscanbytes, wantbytes: evalᴛ23),
        new(s: (uint16)123, d: Ꮡscanbytes, wantbytes: evalᴛ24),
        new(s: (uint32)123, d: Ꮡscanbytes, wantbytes: evalᴛ25),
        new(s: (uint64)123, d: Ꮡscanbytes, wantbytes: evalᴛ26),
        new(s: 1.5D, d: Ꮡscanbytes, wantbytes: evalᴛ27),

        // To RawBytes
        new(s: default, d: Ꮡscanraw, wantraw: default),
        new(s: evalᴛ28, d: Ꮡscanraw, wantraw: evalᴛ29),
        new(s: stringˢ, d: Ꮡscanraw, wantraw: evalᴛ30),
        new(s: (nint)123, d: Ꮡscanraw, wantraw: evalᴛ31),
        new(s: (int8)123, d: Ꮡscanraw, wantraw: evalᴛ32),
        new(s: (int64)123, d: Ꮡscanraw, wantraw: evalᴛ33),
        new(s: (uint8)123, d: Ꮡscanraw, wantraw: evalᴛ34),
        new(s: (uint16)123, d: Ꮡscanraw, wantraw: evalᴛ35),
        new(s: (uint32)123, d: Ꮡscanraw, wantraw: evalᴛ36),
        new(s: (uint64)123, d: Ꮡscanraw, wantraw: evalᴛ37),
        new(s: 1.5D, d: Ꮡscanraw, wantraw: evalᴛ38),
        // time.Time has been placed here to check that the RawBytes slice gets
        // correctly reset when calling time.Time.AppendFormat.
        new(s: evalᴛ40, d: Ꮡscanraw, wantraw: ((global::go.database.sql_package.RawBytes)slice<byte>((@string)"1970-01-01T00:00:02.000000005Z"u8))),

        // Strings to integers
        new(s: (@string)"255", d: Ꮡscanuint8, wantuint: 255),
        new(s: (@string)"256", d: Ꮡscanuint8, wanterr: "converting driver.Value type string (\"256\") to a uint8: value out of range"),
        new(s: (@string)"256", d: Ꮡscanuint16, wantuint: 256),
        new(s: (@string)"-1", d: Ꮡscanint, wantint: -1),
        new(s: fooˢ, d: Ꮡscanint, wanterr: "converting driver.Value type string (\"foo\") to a int: invalid syntax"),

        // int64 to smaller integers
        new(s: (int64)5, d: Ꮡscanuint8, wantuint: 5),
        new(s: (int64)256, d: Ꮡscanuint8, wanterr: "converting driver.Value type int64 (\"256\") to a uint8: value out of range"),
        new(s: (int64)256, d: Ꮡscanuint16, wantuint: 256),
        new(s: (int64)65536, d: Ꮡscanuint16, wanterr: "converting driver.Value type int64 (\"65536\") to a uint16: value out of range"),

        // True bools
        new(s: true, d: Ꮡscanbool, wantbool: true),
        new(s: trueˢ, d: Ꮡscanbool, wantbool: true),
        new(s: trueˢ2, d: Ꮡscanbool, wantbool: true),
        new(s: (@string)"1", d: Ꮡscanbool, wantbool: true),
        new(s: (nint)1, d: Ꮡscanbool, wantbool: true),
        new(s: (int64)1, d: Ꮡscanbool, wantbool: true),
        new(s: (uint16)1, d: Ꮡscanbool, wantbool: true),

        // False bools
        new(s: false, d: Ꮡscanbool, wantbool: false),
        new(s: falseˢ, d: Ꮡscanbool, wantbool: false),
        new(s: falseˢ2, d: Ꮡscanbool, wantbool: false),
        new(s: (@string)"0", d: Ꮡscanbool, wantbool: false),
        new(s: (nint)0, d: Ꮡscanbool, wantbool: false),
        new(s: (int64)0, d: Ꮡscanbool, wantbool: false),
        new(s: (uint16)0, d: Ꮡscanbool, wantbool: false),

        // Not bools
        new(s: yupˢ, d: Ꮡscanbool, wanterr: @"sql/driver: couldn't convert ""yup"" into type bool"),
        new(s: (nint)2, d: Ꮡscanbool, wanterr: @"sql/driver: couldn't convert 2 into type bool"),

        // Floats
        new(s: (float64)1.5D, d: Ꮡscanf64, wantf64: (float64)1.5D),
        new(s: (int64)1, d: Ꮡscanf64, wantf64: (float64)1D),
        new(s: (float64)1.5D, d: Ꮡscanf32, wantf32: (float32)1.5F),
        new(s: (@string)"1.5", d: Ꮡscanf32, wantf32: (float32)1.5F),
        new(s: (@string)"1.5", d: Ꮡscanf64, wantf64: (float64)1.5D),

        // Pointers
        new(s: ((any)default), d: Ꮡscanptr, wantnil: true),
        new(s: (int64)42, d: Ꮡscanptr, wantptr: Ꮡanswer),

        // To interface{}
        new(s: (float64)1.5D, d: Ꮡscaniface, wantiface: (float64)1.5D),
        new(s: (int64)1, d: Ꮡscaniface, wantiface: (int64)1),
        new(s: strˢ, d: Ꮡscaniface, wantiface: strˢ),
        new(s: slice<byte>("byteslice"u8), d: Ꮡscaniface, wantiface: slice<byte>("byteslice"u8)),
        new(s: true, d: Ꮡscaniface, wantiface: true),
        new(s: default, d: Ꮡscaniface),
        new(s: slice<byte>(default), d: Ꮡscaniface, wantiface: slice<byte>(default)),

        // To a user-defined type
        new(s: 1.5D, d: @new<userDefined>(), wantusrdef: 1.5D),
        new(s: (int64)123, d: @new<userDefined>(), wantusrdef: 123D),
        new(s: (@string)"1.5", d: @new<userDefined>(), wantusrdef: 1.5D),
        new(s: slice<byte>([1, 2, 3]), d: @new<userDefinedSlice>(), wanterr: @"unsupported Scan, storing driver.Value type []uint8 into type *sql.userDefinedSlice"),
        new(s: strˢ, d: @new<userDefinedString>(), wantusrstr: (@string)"str"),

        // Other errors
        new(s: complex(1D, 2D), d: Ꮡscanstr, wanterr: @"unsupported Scan, storing driver.Value type complex128 into type *string")
    ]);
}

internal static any intPtrValue(any intptr) {
    return reflect.Indirect(reflect.Indirect(reflect.ValueOf(intptr))).Int();
}

internal static int64 intValue(any intptr) {
    return reflect.Indirect(reflect.ValueOf(intptr)).Int();
}

internal static uint64 uintValue(any intptr) {
    return reflect.Indirect(reflect.ValueOf(intptr)).Uint();
}

internal static float64 float64Value(any ptr) {
    return (ptr._<ж<float64>>()).Value;
}

internal static float32 float32Value(any ptr) {
    return (ptr._<ж<float32>>()).Value;
}

internal static time.Time timeValue(any ptr) {
    return (ptr._<ж<time.Time>>()).Value;
}

public static void TestConversions(ж<testing.T> t) {
    foreach (var (n, vᴛ1) in range(conversionTests())) {
        ref var ct = ref heap(new conversionTest(), out var Ꮡct);
        ct = vᴛ1;

        var err = convertAssign(ct.d, ct.s);
        @string errstr = ""u8;
        if (err != nil) {
            errstr = err.Error();
        }
        var ctʗ1 = ct;
        [GoFunc("TestConversions.func1")] void errf(@string format, params ꓸꓸꓸany argsʗp) {
            var args = argsʗp;
            @string @base = fmt.Sprintf("convertAssign #%d: for %v (%T) -> %T, "u8, n, ctʗ1.s, ctʗ1.s, ctʗ1.d);
            t.Errorf(@base + format, args.ꓸꓸꓸ);
        }
        if (errstr != ct.wanterr) {
            errf("got error %q, want error %q", errstr, ct.wanterr);
        }
        if (ct.wantstr != ""u8 && ct.wantstr != scanstr) {
            errf("want string %q, got %q", ct.wantstr, scanstr);
        }
        if (ct.wantbytes != nil && ((sstring)ct.wantbytes) != ((sstring)scanbytes)) {
            errf("want byte %q, got %q", ct.wantbytes, scanbytes);
        }
        if (ct.wantraw != nil && ((@string)(slice<byte>)ct.wantraw) != ((@string)(slice<byte>)scanraw)) {
            errf("want RawBytes %q, got %q", ct.wantraw, scanraw);
        }
        if (ct.wantint != 0 && ct.wantint != intValue(ct.d)) {
            var evalᴛ1 = intValue(ct.d);
            errf("want int %d, got %d", ct.wantint, evalᴛ1);
        }
        if (ct.wantuint != 0 && ct.wantuint != uintValue(ct.d)) {
            var evalᴛ2 = uintValue(ct.d);
            errf("want uint %d, got %d", ct.wantuint, evalᴛ2);
        }
        if (ct.wantf32 != 0F && ct.wantf32 != float32Value(ct.d)) {
            var evalᴛ3 = float32Value(ct.d);
            errf("want float32 %v, got %v", ct.wantf32, evalᴛ3);
        }
        if (ct.wantf64 != 0D && ct.wantf64 != float64Value(ct.d)) {
            var evalᴛ4 = float64Value(ct.d);
            errf("want float32 %v, got %v", ct.wantf64, evalᴛ4);
        }
        var (bp, boolTest) = ct.d._<ж<bool>>(ᐧ); if (boolTest && bp.Value != ct.wantbool && ct.wanterr == ""u8) {
            errf("want bool %v, got %v", ct.wantbool, bp.Value);
        }
        if (!ct.wanttime.IsZero() && !ct.wanttime.Equal(timeValue(ct.d))) {
            var evalᴛ5 = timeValue(ct.d);
            errf("want time %v, got %v", ct.wanttime, evalᴛ5);
        }
        if (ct.wantnil && ct.d._<ж<ж<int64>>>().ValueSlot != nil) {
            errf("want nil, got %v", intPtrValue(ct.d));
        }
        if (ct.wantptr != nil) {
            if (ct.d._<ж<ж<int64>>>().ValueSlot == nil) {
                errf("want pointer to %v, got nil", ct.wantptr.Value);
            } else {
                var evalᴛ6 = intPtrValue(ct.d);
                if (!AreEqual(ct.wantptr.Value, evalᴛ6)) {
                    var evalᴛ7 = intPtrValue(ct.d);
                    errf("want pointer to %v, got %v", ct.wantptr.Value, evalᴛ7);
                }
            }
        }
        var (ifptr, ok) = ct.d._<ж<any>>(ᐧ); if (ok) {
            if (!reflect.DeepEqual(ct.wantiface, scaniface)) {
                errf("want interface %#v, got %#v", ct.wantiface, scaniface);
                continue;
            }
            var (srcBytes, okΔ1) = ct.s._<slice<byte>>(ᐧ); if (okΔ1) {
                var dstBytes = (ifptr.ValueSlot)._<slice<byte>>();
                if (len(srcBytes) > 0 && Ꮡelem(dstBytes, 0) == Ꮡelem(srcBytes, 0)) {
                    errf("copy into interface{} didn't copy []byte data");
                }
            }
        }
        if (ct.wantusrdef != 0D && ct.wantusrdef != ct.d._<ж<userDefined>>().Value) {
            errf("want userDefined %f, got %f", ct.wantusrdef, ct.d._<ж<userDefined>>().Value);
        }
        if (len(ct.wantusrstr) != 0 && ct.wantusrstr != ct.d._<ж<userDefinedString>>().Value) {
            errf("want userDefined %q, got %q", ct.wantusrstr, ct.d._<ж<userDefinedString>>().Value);
        }
    }
}

public static void TestNullString(ж<testing.T> t) {
    ref var ns = ref heap(new global::go.database.sql_package.NullString(), out var Ꮡns);
    convertAssign(Ꮡns, slice<byte>("foo"u8));
    if (!ns.Valid) {
        t.Errorf("expecting not null");
    }
    if (ns.String != "foo"u8) {
        t.Errorf("expecting foo; got %q", ns.String);
    }
    convertAssign(Ꮡns, default);
    if (ns.Valid) {
        t.Errorf("expecting null on nil");
    }
    if (ns.String != ""u8) {
        t.Errorf("expecting blank on nil; got %q", ns.String);
    }
}

internal partial struct valueConverterTest {
    internal driver.ValueConverter c;
    internal any @in, @out;
    internal @string err;
}

internal static slice<valueConverterTest> valueConverterTests = [
    new(driver.DefaultParameterConverter, new NullString("hi", true), (@string)"hi", ""),
    new(driver.DefaultParameterConverter, new NullString("", false), default, "")
];

public static void TestValueConverters(ж<testing.T> t) {
    foreach (var (i, tt) in range(valueConverterTests)) {
        var (@out, err) = tt.c.ConvertValue(tt.@in);
        @string goterr = ""u8;
        if (err != nil) {
            goterr = err.Error();
        }
        if (goterr != tt.err) {
            t.Errorf("test %d: %T(%T(%v)) error = %q; want error = %q",
                i, tt.c, tt.@in, tt.@in, goterr, tt.err);
        }
        if (tt.err != ""u8) {
            continue;
        }
        if (!reflect.DeepEqual(@out, tt.@out)) {
            t.Errorf("test %d: %T(%T(%v)) = %v (%T); want %v (%T)",
                i, tt.c, tt.@in, tt.@in, @out, @out, tt.@out, tt.@out);
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object testAllocatesMoreWithˢ = (@string)"test allocates more with -asan; see #70079"u8;

internal partial struct TestRawBytesAllocs_type /*dyn*/ {
    internal @string name;
    internal any @in;
    internal @string want;
}

// Tests that assigning to RawBytes doesn't allocate (and also works).
public static void TestRawBytesAllocs(ж<testing.T> t) {
    slice<TestRawBytesAllocs_type> tests = slice<TestRawBytesAllocs_type>([
        new("uint64", (uint64)12345678, "12345678"),
        new("uint32", (uint32)1234, "1234"),
        new("uint16", (uint16)12, "12"),
        new("uint8", (uint8)1, "1"),
        new("uint", (nuint)123, "123"),
        new("int", (nint)123, "123"),
        new("int8", (int8)1, "1"),
        new("int16", (int16)12, "12"),
        new("int32", (int32)1234, "1234"),
        new("int64", (int64)12345678, "12345678"),
        new("float32", (float32)1.5F, "1.5"),
        new("float64", (float64)64D, "64"),
        new("bool", false, "false"),
        new("time", time.Unix(2, 5).UTC(), "1970-01-01T00:00:02.000000005Z")
    ]);
    if (asan.Enabled) {
        t.Skip(testAllocatesMoreWithˢ);
    }

    ref var buf = ref heap<global::go.database.sql_package.RawBytes>(out var Ꮡbuf);
    var rows = Ꮡ(new Rows());
    var rowsʗ1 = rows;
    [GoFunc("TestRawBytesAllocs.func1")] void test(@string name, any @in, @string want) {
        var err = convertAssignRows(Ꮡbuf, @in, rowsʗ1); if (err != nil) {
            t.Fatalf("%s: convertAssign = %v", name, err);
        }
        var match = len(Ꮡbuf.ValueSlot) == len(want);
        if (match) {
            foreach (var (i, b) in range<byte>(Ꮡbuf.ValueSlot)) {
                if (want[i] != b) {
                    match = false;
                    break;
                }
            }
        }
        if (!match) {
            t.Fatalf("%s: got %q (len %d); want %q (len %d)", name, Ꮡbuf.ValueSlot, len(Ꮡbuf.ValueSlot), want, len(want));
        }
    }

    var rowsʗ2 = rows;
    var testʗ1 = test;
    var testsʗ1 = tests;
    var n = testing.AllocsPerRun(100, [GoFunc("TestRawBytesAllocs.func2")] () => {
        foreach (var (_, tt) in range(testsʗ1)) {
            rowsʗ2.raw = rowsʗ2.raw[..0];
            testʗ1(tt.name, tt.@in, tt.want);
        }
    });

    // The numbers below are only valid for 64-bit interface word sizes,
    // and gc. With 32-bit words there are more convT2E allocs, and
    // with gccgo, only pointers currently go in interface data.
    // So only care on amd64 gc for now.
    var measureAllocs = false;
    var exprᴛ1 = runtime.GOARCH;
    switch (ᐧ) {
    case {} when exprᴛ1 == "amd64"u8 || exprᴛ1 == "arm64"u8: {
        measureAllocs = runtime.Compiler == "gc";
        break;
    }}

    if (n > 0.5D && measureAllocs) {
        t.Fatalf("allocs = %v; want 0", n);
    }

    // This one involves a convT2E allocation, string -> interface{}
    var testʗ2 = test;
    n = testing.AllocsPerRun(100, [GoFunc("TestRawBytesAllocs.func3")] () => {
        testʗ2(stringˢ, fooˢ, fooˢ);
    });
    if (n > 1.5D && measureAllocs) {
        t.Fatalf("allocs = %v; want max 1", n);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object userDefinedBytesGotˢ = (@string)"userDefinedBytes got potentially dirty driver memory"u8;

internal partial struct TestUserDefinedBytes_userDefinedBytes /*[]byte*/;

// https://golang.org/issues/13905
public static void TestUserDefinedBytes(ж<testing.T> t) {
    ref var u = ref heap<TestUserDefinedBytes_userDefinedBytes>(out var Ꮡu);
    var v = slice<byte>("foo"u8);

    convertAssign(Ꮡu, v);
    if (Ꮡelem<byte>(u, 0) == Ꮡelem(v, 0)) {
        t.Fatal(userDefinedBytesGotˢ);
    }
}

public partial struct Valuer_V /*@string*/;

internal static (driverꓸValue, error) Value⁔(/*this*/ Valuer_V v) {
    return (strings.ToUpper((@string)v), default);
}

public partial struct Valuer_P /*@string*/;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object nilToStrˢ = (@string)"nil-to-str"u8;

internal static (driverꓸValue, error) Value⁔(/*this*/ ж<Valuer_P> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return (nilToStrˢ, default);
    }
    return (strings.ToUpper((@string)(p)), default);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object fooˢ2 = (@string)"FOO"u8;
internal static readonly object plainStrˢ = (@string)"plain-str"u8;

internal partial struct TestDriverArgs_tests /*dyn*/ {
    internal slice<any> args;
    internal slice<driver.NamedValue> want;
}

public static void TestDriverArgs(ж<testing.T> t) {
    ж<Valuer_V> nilValuerVPtr = default;
    ж<Valuer_P> nilValuerPPtr = default;
    ж<@string> nilStrPtr = default;
    var tests = new slice<TestDriverArgs_tests>(5){
        [0] = new(
            args: [(Valuer_V)(@string)fooˢ],
            want: [
                new(
                    Ordinal: 1,
                    Value: fooˢ2
                )
            ]
        ),
        [1] = new(
            args: [nilValuerVPtr.OrTypedNil()],
            want: [
                new(
                    Ordinal: 1,
                    Value: default
                )
            ]
        ),
        [2] = new(
            args: [nilValuerPPtr.OrTypedNil()],
            want: [
                new(
                    Ordinal: 1,
                    Value: nilToStrˢ
                )
            ]
        ),
        [3] = new(
            args: [plainStrˢ],
            want: [
                new(
                    Ordinal: 1,
                    Value: plainStrˢ
                )
            ]
        ),
        [4] = new(
            args: [nilStrPtr.OrTypedNil()],
            want: [
                new(
                    Ordinal: 1,
                    Value: default
                )
            ]
        )
    };
    foreach (var (i, tt) in range(tests)) {
        var ds = Ꮡ(new driverStmt(Locker: new sync.MutexжLocker(Ꮡ(new sync.Mutex())), si: new stubDriverStmt((error)(default))));
        var (got, err) = driverArgsConnLocked(default, ds, tt.args);
        if (err != nil) {
            t.Errorf("test[%d]: %v", i, err);
            continue;
        }
        if (!reflect.DeepEqual(got, tt.want)) {
            t.Errorf("test[%d]: got %v, want %v", i, got, tt.want);
        }
    }
}

internal partial struct dec {
    internal byte form;
    internal bool neg;
    internal array<byte> coefficient = new(16);
    internal int32 exponent;
}

internal static (byte form, bool negative, slice<byte> coefficient, int32 exponent) Decompose⁔(/*this*/ dec d, slice<byte> buf) {
    d = d.ΔClone();

    var coef = new slice<byte>(16);
    copy(coef, d.coefficient[..]);
    return (d.form, d.neg, coef, d.exponent);
}

internal static error Compose⁔(/*this*/ ref dec d, byte form, bool negative, slice<byte> coefficient, int32 exponent) {
    switch (form) {
    default: {
        return fmt.Errorf("unknown form %d"u8, form);
    }
    case 1 or 2: {
        d.form = form;
        d.neg = negative;
        return default;
    }
    case 0: {
        break;
    }}
    d.form = form;
    d.neg = negative;
    d.exponent = exponent;

    // This isn't strictly correct, as the extra bytes could be all zero,
    // ignore this for this test.
    if (len(coefficient) > 16) {
        return fmt.Errorf("coefficient too large"u8);
    }
    copy(d.coefficient[..], coefficient);

    return default;
}

internal partial struct decFinite {
    internal bool neg;
    internal array<byte> coefficient = new(16);
    internal int32 exponent;
}

internal static (byte form, bool negative, slice<byte> coefficient, int32 exponent) Decompose⁔(/*this*/ decFinite d, slice<byte> buf) {
    d = d.ΔClone();

    var coef = new slice<byte>(16);
    copy(coef, d.coefficient[..]);
    return (0, d.neg, coef, d.exponent);
}

internal static error Compose⁔(/*this*/ ref decFinite d, byte form, bool negative, slice<byte> coefficient, int32 exponent) {
    switch (form) {
    default: {
        return fmt.Errorf("unknown form %d"u8, form);
    }
    case 1 or 2: {
        return fmt.Errorf("unsupported form %d"u8, form);
    }
    case 0: {
        break;
    }}
    d.neg = negative;
    d.exponent = exponent;

    // This isn't strictly correct, as the extra bytes could be all zero,
    // ignore this for this test.
    if (len(coefficient) > 16) {
        return fmt.Errorf("coefficient too large"u8);
    }
    copy(d.coefficient[..], coefficient);

    return default;
}

internal partial struct TestDecimal_list /*dyn*/ {
    internal @string name;
    internal global::go.database.sql_package.decimalDecompose @in;
    internal dec @out;
    internal bool err;
}

public static void TestDecimal(ж<testing.T> t) {
    var list = slice<TestDecimal_list>([
        new(name: "same", @in: new dec(exponent: -6), @out: new dec(exponent: -6)),

        // Ensure reflection is not used to assign the value by using different types.
        new(name: "diff", @in: new decFinite(exponent: -6), @out: new dec(exponent: -6)),

        new(name: "bad-form", @in: new dec(form: 200), err: true)
    ]);
    foreach (var (_, vᴛ1) in range(list)) {
        ref var item = ref heap(new TestDecimal_list(), out var Ꮡitem);
        item = vᴛ1.ΔClone();

        var itemʗ1 = item;
        t.Run(item.name, [GoFunc("TestDecimal.func1")] (ж<testing.T> tΔ1) => {
            ref var @out = ref heap<dec>(new dec(), out var Ꮡout);
            var err = convertAssign(Ꮡout, itemʗ1.@in);
            if (itemʗ1.err) {
                if (err == nil) {
                    tΔ1.Fatalf("unexpected nil error");
                }
                return;
            }
            if (err != nil) {
                tΔ1.Fatalf("unexpected error: %v", err);
            }
            if (!reflect.DeepEqual(@out.ΔClone(), itemʗ1.@out.ΔClone())) {
                tΔ1.Fatalf("got %#v want %#v", @out.ΔClone(), itemʗ1.@out.ΔClone());
            }
        });
    }
}

} // end sql_internal_test_package
