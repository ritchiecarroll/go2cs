// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal;

using fmt = fmt_package;
using static go.@internal.strconv_package;
using reflect = reflect_package;
using testing = testing_package;
using static go.@internal.strconv_internal_test_package;

partial class strconv_test_package {

partial struct parseUint64Test {
    internal @string @in;
    internal uint64 @out;
    internal error err;
}

internal static readonly ж<slice<parseUint64Test>> ᏑparseUint64Tests = new StaticBox<slice<parseUint64Test>>([
    new("", 0, ErrSyntax),
    new("0", 0, default),
    new("1", 1, default),
    new("12345", 12345, default),
    new("012345", 12345, default),
    new("12345x", 0, ErrSyntax),
    new("98765432100", 98765432100UL, default),
    new("18446744073709551615", 18446744073709551615UL, default),
    new("18446744073709551616", 18446744073709551615UL, ErrRange),
    new("18446744073709551620", 18446744073709551615UL, ErrRange),
    new("1_2_3_4_5", 0, ErrSyntax), // base=10 so no underscores allowed
    new("_12345", 0, ErrSyntax),
    new("1__2345", 0, ErrSyntax),
    new("12345_", 0, ErrSyntax),
    new("-0", 0, ErrSyntax),
    new("-1", 0, ErrSyntax),
    new("+1", 0, ErrSyntax)
]);
internal static ref slice<parseUint64Test> parseUint64Tests => ref ((StaticBox<slice<parseUint64Test>>)ᏑparseUint64Tests).ValueSlot;

partial struct parseUint64BaseTest {
    internal @string @in;
    internal nint @base;
    internal uint64 @out;
    internal error err;
}

internal static readonly ж<slice<parseUint64BaseTest>> ᏑparseUint64BaseTests = new StaticBox<slice<parseUint64BaseTest>>([
    new("", 0, 0, ErrSyntax),
    new("0", 0, 0, default),
    new("0x", 0, 0, ErrSyntax),
    new("0X", 0, 0, ErrSyntax),
    new("1", 0, 1, default),
    new("12345", 0, 12345, default),
    new("012345", 0, 5349, default),
    new("0x12345", 0, 0x12345, default),
    new("0X12345", 0, 0x12345, default),
    new("12345x", 0, 0, ErrSyntax),
    new("0xabcdefg123", 0, 0, ErrSyntax),
    new("123456789abc", 0, 0, ErrSyntax),
    new("98765432100", 0, 98765432100UL, default),
    new("18446744073709551615", 0, 18446744073709551615UL, default),
    new("18446744073709551616", 0, 18446744073709551615UL, ErrRange),
    new("18446744073709551620", 0, 18446744073709551615UL, ErrRange),
    new("0xFFFFFFFFFFFFFFFF", 0, 18446744073709551615UL, default),
    new("0x10000000000000000", 0, 18446744073709551615UL, ErrRange),
    new("01777777777777777777777", 0, 18446744073709551615UL, default),
    new("01777777777777777777778", 0, 0, ErrSyntax),
    new("02000000000000000000000", 0, 18446744073709551615UL, ErrRange),
    new("0200000000000000000000", 0, (uint64)1 << 61, default),
    new("0b", 0, 0, ErrSyntax),
    new("0B", 0, 0, ErrSyntax),
    new("0b101", 0, 5, default),
    new("0B101", 0, 5, default),
    new("0o", 0, 0, ErrSyntax),
    new("0O", 0, 0, ErrSyntax),
    new("0o377", 0, 255, default),
    new("0O377", 0, 255, default),

    // underscores allowed with base == 0 only
    new("1_2_3_4_5", 0, 12345, default), // base 0 => 10
    new("_12345", 0, 0, ErrSyntax),
    new("1__2345", 0, 0, ErrSyntax),
    new("12345_", 0, 0, ErrSyntax),

    new("1_2_3_4_5", 10, 0, ErrSyntax), // base 10
    new("_12345", 10, 0, ErrSyntax),
    new("1__2345", 10, 0, ErrSyntax),
    new("12345_", 10, 0, ErrSyntax),

    new("0x_1_2_3_4_5", 0, 0x12345, default), // base 0 => 16
    new("_0x12345", 0, 0, ErrSyntax),
    new("0x__12345", 0, 0, ErrSyntax),
    new("0x1__2345", 0, 0, ErrSyntax),
    new("0x1234__5", 0, 0, ErrSyntax),
    new("0x12345_", 0, 0, ErrSyntax),

    new("1_2_3_4_5", 16, 0, ErrSyntax), // base 16
    new("_12345", 16, 0, ErrSyntax),
    new("1__2345", 16, 0, ErrSyntax),
    new("1234__5", 16, 0, ErrSyntax),
    new("12345_", 16, 0, ErrSyntax),

    new("0_1_2_3_4_5", 0, 5349, default), // base 0 => 8 (0377)
    new("_012345", 0, 0, ErrSyntax),
    new("0__12345", 0, 0, ErrSyntax),
    new("01234__5", 0, 0, ErrSyntax),
    new("012345_", 0, 0, ErrSyntax),

    new("0o_1_2_3_4_5", 0, 5349, default), // base 0 => 8 (0o377)
    new("_0o12345", 0, 0, ErrSyntax),
    new("0o__12345", 0, 0, ErrSyntax),
    new("0o1234__5", 0, 0, ErrSyntax),
    new("0o12345_", 0, 0, ErrSyntax),

    new("0_1_2_3_4_5", 8, 0, ErrSyntax), // base 8
    new("_012345", 8, 0, ErrSyntax),
    new("0__12345", 8, 0, ErrSyntax),
    new("01234__5", 8, 0, ErrSyntax),
    new("012345_", 8, 0, ErrSyntax),

    new("0b_1_0_1", 0, 5, default), // base 0 => 2 (0b101)
    new("_0b101", 0, 0, ErrSyntax),
    new("0b__101", 0, 0, ErrSyntax),
    new("0b1__01", 0, 0, ErrSyntax),
    new("0b10__1", 0, 0, ErrSyntax),
    new("0b101_", 0, 0, ErrSyntax),

    new("1_0_1", 2, 0, ErrSyntax), // base 2
    new("_101", 2, 0, ErrSyntax),
    new("1_01", 2, 0, ErrSyntax),
    new("10_1", 2, 0, ErrSyntax),
    new("101_", 2, 0, ErrSyntax)
]);
internal static ref slice<parseUint64BaseTest> parseUint64BaseTests => ref ((StaticBox<slice<parseUint64BaseTest>>)ᏑparseUint64BaseTests).ValueSlot;

partial struct parseInt64Test {
    internal @string @in;
    internal int64 @out;
    internal error err;
}

internal static readonly ж<slice<parseInt64Test>> ᏑparseInt64Tests = new StaticBox<slice<parseInt64Test>>([
    new("", 0, ErrSyntax),
    new("0", 0, default),
    new("-0", 0, default),
    new("+0", 0, default),
    new("1", 1, default),
    new("-1", -1, default),
    new("+1", 1, default),
    new("12345", 12345, default),
    new("-12345", -12345, default),
    new("012345", 12345, default),
    new("-012345", -12345, default),
    new("98765432100", 98765432100L, default),
    new("-98765432100", -98765432100L, default),
    new("9223372036854775807", 9223372036854775807L, default),
    new("-9223372036854775807", -(9223372036854775807L), default),
    new("9223372036854775808", 9223372036854775807L, ErrRange),
    new("-9223372036854775808", -9223372036854775808L, default),
    new("9223372036854775809", 9223372036854775807L, ErrRange),
    new("-9223372036854775809", -9223372036854775808L, ErrRange),
    new("-1_2_3_4_5", 0, ErrSyntax), // base=10 so no underscores allowed
    new("-_12345", 0, ErrSyntax),
    new("_12345", 0, ErrSyntax),
    new("1__2345", 0, ErrSyntax),
    new("12345_", 0, ErrSyntax),
    new("123%45", 0, ErrSyntax)
]);
internal static ref slice<parseInt64Test> parseInt64Tests => ref ((StaticBox<slice<parseInt64Test>>)ᏑparseInt64Tests).ValueSlot;

partial struct parseInt64BaseTest {
    internal @string @in;
    internal nint @base;
    internal int64 @out;
    internal error err;
}

internal static readonly ж<slice<parseInt64BaseTest>> ᏑparseInt64BaseTests = new StaticBox<slice<parseInt64BaseTest>>([
    new("", 0, 0, ErrSyntax),
    new("0", 0, 0, default),
    new("-0", 0, 0, default),
    new("1", 0, 1, default),
    new("-1", 0, -1, default),
    new("12345", 0, 12345, default),
    new("-12345", 0, -12345, default),
    new("012345", 0, 5349, default),
    new("-012345", 0, -5349, default),
    new("0x12345", 0, 0x12345, default),
    new("-0X12345", 0, -0x12345, default),
    new("12345x", 0, 0, ErrSyntax),
    new("-12345x", 0, 0, ErrSyntax),
    new("98765432100", 0, 98765432100L, default),
    new("-98765432100", 0, -98765432100L, default),
    new("9223372036854775807", 0, 9223372036854775807L, default),
    new("-9223372036854775807", 0, -(9223372036854775807L), default),
    new("9223372036854775808", 0, 9223372036854775807L, ErrRange),
    new("-9223372036854775808", 0, -9223372036854775808L, default),
    new("9223372036854775809", 0, 9223372036854775807L, ErrRange),
    new("-9223372036854775809", 0, -9223372036854775808L, ErrRange),

    // other bases
    new("g", 17, 16, default),
    new("10", 25, 25, default),
    new("holycow", 35, 32544027072L, default),
    new("holycow", 36, 38493362624L, default),

    // base 2
    new("0", 2, 0, default),
    new("-1", 2, -1, default),
    new("1010", 2, 10, default),
    new("1000000000000000", 2, (int64)1 << 15, default),
    new("111111111111111111111111111111111111111111111111111111111111111", 2, 9223372036854775807L, default),
    new("1000000000000000000000000000000000000000000000000000000000000000", 2, 9223372036854775807L, ErrRange),
    new("-1000000000000000000000000000000000000000000000000000000000000000", 2, -9223372036854775808L, default),
    new("-1000000000000000000000000000000000000000000000000000000000000001", 2, -9223372036854775808L, ErrRange),

    // base 8
    new("-10", 8, -8, default),
    new("57635436545", 8, 6416645477L, default),
    new("100000000", 8, (int64)1 << 24, default),

    // base 16
    new("10", 16, 16, default),
    new("-123456789abcdef", 16, -0x123456789abcdefL, default),
    new("7fffffffffffffff", 16, 9223372036854775807L, default),

    // underscores
    new("-0x_1_2_3_4_5", 0, -0x12345, default),
    new("0x_1_2_3_4_5", 0, 0x12345, default),
    new("-_0x12345", 0, 0, ErrSyntax),
    new("_-0x12345", 0, 0, ErrSyntax),
    new("_0x12345", 0, 0, ErrSyntax),
    new("0x__12345", 0, 0, ErrSyntax),
    new("0x1__2345", 0, 0, ErrSyntax),
    new("0x1234__5", 0, 0, ErrSyntax),
    new("0x12345_", 0, 0, ErrSyntax),

    new("-0_1_2_3_4_5", 0, -5349, default), // octal
    new("0_1_2_3_4_5", 0, 5349, default),   // octal
    new("-_012345", 0, 0, ErrSyntax),
    new("_-012345", 0, 0, ErrSyntax),
    new("_012345", 0, 0, ErrSyntax),
    new("0__12345", 0, 0, ErrSyntax),
    new("01234__5", 0, 0, ErrSyntax),
    new("012345_", 0, 0, ErrSyntax),

    new("+0xf", 0, 0xf, default),
    new("-0xf", 0, -0xf, default),
    new("0x+f", 0, 0, ErrSyntax),
    new("0x-f", 0, 0, ErrSyntax)
]);
internal static ref slice<parseInt64BaseTest> parseInt64BaseTests => ref ((StaticBox<slice<parseInt64BaseTest>>)ᏑparseInt64BaseTests).ValueSlot;

partial struct parseUint32Test {
    internal @string @in;
    internal uint32 @out;
    internal error err;
}

internal static readonly ж<slice<parseUint32Test>> ᏑparseUint32Tests = new StaticBox<slice<parseUint32Test>>([
    new("", 0, ErrSyntax),
    new("0", 0, default),
    new("1", 1, default),
    new("12345", 12345, default),
    new("012345", 12345, default),
    new("12345x", 0, ErrSyntax),
    new("987654321", 987654321, default),
    new("4294967295", unchecked((uint32)(4294967295UL)), default),
    new("4294967296", unchecked((uint32)(4294967295UL)), ErrRange),
    new("1_2_3_4_5", 0, ErrSyntax), // base=10 so no underscores allowed
    new("_12345", 0, ErrSyntax),
    new("_12345", 0, ErrSyntax),
    new("1__2345", 0, ErrSyntax),
    new("12345_", 0, ErrSyntax)
]);
internal static ref slice<parseUint32Test> parseUint32Tests => ref ((StaticBox<slice<parseUint32Test>>)ᏑparseUint32Tests).ValueSlot;

partial struct parseInt32Test {
    internal @string @in;
    internal int32 @out;
    internal error err;
}

internal static readonly ж<slice<parseInt32Test>> ᏑparseInt32Tests = new StaticBox<slice<parseInt32Test>>([
    new("", 0, ErrSyntax),
    new("0", 0, default),
    new("-0", 0, default),
    new("1", 1, default),
    new("-1", -1, default),
    new("12345", 12345, default),
    new("-12345", -12345, default),
    new("012345", 12345, default),
    new("-012345", -12345, default),
    new("12345x", 0, ErrSyntax),
    new("-12345x", 0, ErrSyntax),
    new("987654321", 987654321, default),
    new("-987654321", -987654321, default),
    new("2147483647", (int32)(2147483648L - 1), default),
    new("-2147483647", (int32)(-(2147483648L - 1)), default),
    new("2147483648", (int32)(2147483648L - 1), ErrRange),
    new("-2147483648", (int32)(-1 << 31), default),
    new("2147483649", (int32)(2147483648L - 1), ErrRange),
    new("-2147483649", (int32)(-1 << 31), ErrRange),
    new("-1_2_3_4_5", 0, ErrSyntax), // base=10 so no underscores allowed
    new("-_12345", 0, ErrSyntax),
    new("_12345", 0, ErrSyntax),
    new("1__2345", 0, ErrSyntax),
    new("12345_", 0, ErrSyntax),
    new("123%45", 0, ErrSyntax)
]);
internal static ref slice<parseInt32Test> parseInt32Tests => ref ((StaticBox<slice<parseInt32Test>>)ᏑparseInt32Tests).ValueSlot;

partial struct numErrorTest {
    internal @string num, want;
}

internal static slice<numErrorTest> numErrorTests = [
    new("0", @"strconv.ParseFloat: parsing ""0"": failed"),
    new("`", "strconv.ParseFloat: parsing \"`\": failed"),
    new("1\x00.2", @"strconv.ParseFloat: parsing ""1\x00.2"": failed")
];

public static void TestParseUint32(ж<testing.T> t) {
    foreach (var i in range(len(parseUint32Tests))) {
        var test = Ꮡ(parseUint32Tests, i);
        var (@out, err) = ParseUint(test.@in, 10, 32);
        if ((uint64)test.@out != @out || !reflect.DeepEqual(test.err, err)) {
            t.Errorf("ParseUint(%q, 10, 32) = %v, %v want %v, %v",
                test.@in, @out, err, test.@out, test.err);
        }
    }
}

public static void TestParseUint64(ж<testing.T> t) {
    foreach (var i in range(len(parseUint64Tests))) {
        var test = Ꮡ(parseUint64Tests, i);
        var (@out, err) = ParseUint(test.@in, 10, 64);
        if (test.@out != @out || !reflect.DeepEqual(test.err, err)) {
            t.Errorf("ParseUint(%q, 10, 64) = %v, %v want %v, %v",
                test.@in, @out, err, test.@out, test.err);
        }
    }
}

public static void TestParseUint64Base(ж<testing.T> t) {
    foreach (var i in range(len(parseUint64BaseTests))) {
        var test = Ꮡ(parseUint64BaseTests, i);
        var (@out, err) = ParseUint(test.@in, test.@base, 64);
        if (test.@out != @out || !reflect.DeepEqual(test.err, err)) {
            t.Errorf("ParseUint(%q, %v, 64) = %v, %v want %v, %v",
                test.@in, test.@base, @out, err, test.@out, test.err);
        }
    }
}

public static void TestParseInt32(ж<testing.T> t) {
    foreach (var i in range(len(parseInt32Tests))) {
        var test = Ꮡ(parseInt32Tests, i);
        var (@out, err) = ParseInt(test.@in, 10, 32);
        if ((int64)test.@out != @out || !reflect.DeepEqual(test.err, err)) {
            t.Errorf("ParseInt(%q, 10 ,32) = %v, %v want %v, %v",
                test.@in, @out, err, test.@out, test.err);
        }
    }
}

public static void TestParseInt64(ж<testing.T> t) {
    foreach (var i in range(len(parseInt64Tests))) {
        var test = Ꮡ(parseInt64Tests, i);
        var (@out, err) = ParseInt(test.@in, 10, 64);
        if (test.@out != @out || !reflect.DeepEqual(test.err, err)) {
            t.Errorf("ParseInt(%q, 10, 64) = %v, %v want %v, %v",
                test.@in, @out, err, test.@out, test.err);
        }
    }
}

public static void TestParseInt64Base(ж<testing.T> t) {
    foreach (var i in range(len(parseInt64BaseTests))) {
        var test = Ꮡ(parseInt64BaseTests, i);
        var (@out, err) = ParseInt(test.@in, test.@base, 64);
        if (test.@out != @out || !reflect.DeepEqual(test.err, err)) {
            t.Errorf("ParseInt(%q, %v, 64) = %v, %v want %v, %v",
                test.@in, test.@base, @out, err, test.@out, test.err);
        }
    }
}

public static void TestParseUint(ж<testing.T> t) {
    switch (IntSize) {
    case var ᴛ when ᴛ == 32: {
        foreach (var i in range(len(parseUint32Tests))) {
            var test = Ꮡ(parseUint32Tests, i);
            var (@out, err) = ParseUint(test.@in, 10, 0);
            if ((uint64)test.@out != @out || !reflect.DeepEqual(test.err, err)) {
                t.Errorf("ParseUint(%q, 10, 0) = %v, %v want %v, %v",
                    test.@in, @out, err, test.@out, test.err);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == 64: {
        foreach (var i in range(len(parseUint64Tests))) {
            var test = Ꮡ(parseUint64Tests, i);
            var (@out, err) = ParseUint(test.@in, 10, 0);
            if (test.@out != @out || !reflect.DeepEqual(test.err, err)) {
                t.Errorf("ParseUint(%q, 10, 0) = %v, %v want %v, %v",
                    test.@in, @out, err, test.@out, test.err);
            }
        }
        break;
    }}
}

public static void TestParseInt(ж<testing.T> t) {
    switch (IntSize) {
    case var ᴛ when ᴛ == 32: {
        foreach (var i in range(len(parseInt32Tests))) {
            var test = Ꮡ(parseInt32Tests, i);
            var (@out, err) = ParseInt(test.@in, 10, 0);
            if ((int64)test.@out != @out || !reflect.DeepEqual(test.err, err)) {
                t.Errorf("ParseInt(%q, 10, 0) = %v, %v want %v, %v",
                    test.@in, @out, err, test.@out, test.err);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == 64: {
        foreach (var i in range(len(parseInt64Tests))) {
            var test = Ꮡ(parseInt64Tests, i);
            var (@out, err) = ParseInt(test.@in, 10, 0);
            if (test.@out != @out || !reflect.DeepEqual(test.err, err)) {
                t.Errorf("ParseInt(%q, 10, 0) = %v, %v want %v, %v",
                    test.@in, @out, err, test.@out, test.err);
            }
        }
        break;
    }}
}

public static void TestAtoi(ж<testing.T> t) {
    switch (IntSize) {
    case var ᴛ when ᴛ == 32: {
        foreach (var i in range(len(parseInt32Tests))) {
            var test = Ꮡ(parseInt32Tests, i);
            var (@out, err) = Atoi(test.@in);
            if (@out != (nint)test.@out || !AreEqual(err, test.err)) {
                t.Errorf("Atoi(%q) = %v, %v, want %v, %v", test.@in, @out, err, test.@out, test.err);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == 64: {
        foreach (var i in range(len(parseInt64Tests))) {
            var test = Ꮡ(parseInt64Tests, i);
            var (@out, err) = Atoi(test.@in);
            if ((int64)@out != test.@out || !AreEqual(err, test.err)) {
                t.Errorf("Atoi(%q) = %v, %v, want %v, %v", test.@in, @out, err, test.@out, test.err);
            }
        }
        break;
    }}
}

partial struct parseErrorTest {
    internal nint arg;
    internal error err;
}

internal static readonly ж<slice<parseErrorTest>> ᏑparseBitSizeTests = new StaticBox<slice<parseErrorTest>>([
    new(-1, ErrBitSize),
    new(0, default),
    new(64, default),
    new(65, ErrBitSize)
]);
internal static ref slice<parseErrorTest> parseBitSizeTests => ref ((StaticBox<slice<parseErrorTest>>)ᏑparseBitSizeTests).ValueSlot;

internal static readonly ж<slice<parseErrorTest>> ᏑparseBaseTests = new StaticBox<slice<parseErrorTest>>([
    new(-1, ErrBase),
    new(0, default),
    new(1, ErrBase),
    new(2, default),
    new(36, default),
    new(37, ErrBase)
]);
internal static ref slice<parseErrorTest> parseBaseTests => ref ((StaticBox<slice<parseErrorTest>>)ᏑparseBaseTests).ValueSlot;

internal static bool equalError(error a, error b) {
    if (a == nil) {
        return b == nil;
    }
    if (b == nil) {
        return a == nil;
    }
    return a.Error() == b.Error();
}

public static void TestParseIntBitSize(ж<testing.T> t) {
    foreach (var i in range(len(parseBitSizeTests))) {
        var test = Ꮡ(parseBitSizeTests, i);
        var (_, err) = ParseInt("0", 0, test.arg);
        if (!AreEqual(err, test.err)) {
            t.Errorf("ParseInt(\"0\", 0, %v) = 0, %v want 0, %v",
                test.arg, err, test.err);
        }
    }
}

public static void TestParseUintBitSize(ж<testing.T> t) {
    foreach (var i in range(len(parseBitSizeTests))) {
        var test = Ꮡ(parseBitSizeTests, i);
        var (_, err) = ParseUint("0", 0, test.arg);
        if (!AreEqual(err, test.err)) {
            t.Errorf("ParseUint(\"0\", 0, %v) = 0, %v want 0, %v",
                test.arg, err, test.err);
        }
    }
}

public static void TestParseIntBase(ж<testing.T> t) {
    foreach (var i in range(len(parseBaseTests))) {
        var test = Ꮡ(parseBaseTests, i);
        var (_, err) = ParseInt("0", test.arg, 0);
        if (!AreEqual(err, test.err)) {
            t.Errorf("ParseInt(\"0\", %v, 0) = 0, %v want 0, %v",
                test.arg, err, test.err);
        }
    }
}

public static void TestParseUintBase(ж<testing.T> t) {
    foreach (var i in range(len(parseBaseTests))) {
        var test = Ꮡ(parseBaseTests, i);
        var (_, err) = ParseUint("0", test.arg, 0);
        if (!AreEqual(err, test.err)) {
            t.Errorf("ParseUint(\"0\", %v, 0) = 0, %v want 0, %v",
                test.arg, err, test.err);
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string posˢ => ref posˢᵇ;
private static readonly @string posˢᵇ = "Pos"u8;
internal static ref readonly @string negˢ => ref negˢᵇ;
private static readonly @string negˢᵇ = "Neg"u8;

public static void BenchmarkParseInt(ж<testing.B> b) {
    b.Run(posˢ, [GoFunc("BenchmarkParseInt.func1")] (ж<testing.B> bΔ1) => {
        benchmarkParseInt(bΔ1, 1);
    });
    b.Run(negˢ, [GoFunc("BenchmarkParseInt.func2")] (ж<testing.B> bΔ2) => {
        benchmarkParseInt(bΔ2, -1);
    });
}

partial struct benchCase {
    internal @string name;
    internal int64 num;
}

internal static void benchmarkParseInt(ж<testing.B> b, nint neg) {
    var cases = slice<benchCase>([
        new("7bit", (1 << 7) - 1),
        new("26bit", (1 << 26) - 1),
        new("31bit", 2147483648L - 1),
        new("56bit", 72057594037927935L),
        new("63bit", 9223372036854775807L)
    ]);
    foreach (var (_, vᴛ1) in range(cases)) {
        ref var cs = ref heap(new benchCase(), out var Ꮡcs);
        cs = vᴛ1;

        var csʗ1 = cs;
        b.Run(cs.name, [GoFunc("benchmarkParseInt.func1")] (ж<testing.B> bΔ1) => {
            @string s = fmt.Sprintf("%d"u8, csʗ1.num * (int64)neg);
            for (nint i = 0; i < (~bΔ1).N; i++) {
                var (@out, _) = ParseInt(s, 10, 64);
                BenchSink += (nint)@out;
            }
        });
    }
}

public static void BenchmarkAtoi(ж<testing.B> b) {
    b.Run(posˢ, [GoFunc("BenchmarkAtoi.func1")] (ж<testing.B> bΔ1) => {
        benchmarkAtoi(bΔ1, 1);
    });
    b.Run(negˢ, [GoFunc("BenchmarkAtoi.func2")] (ж<testing.B> bΔ2) => {
        benchmarkAtoi(bΔ2, -1);
    });
}

internal static void benchmarkAtoi(ж<testing.B> b, nint neg) {
    var cases = slice<benchCase>([
        new("7bit", (1 << 7) - 1),
        new("26bit", (1 << 26) - 1),
        new("31bit", 2147483648L - 1)
    ]);
    if (IntSize == 64) {
        cases = appendꓸꓸꓸ(cases, slice<benchCase>([
            new("56bit", 72057594037927935L),
            new("63bit", 9223372036854775807L)
        ]));
    }
    foreach (var (_, vᴛ1) in range(cases)) {
        ref var cs = ref heap(new benchCase(), out var Ꮡcs);
        cs = vᴛ1;

        var csʗ1 = cs;
        b.Run(cs.name, [GoFunc("benchmarkAtoi.func1")] (ж<testing.B> bΔ1) => {
            @string s = fmt.Sprintf("%d"u8, csʗ1.num * (int64)neg);
            for (nint i = 0; i < (~bΔ1).N; i++) {
                var (@out, _) = Atoi(s);
                BenchSink += @out;
            }
        });
    }
}

} // end strconv_test_package
