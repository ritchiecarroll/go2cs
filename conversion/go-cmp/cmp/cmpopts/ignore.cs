// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp;

using fmt = fmt_package;
using reflect = reflect_package;
using unicode = unicode_package;
using utf8 = go.unicode.utf8_package;
using cmp = go.github.com.google.go_cmp.cmp_package;
using function = go.github.com.google.go_cmp.cmp.@internal.function_package;
using go.github.com.google.go_cmp;
using go.github.com.google.go_cmp.cmp.@internal;
using go.unicode;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸstring = variadic<@string>;

partial class cmpopts_package {

public static cmp.Option IgnoreFields(any typ, params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp;

    var sf = newStructFilter(typ, names.ꓸꓸꓸ);
    var sfʗ1 = sf;
    return cmp.FilterPath([GoWrapper("structFilter.filter-fm")] (cmp.Path p1) => sfʗ1.filter(p1), cmp.Ignore());
}

public static cmp.Option IgnoreTypes(params ꓸꓸꓸany typsʗp) {
    var typs = typsʗp;

    var tf = newTypeFilter(typs.ꓸꓸꓸ);
    var tfʗ1 = tf;
    return cmp.FilterPath([GoWrapper("typeFilter.filter-fm")] (cmp.Path p1) => tfʗ1.filter(p1), cmp.Ignore());
}

partial struct typeFilter /*[]global::go.reflect_package.Type*/;

internal static typeFilter /*tf*/ newTypeFilter(params ꓸꓸꓸany typsʗp) {
    typeFilter tf = default;
    var typs = typsʗp.sslice();

    foreach (var (_, typ) in range(typs)) {
        var t = reflect.TypeOf(typ);
        if (t == nil) {
            throw panic("cannot determine type; consider using IgnoreInterfaces");
        }
        tf = append(tf, t);
    }
    return tf;
}
internal static bool filter⁔(/*this*/ typeFilter tf, cmp.Path p) {
    if (len(p) < 1) {
        return false;
    }
    var t = p.Last().Type();
    foreach (var (_, ti) in range<reflect.Type>(tf)) {
        if (t.AssignableTo(ti)) {
            return true;
        }
    }
    return false;
}

public static cmp.Option IgnoreInterfaces(any ifaces) {
    var tf = newIfaceFilter(ifaces);
    var tfʗ1 = tf;
    return cmp.FilterPath([GoWrapper("ifaceFilter.filter-fm")] (cmp.Path p1) => tfʗ1.filter(p1), cmp.Ignore());
}

partial struct ifaceFilter /*[]global::go.reflect_package.Type*/;

internal static ifaceFilter /*tf*/ newIfaceFilter(any ifaces) {
    ifaceFilter tf = default;
    var tfᴷ = new stackAppend<reflect.Type>(moves: true);

    var t = reflect.TypeOf(ifaces);
    if (ifaces == nil || t.Name() != ""u8 || t.Kind() != reflect.Struct) {
        throw panic("input must be an anonymous struct");
    }
    for (nint i = 0; i < t.NumField(); i++) {
        var fi = t.Field(i);
        switch (ᐧ) {
        case {} when !fi.Anonymous: {
            throw panic("struct cannot have named fields");
            break;
        }
        case {} when fi.Type.Kind() != reflect.Interface: {
            throw panic("embedded field must be an interface type");
            break;
        }
        case {} when fi.Type.NumMethod() is 0: {
            throw panic("cannot ignore empty interface");
            break;
        }
        default: {
            tf = append(tfᴷ, tf, fi.Type);
            break;
        }}

    }
    tf = builtin.move2heap(tfᴷ, tf);
    return tf;
}
internal static bool filter⁔(/*this*/ ifaceFilter tf, cmp.Path p) {
    if (len(p) < 1) {
        return false;
    }
    var t = p.Last().Type();
    foreach (var (_, ti) in range<reflect.Type>(tf)) {
        if (t.AssignableTo(ti)) {
            return true;
        }
        if (t.Kind() != reflect.Ptr && reflect.PtrTo(t).AssignableTo(ti)) {
            return true;
        }
    }
    return false;
}

public static cmp.Option IgnoreUnexported(params ꓸꓸꓸany typsʗp) {
    var typs = typsʗp;

    var ux = newUnexportedFilter(typs.ꓸꓸꓸ);
    var uxʗ1 = ux;
    return cmp.FilterPath([GoWrapper("unexportedFilter.filter-fm")] (cmp.Path p1) => uxʗ1.filter(p1), cmp.Ignore());
}

partial struct unexportedFilter {
    internal map<reflect.Type, bool> m;
}

internal static unexportedFilter newUnexportedFilter(params ꓸꓸꓸany typsʗp) {
    var typs = typsʗp.sslice();

    var ux = new unexportedFilter(m: new map<reflect.Type, bool>());
    foreach (var (_, typ) in range(typs)) {
        var t = reflect.TypeOf(typ);
        if (t == nil || t.Kind() != reflect.Struct) {
            throw panic(fmt.Sprintf("%T must be a non-pointer struct"u8, typ));
        }
        ux.m[t] = true;
    }
    return ux;
}
internal static partial bool filter⁔(/*this*/ unexportedFilter xf, cmp.Path p) {
    var (sf, ok) = p.Index(-1)._<cmp.StructField>(ᐧ);
    if (!ok) {
        return false;
    }
    return xf.m[p.Index(-2).Type()] && !isExported(sf.Name());
}

internal static bool isExported(@string id) {
    var (r, _) = utf8.DecodeRuneInString(id);
    return unicode.IsUpper(r);
}

public static cmp.Option IgnoreSliceElements(any discardFunc) {
    ref var vf = ref heap<reflect.Value>(reflect.ValueOf(discardFunc), out var Ꮡvf);
    if (!function.IsType(vf.Type(), function.ValuePredicate) || vf.IsNil()) {
        throw panic(fmt.Sprintf("invalid discard function: %T"u8, discardFunc));
    }
    var vfʗ1 = vf;
    return cmp.FilterPath([GoFunc("IgnoreSliceElements.func1")] (cmp.Path p) => {
        var (si, ok) = p.Index(-1)._<cmp.SliceIndex>(ᐧ);
        if (!ok) {
            return false;
        }
        if (!si.Type().AssignableTo(vfʗ1.Type().In(0))) {
            return false;
        }
        var (vx, vy) = si.Values();
        if (vx.IsValid() && vfʗ1.Call([vx])[0].Bool()) {
            return true;
        }
        if (vy.IsValid() && vfʗ1.Call([vy])[0].Bool()) {
            return true;
        }
        return false;
    }, cmp.Ignore());
}

public static cmp.Option IgnoreMapEntries(any discardFunc) {
    ref var vf = ref heap<reflect.Value>(reflect.ValueOf(discardFunc), out var Ꮡvf);
    if (!function.IsType(vf.Type(), function.KeyValuePredicate) || vf.IsNil()) {
        throw panic(fmt.Sprintf("invalid discard function: %T"u8, discardFunc));
    }
    var vfʗ1 = vf;
    return cmp.FilterPath([GoFunc("IgnoreMapEntries.func1")] (cmp.Path p) => {
        var (mi, ok) = p.Index(-1)._<cmp.MapIndex>(ᐧ);
        if (!ok) {
            return false;
        }
        if (!mi.Key().Type().AssignableTo(vfʗ1.Type().In(0)) || !mi.Type().AssignableTo(vfʗ1.Type().In(1))) {
            return false;
        }
        var k = mi.Key();
        var (vx, vy) = mi.Values();
        if (vx.IsValid() && vfʗ1.Call([k, vx])[0].Bool()) {
            return true;
        }
        if (vy.IsValid() && vfʗ1.Call([k, vy])[0].Bool()) {
            return true;
        }
        return false;
    }, cmp.Ignore());
}

} // end cmpopts_package
