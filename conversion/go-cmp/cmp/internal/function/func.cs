// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

using reflect = reflect_package;
using regexp = regexp_package;
using runtime = runtime_package;
using strings = strings_package;

partial class function_package {

public partial struct funcType /*num:nint*/;

internal static funcType _ᴛ1ʗ => /* iota */ 0;
internal static funcType tbFunc => 1;
internal static funcType ttbFunc => 2;
internal static funcType ttiFunc => 3;
internal static funcType trbFunc => 4;
internal static funcType tibFunc => 5;
internal static funcType trFunc => 6;
public static funcType Equal => /* ttbFunc */ 2;
public static funcType EqualAssignable => /* tibFunc */ 5;
public static funcType Transformer => /* trFunc */ 6;
public static funcType ValueFilter => /* ttbFunc */ 2;
public static funcType Less => /* ttbFunc */ 2;
public static funcType Compare => /* ttiFunc */ 3;
public static funcType ValuePredicate => /* tbFunc */ 1;
public static funcType KeyValuePredicate => /* trbFunc */ 4;

internal static reflect.Type boolType = reflect.TypeOf(true);
internal static reflect.Type intType = reflect.TypeOf((nint)0);

public static bool IsType(reflect.Type t, funcType ft) {
    if (t == nil || t.Kind() != reflect.Func || t.IsVariadic()) {
        return false;
    }
    nint ni = t.NumIn();
    nint no = t.NumOut();
    switch (ft) {
    case var ᴛ when ᴛ == tbFunc: {
        if (ni == 1 && no == 1 && AreEqual(t.Out(0), boolType)) {
            return true;
        }
        break;
    }
    case var ᴛ when ᴛ == ttbFunc: {
        if (ni == 2 && no == 1 && AreEqual(t.In(0), t.In(1)) && AreEqual(t.Out(0), boolType)) {
            return true;
        }
        break;
    }
    case var ᴛ when ᴛ == ttiFunc: {
        if (ni == 2 && no == 1 && AreEqual(t.In(0), t.In(1)) && AreEqual(t.Out(0), intType)) {
            return true;
        }
        break;
    }
    case var ᴛ when ᴛ == trbFunc: {
        if (ni == 2 && no == 1 && AreEqual(t.Out(0), boolType)) {
            return true;
        }
        break;
    }
    case var ᴛ when ᴛ == tibFunc: {
        if (ni == 2 && no == 1 && t.In(0).AssignableTo(t.In(1)) && AreEqual(t.Out(0), boolType)) {
            return true;
        }
        break;
    }
    case var ᴛ when ᴛ == trFunc: {
        if (ni == 1 && no == 1) {
            return true;
        }
        break;
    }}

    return false;
}

internal static ж<regexp.Regexp> lastIdentRx = regexp.MustCompile(@"[_\p{L}][_\p{L}\p{N}]*$");

public static @string NameOf(reflect.Value v) {
    var fnc = runtime.FuncForPC(v.Pointer());
    if (fnc == nil) {
        return "<unknown>";
    }
    @string fullName = fnc.Name();

    fullName = strings.TrimSuffix(fullName, "-fm");

    @string name = default;
    while (len(fullName) > 0) {
        var inParen = strings.HasSuffix(fullName, ")");
        fullName = strings.TrimSuffix(fullName, ")");

        @string s = lastIdentRx.FindString(fullName);
        if (s == ""u8) {
            break;
        }
        name = s + "."u8 + name;
        fullName = strings.TrimSuffix(fullName, s);

        nint i = strings.LastIndexByte(fullName, (byte)'('); if (inParen && i >= 0) {
            fullName = fullName.slice(0, i);
        }
        fullName = strings.TrimSuffix(fullName, ".");
    }
    return strings.TrimSuffix(name, ".");
}

} // end function_package
