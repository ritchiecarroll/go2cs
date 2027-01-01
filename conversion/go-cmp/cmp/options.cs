// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

using fmt = fmt_package;
using reflect = reflect_package;
using regexp = regexp_package;
using strings = strings_package;
using function = go.github.com.google.go_cmp.cmp.@internal.function_package;
using go.github.com.google.go_cmp.cmp.@internal;
using ꓸꓸꓸany = variadic<any>;

partial class cmp_package {

partial interface Option {
    applicableOption filter(ж<state> s, reflect.Type t, reflect.Value vx, reflect.Value vy);
}

public partial interface applicableOption :
    Option
{
    void apply(ж<state> s, reflect.Value vx, reflect.Value vy);
}

partial interface coreOption :
    Option
{
    void isCore();
}

partial struct core {
}

internal static void isCore⁔(/*this*/ core _) { }

partial struct Options /*[]Option*/;

internal static applicableOption /*out*/ filter⁔(/*this*/ Options opts, ж<state> s, reflect.Type t, reflect.Value vx, reflect.Value vy) {
    applicableOption @out = default;

    foreach (var (_, opt) in range<Option>(opts)) {
        var optΔ1 = opt.filter(s, t, vx, vy);
        switch (optΔ1.type()) {
        case ignore: {
            return new ignore();
        }
        case validator: {
            @out = new validator();
            break;
        }
        case ж<comparer> _:
        case ж<transformer> _:
        case Options _: {
            switch (@out.type()) {
            case null: {
                @out = optΔ1;
                break;
            }
            case validator: {
                break;
            }
            case ж<comparer> _:
            case ж<transformer> _:
            case Options _: {
                @out = new Options(new Option[]{@out, optΔ1}.slice());
                break;
            }}

            break;
        }}

    }
    return @out;
}

internal static void apply⁔(/*this*/ Options opts, ж<state> Ꮡs, reflect.Value _Δp2, reflect.Value _Δp3) {
    ref var s = ref Ꮡs.DerefOrNull();
    var ssᴷ = new stackAppend<@string>();

    @string warning = "ambiguous set of applicable options";
    @string help = "consider using filters to ensure at most one Comparer or Transformer may apply";
    slice<@string> ss = default;
    foreach (var (_, opt) in range<Option>(flattenOptions(default, opts))) {
        ss = append(ssᴷ, ss, fmt.Sprint(opt));
    }
    @string set = strings.Join(ss, "\n\t");
    throw panic(fmt.Sprintf("%s at %#v:\n\t%s\n%s"u8, warning, s.curPath, set, help));
}

internal static @string String⁔(/*this*/ Options opts) {
    var ssᴷ = new stackAppend<@string>();

    slice<@string> ss = default;
    foreach (var (_, opt) in range<Option>(opts)) {
        ss = append(ssᴷ, ss, fmt.Sprint(opt));
    }
    return fmt.Sprintf("Options{%s}"u8, strings.Join(ss, ", "));
}

public static Option FilterPath(Func<Path, bool> f, Option opt) {
    if (f == nil) {
        throw panic("invalid path filter function");
    }
    var optΔ1 = normalizeOption(opt); if (optΔ1 != nil) {
        return new pathFilterжOption(Ꮡ(new pathFilter(fnc: f, opt: optΔ1)));
    }
    return default;
}

partial struct pathFilter {
    /*embed*/ internal core core;
    internal Func<Path, bool> fnc;
    internal Option opt;
}

internal static partial applicableOption filter⁔(/*this*/ pathFilter f, ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (f.fnc(s.curPath)) {
        return f.opt.filter(Ꮡs, t, vx, vy);
    }
    return default;
}

internal static @string String⁔(/*this*/ pathFilter f) {
    return fmt.Sprintf("FilterPath(%s, %v)"u8, function.NameOf(reflect.ValueOf((f.fnc).OrTypedNilFunc())), f.opt);
}

public static partial Option FilterValues(any f, Option opt) {
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(f), out var Ꮡv);
    if (!function.IsType(v.Type(), function.ValueFilter) || v.IsNil()) {
        throw panic(fmt.Sprintf("invalid values filter function: %T"u8, f));
    }
    var optΔ1 = normalizeOption(opt); if (optΔ1 != nil) {
        var vf = Ꮡ(new valuesFilter(fnc: v, opt: optΔ1));
        var ti = v.Type().In(0); if (ti.Kind() != reflect.Interface || ti.NumMethod() > 0) {
            vf.typ = ti;
        }
        return new valuesFilterжOption(vf);
    }
    return default;
}

partial struct valuesFilter {
    /*embed*/ internal core core;
    internal reflect.Type typ;
    internal reflect.Value fnc;
    internal Option opt;
}

internal static partial applicableOption filter⁔(/*this*/ valuesFilter f, ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (!vx.IsValid() || !vx.CanInterface() || !vy.IsValid() || !vy.CanInterface()) {
        return default;
    }
    if ((f.typ == nil || t.AssignableTo(f.typ)) && s.callTTBFunc(f.fnc, vx, vy)) {
        return f.opt.filter(Ꮡs, t, vx, vy);
    }
    return default;
}

internal static @string String⁔(/*this*/ valuesFilter f) {
    return fmt.Sprintf("FilterValues(%s, %v)"u8, function.NameOf(f.fnc), f.opt);
}

public static Option Ignore() { return new ignore(); }

partial struct ignore {
    /*embed*/ internal core core;
}

internal static bool isFiltered⁔(/*this*/ ignore _) { return false; }
internal static applicableOption filter⁔(/*this*/ ignore _Δp0, ж<state> _Δp1, reflect.Type _Δp2, reflect.Value _Δp3, reflect.Value _Δp4) { return new ignore(); }

internal static void apply⁔(/*this*/ ignore _Δp0, ж<state> Ꮡs, reflect.Value _Δp2, reflect.Value _Δp3) {
    ref var s = ref Ꮡs.DerefOrNull();

    s.report(true, reportByIgnore);
}

internal static @string String⁔(/*this*/ ignore _) { return "Ignore()"; }

partial struct validator {
    /*embed*/ internal core core;
}

internal static applicableOption filter⁔(/*this*/ validator _Δp0, ж<state> _Δp1, reflect.Type _Δp2, reflect.Value vx, reflect.Value vy) {
    if (!vx.IsValid() || !vy.IsValid()) {
        return new validator();
    }
    if (!vx.CanInterface() || !vy.CanInterface()) {
        return new validator();
    }
    return default;
}
internal static void apply⁔(/*this*/ validator _Δp0, ж<state> Ꮡs, reflect.Value vx, reflect.Value vy) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (!vx.IsValid() || !vy.IsValid()) {
        s.report(vx.IsValid() == vy.IsValid(), 0);
        return;
    }

    if (!vx.CanInterface() || !vy.CanInterface()) {
        @string help = "consider using a custom Comparer; if you control the implementation of type, you can also consider using an Exporter, AllowUnexported, or cmpopts.IgnoreUnexported";
        @string name = default;
        {
            var t = s.curPath.Index(-2).Type(); if (t.Name() != ""u8) {
                name = fmt.Sprintf("%q.%v"u8, t.PkgPath(), t.Name());
                [GoFunc("validator.apply.func1")] bool isProtoMessage(reflect.Type tΔ1) {
                    var (m, ok) = reflect.PointerTo(tΔ1).MethodByName("ProtoReflect");
                    return ok && m.Type.NumIn() == 1 && m.Type.NumOut() == 1 && m.Type.Out(0).PkgPath() == "google.golang.org/protobuf/reflect/protoreflect"u8 && m.Type.Out(0).Name() == "Message"u8;
                }
                if (isProtoMessage(t)) {
                    help = @"consider using ""google.golang.org/protobuf/testing/protocmp"".Transform to compare proto.Message types";
                } else if (reflect.New(t).Interface()._<error>(out _)) {
                    help = "consider using cmpopts.EquateErrors to compare error values";
                } else if (t.Comparable()) {
                    help = "consider using cmpopts.EquateComparable to compare comparable Go types";
                }
            } else {
                @string pkgPath = default;
                for (nint i = 0; i < t.NumField() && pkgPath == ""u8; i++) {
                    pkgPath = t.Field(i).PkgPath;
                }
                name = fmt.Sprintf("%q.(%v)"u8, pkgPath, t.String());
            }
        }
        throw panic(fmt.Sprintf("cannot handle unexported field at %#v:\n\t%v\n%s"u8, s.curPath, name, help));
    }

    throw panic("not reachable");
}

internal static readonly @string identRx = @"[_\p{L}][_\p{L}\p{N}]*"u8;

internal static ж<regexp.Regexp> identsRx = regexp.MustCompile(@"^" + identRx + @"(\." + identRx + @")*$");

public static partial Option Transformer(@string name, any f) {
    var v = reflect.ValueOf(f);
    if (!function.IsType(v.Type(), function.Transformer) || v.IsNil()) {
        throw panic(fmt.Sprintf("invalid transformer function: %T"u8, f));
    }
    if (name == ""u8) {
        name = function.NameOf(v);
        if (!identsRx.MatchString(name)) {
            name = "λ";
        }
    } else if (!identsRx.MatchString(name)) {
        throw panic(fmt.Sprintf("invalid name: %q"u8, name));
    }
    var tr = Ꮡ(new transformer(name: name, fnc: reflect.ValueOf(f)));
    var ti = v.Type().In(0); if (ti.Kind() != reflect.Interface || ti.NumMethod() > 0) {
        tr.typ = ti;
    }
    return new transformerжOption(tr);
}

partial struct transformer {
    /*embed*/ internal core core;
    internal @string name;
    internal reflect.Type typ;
    internal reflect.Value fnc;
}

internal static bool isFiltered⁔(/*this*/ ref transformer tr) { return tr.typ != nil; }

internal static applicableOption filter⁔(/*this*/ ж<transformer> Ꮡtr, ж<state> Ꮡs, reflect.Type t, reflect.Value _Δp3, reflect.Value _Δp4) {
    ref var tr = ref Ꮡtr.DerefOrNull();
    ref var s = ref Ꮡs.DerefOrNull();

    for (nint i = len(s.curPath) - 1; i >= 0; i--) {
        var (tΔ1, ok) = s.curPath[i]._<Transform>(ᐧ); if (!ok) {
            break;
        } else if (Ꮡtr == tΔ1.trans) {
            return default;
        }
    }
    if (tr.typ == nil || t.AssignableTo(tr.typ)) {
        return new transformerжapplicableOption(Ꮡtr);
    }
    return default;
}

internal static partial void apply⁔(/*this*/ ж<transformer> Ꮡtr, ж<state> s, reflect.Value vx, reflect.Value vy) {
    ref var tr = ref Ꮡtr.DerefOrNull();

    var step = new Transform(Ꮡ(new transform(new pathStep(typ: tr.fnc.Type().Out(0)), Ꮡtr)));
    var vvx = s.callTRFunc(tr.fnc, vx, step);
    var vvy = s.callTRFunc(tr.fnc, vy, step);
    (step.vx, step.vy) = (vvx, vvy);
    s.compareAny(step);
}

internal static @string String⁔(/*this*/ transformer tr) {
    return fmt.Sprintf("Transformer(%s, %s)"u8, tr.name, function.NameOf(tr.fnc));
}

public static partial Option Comparer(any f) {
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(f), out var Ꮡv);
    if (!function.IsType(v.Type(), function.Equal) || v.IsNil()) {
        throw panic(fmt.Sprintf("invalid comparer function: %T"u8, f));
    }
    var cm = Ꮡ(new comparer(fnc: v));
    var ti = v.Type().In(0); if (ti.Kind() != reflect.Interface || ti.NumMethod() > 0) {
        cm.typ = ti;
    }
    return new comparerжOption(cm);
}

partial struct comparer {
    /*embed*/ internal core core;
    internal reflect.Type typ;
    internal reflect.Value fnc;
}

internal static bool isFiltered⁔(/*this*/ ref comparer cm) { return cm.typ != nil; }

internal static partial applicableOption filter⁔(/*this*/ ж<comparer> Ꮡcm, ж<state> _Δp1, reflect.Type t, reflect.Value _Δp3, reflect.Value _Δp4) {
    ref var cm = ref Ꮡcm.DerefOrNull();

    if (cm.typ == nil || t.AssignableTo(cm.typ)) {
        return new comparerжapplicableOption(Ꮡcm);
    }
    return default;
}

internal static void apply⁔(/*this*/ ref comparer cm, ж<state> Ꮡs, reflect.Value vx, reflect.Value vy) {
    ref var s = ref Ꮡs.DerefOrNull();

    var eq = s.callTTBFunc(cm.fnc, vx, vy);
    s.report(eq, reportByFunc);
}

internal static @string String⁔(/*this*/ comparer cm) {
    return fmt.Sprintf("Comparer(%s)"u8, function.NameOf(cm.fnc));
}

public static Option Exporter(Func<reflect.Type, bool> f) {
    return new exporterᴠOption((f is {} fnᴛ1 ? new exporter(fnᴛ1) : null));
}

internal delegate bool exporter(reflect.Type _);

internal static applicableOption filter⁔(/*this*/ exporter _Δp0, ж<state> _Δp1, reflect.Type _Δp2, reflect.Value _Δp3, reflect.Value _Δp4) {
    throw panic("not implemented");
}

public static Option AllowUnexported(params ꓸꓸꓸany typesʗp) {
    var types = typesʗp.sslice();

    var m = new map<reflect.Type, bool>();
    foreach (var (_, typ) in range(types)) {
        var t = reflect.TypeOf(typ);
        if (t.Kind() != reflect.Struct) {
            throw panic(fmt.Sprintf("invalid struct type: %T"u8, typ));
        }
        m[t] = true;
    }
    var mʗ1 = m;
    return new exporterᴠOption(new exporter([GoFunc("AllowUnexported.func1")] (reflect.Type t) => mʗ1[t]));
}

partial struct Result {
    internal array<Action> _ = new(0);
    internal resultFlags flags;
}

internal static bool Equal⁔(/*this*/ Result r) {
    return (resultFlags)(r.flags & ((resultFlags)(reportEqual | reportByIgnore))) != 0;
}

internal static bool ByIgnore⁔(/*this*/ Result r) {
    return (resultFlags)(r.flags & reportByIgnore) != 0;
}

internal static bool ByMethod⁔(/*this*/ Result r) {
    return (resultFlags)(r.flags & reportByMethod) != 0;
}

internal static bool ByFunc⁔(/*this*/ Result r) {
    return (resultFlags)(r.flags & reportByFunc) != 0;
}

internal static bool ByCycle⁔(/*this*/ Result r) {
    return (resultFlags)(r.flags & reportByCycle) != 0;
}

partial struct resultFlags /*num:nuint*/;

internal static resultFlags _ᴛ1ʗ => /* (1 << iota) / 2 */ 0;
internal static resultFlags reportEqual => 1;
internal static resultFlags reportUnequal => 2;
internal static resultFlags reportByIgnore => 4;
internal static resultFlags reportByMethod => 8;
internal static resultFlags reportByFunc => 16;
internal static resultFlags reportByCycle => 32;

public partial interface Reporter_r /*dyn*/ {
    void PushStep(PathStep _);
    void Report(Result _);
    void PopStep();
}

public static Option Reporter(Reporter_r r) {
    return new reporter(Reporter_rᴠreporterIface.ᐧFrom(r));
}

partial struct reporter {
    /*embed*/ internal reporterIface reporterIface;
}
partial interface reporterIface {
    void PushStep(PathStep _);
    void Report(Result _);
    void PopStep();
}

internal static applicableOption filter⁔(/*this*/ reporter _Δp0, ж<state> _Δp1, reflect.Type _Δp2, reflect.Value _Δp3, reflect.Value _Δp4) {
    throw panic("not implemented");
}

internal static Option normalizeOption(Option src) {
    var opts = flattenOptions(default, new Options(new Option[]{src}.slice()));
    switch (len(opts)) {
    case 0: {
        return default;
    }
    case 1: {
        return opts[0];
    }
    default: {
        return opts;
    }}

}

internal static Options flattenOptions(Options dst, Options src) {
    foreach (var (_, opt) in range<Option>(src)) {
        switch (opt.type()) {
        case null: {
            continue;
            break;
        }
        case Options optΔ1: {
            dst = flattenOptions(dst, optΔ1);
            break;
        }
        case {} ΔoptΔ1 when ΔoptΔ1._<coreOption>(out var optΔ1): {
            dst = append(dst, (Option)(optΔ1));
            break;
        }
        default: {
            var optΔ1 = opt;
            throw panic(fmt.Sprintf("invalid option type: %T"u8, optΔ1));
            break;
        }}
    }
    return dst;
}

} // end cmp_package
