// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal;

using testing = testing_package;
using static go.@internal.mediatype_package;

partial class mediatype_internal_test_package {

public static void TestConsumeToken(ж<testing.T> t) {
    var tests = new array<@string>[]{
        array<@string>(["foo bar", "foo", " bar"]),
        array<@string>(["bar", "bar", ""]),
        array<@string>(["", "", ""]),
        array<@string>([" foo", "", " foo"])
    }.array();
    foreach (var (_, vᴛ1) in range(tests.ΔRangeSnapshot())) {
        var test = vᴛ1.Clone();

        var (token, rest) = consumeToken(test[0]);
        @string expectedToken = test[1];
        @string expectedRest = test[2];
        if (token != expectedToken) {
            t.Errorf("expected to consume token '%s', not '%s' from '%s'",
                expectedToken, token, test[0]);
        } else if (rest != expectedRest) {
            t.Errorf("expected to have left '%s', not '%s' after reading token '%s' from '%s'",
                expectedRest, rest, token, test[0]);
        }
    }
}

public static void TestConsumeValue(ж<testing.T> t) {
    var tests = new array<@string>[]{
        array<@string>(["foo bar", "foo", " bar"]),
        array<@string>(["bar", "bar", ""]),
        array<@string>([" bar ", "", " bar "]),
        array<@string>([@"""My value""end", "My value", "end"]),
        array<@string>([@"""My value"" end", "My value", " end"]),
        array<@string>([@"""\\"" rest", "\\", " rest"]),
        array<@string>([@"""My \"" value""end", "My \" value", "end"]),
        array<@string>([@"""\"" rest", "", @"""\"" rest"]),
        array<@string>([@"""C:\dev\go\robots.txt""", @"C:\dev\go\robots.txt", ""]),
        array<@string>([@"""C:\新建文件夹\中文第二次测试.mp4""", @"C:\新建文件夹\中文第二次测试.mp4", ""])
    }.array();
    foreach (var (_, vᴛ1) in range(tests.ΔRangeSnapshot())) {
        var test = vᴛ1.Clone();

        var (value, rest) = consumeValue(test[0]);
        @string expectedValue = test[1];
        @string expectedRest = test[2];
        if (value != expectedValue) {
            t.Errorf("expected to consume value [%s], not [%s] from [%s]",
                expectedValue, value, test[0]);
        } else if (rest != expectedRest) {
            t.Errorf("expected to have left [%s], not [%s] after reading value [%s] from [%s]",
                expectedRest, rest, value, test[0]);
        }
    }
}

public static void TestConsumeMediaParam(ж<testing.T> t) {
    var tests = new array<@string>[]{
        array<@string>([" ; foo=bar", "foo", "bar", ""]),
        array<@string>(["; foo=bar", "foo", "bar", ""]),
        array<@string>([";foo=bar", "foo", "bar", ""]),
        array<@string>([";FOO=bar", "foo", "bar", ""]),
        array<@string>([@";foo=""bar""", "foo", "bar", ""]),
        array<@string>([@";foo=""bar""; ", "foo", "bar", "; "]),
        array<@string>([@";foo=""bar""; foo=baz", "foo", "bar", "; foo=baz"]),
        array<@string>([@" ; boundary=----CUT;", "boundary", "----CUT", ";"]),
        array<@string>([@" ; key=value;  blah=""value"";name=""foo"" ", "key", "value", @";  blah=""value"";name=""foo"" "]),
        array<@string>([@";  blah=""value"";name=""foo"" ", "blah", "value", @";name=""foo"" "]),
        array<@string>([@";name=""foo"" ", "name", "foo", @" "])
    }.array();
    foreach (var (_, vᴛ1) in range(tests.ΔRangeSnapshot())) {
        var test = vᴛ1.Clone();

        var (param, value, rest) = consumeMediaParam(test[0]);
        @string expectedParam = test[1];
        @string expectedValue = test[2];
        @string expectedRest = test[3];
        if (param != expectedParam) {
            t.Errorf("expected to consume param [%s], not [%s] from [%s]",
                expectedParam, param, test[0]);
        } else if (value != expectedValue) {
            t.Errorf("expected to consume value [%s], not [%s] from [%s]",
                expectedValue, value, test[0]);
        } else if (rest != expectedRest) {
            t.Errorf("expected to have left [%s], not [%s] after reading [%s/%s] from [%s]",
                expectedRest, rest, param, value, test[0]);
        }
    }
}

} // end mediatype_internal_test_package
