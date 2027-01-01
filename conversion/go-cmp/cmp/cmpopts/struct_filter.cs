// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using cmp = go.github.com.google.go_cmp.cmp_package;
using go.github.com.google.go_cmp;
using ꓸꓸꓸstring = variadic<@string>;

partial class cmpopts_package {

internal static cmp.Option filterField(any typ, @string name, cmp.Option opt) {
    var sf = newStructFilter(typ, name);
    var sfʗ1 = sf;
    return cmp.FilterPath([GoWrapper("structFilter.filter-fm")] (cmp.Path p1) => sfʗ1.filter(p1), opt);
}

partial struct structFilter {
    internal reflect.Type t;
    internal fieldTree ft;
}

internal static structFilter newStructFilter(any typ, params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp.sslice();

    var t = reflect.TypeOf(typ);
    if (t == nil || t.Kind() != reflect.Struct) {
        throw panic(fmt.Sprintf("%T must be a non-pointer struct"u8, typ));
    }
    fieldTree ft = default;
    foreach (var (_, name) in range(names)) {
        var (cname, err) = canonicalName(t, name);
        if (err != nil) {
            throw panic(fmt.Sprintf("%s: %v"u8, strings.Join(cname, "."), err));
        }
        ft.insert(cname);
    }
    return new structFilter(t, ft);
}

internal static bool filter⁔(/*this*/ structFilter sf, cmp.Path p) {
    foreach (var (i, ps) in range<cmp.PathStep>(p)) {
        if (ps.Type().AssignableTo(sf.t) && sf.ft.matchPrefix(p.slice(i + 1))) {
            return true;
        }
    }
    return false;
}

partial struct fieldTree {
    internal bool ok;
    internal map<@string, fieldTree> sub;
}

internal static void insert⁔(/*this*/ ref fieldTree ft, slice<@string> cname) {
    if (ft.sub == nil) {
        ft.sub = new map<@string, fieldTree>();
    }
    if (len(cname) == 0) {
        ft.ok = true;
        return;
    }
    var sub = ft.sub[cname[0]];
    sub.insert(cname[1..]);
    ft.sub[cname[0]] = sub;
}

internal static bool matchPrefix⁔(/*this*/ fieldTree ft, cmp.Path p) {
    foreach (var (_, ps) in range<cmp.PathStep>(p)) {
        switch (ps.type()) {
        case cmp.StructField psΔ1: {
            ft = ft.sub[psΔ1.Name()];
            if (ft.ok) {
                return true;
            }
            if (len(ft.sub) == 0) {
                return false;
            }
            break;
        }
        case cmp.Indirect psΔ1: {
            break;
        }
        default: {
            var psΔ1 = ps;
            return false;
        }}
    }
    return false;
}

internal static (slice<@string>, error) canonicalName(reflect.Type t, @string sel) {
    @string name = default;
    sel = strings.TrimPrefix(sel, ".");
    if (sel == ""u8) {
        return (default, fmt.Errorf("name must not be empty"u8));
    }
    {
        nint i = strings.IndexByte(sel, (byte)'.'); if (i < 0) {
            (name, sel) = (sel, "");
        } else {
            (name, sel) = (sel.slice(0, i), sel.slice(i));
        }
    }

    if (t.Kind() == reflect.Ptr) {
        t = t.Elem();
    }
    if (t.Kind() != reflect.Struct) {
        return (default, fmt.Errorf("%v must be a struct"u8, t));
    }

    var (sf, _) = t.FieldByName(name);
    if (!isExported(name)) {
        sf = new reflect.StructField();
        for (nint i = 0; i < t.NumField() && sf.Name == ""u8; i++) {
            if (t.Field(i).Name == name) {
                sf = t.Field(i);
            }
        }
    }
    if (sf.Name == ""u8) {
        return (slice<@string>([name]), fmt.Errorf("does not exist"u8));
    }
    slice<@string> ss = default;
    foreach (var i in range(len(sf.Index))) {
        ss = append(ss, t.FieldByIndex(sf.Index.slice(0, i + 1)).Name);
    }
    if (sel == ""u8) {
        return (ss, default);
    }
    var (ssPost, err) = canonicalName(sf.Type, sel);
    return (appendꓸꓸꓸ(ss, ssPost), err);
}

} // end cmpopts_package
