// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using diff = go.github.com.google.go_cmp.cmp.@internal.diff_package;
using function = go.github.com.google.go_cmp.cmp.@internal.function_package;
using value = go.github.com.google.go_cmp.cmp.@internal.value_package;
using go.github.com.google.go_cmp.cmp.@internal;
using ꓸꓸꓸOption = variadic<cmp_package.Option>;
using ꓸꓸꓸreflectꓸValue = variadic<reflect_package.Value>;

partial class cmp_package {

public static bool Equal(any x, any y, params ꓸꓸꓸOption optsʗp) {
    var opts = optsʗp.slice();

    var s = newState(opts);
    s.compareAny(rootStep(x, y));
    return s.result.Equal();
}

public static @string Diff(any x, any y, params ꓸꓸꓸOption optsʗp) {
    var opts = optsʗp.slice();

    var s = newState(opts);

    if (len(s.reporters) == 0) {
        s.compareAny(rootStep(x, y));
        if (s.result.Equal()) {
            return "";
        }
        s.result = new diff.Result();
    }

    var r = @new<defaultReporter>();
    s.reporters = append(s.reporters, new reporter(new defaultReporterжreporterIface(r)));
    s.compareAny(rootStep(x, y));
    @string d = r.String();
    if ((d == ""u8) != s.result.Equal()) {
        throw panic("inconsistent difference and equality results");
    }
    return d;
}

internal static PathStep rootStep(any x, any y) {
    ref var vx = ref heap<reflect.Value>(reflect.ValueOf(x), out var Ꮡvx);
    ref var vy = ref heap<reflect.Value>(reflect.ValueOf(y), out var Ꮡvy);

    reflect.Type t = default;
    if (!vx.IsValid() || !vy.IsValid() || !AreEqual(vx.Type(), vy.Type())) {
        t = anyType;
        if (vx.IsValid()) {
            var vvx = reflect.New(t).Elem();
            vvx.Set(vx);
            vx = vvx;
        }
        if (vy.IsValid()) {
            var vvy = reflect.New(t).Elem();
            vvy.Set(vy);
            vy = vvy;
        }
    } else {
        t = vx.Type();
    }

    return new pathStepжPathStep(Ꮡ(new pathStep(t, vx, vy)));
}

public partial struct state {
    internal diff.Result result;
    internal Path curPath;
    internal pointerPath curPtrs;
    internal slice<reporter> reporters;
    internal recChecker recChecker;
    internal dynChecker dynChecker;
    internal slice<exporter> exporters;
    internal Options opts;
}

internal static ж<state> newState(slice<Option> opts) {
    var s = Ꮡ(new state(opts: new Options(new Option[]{new validator()}.slice())));
    s.ᏑcurPtrs.Init();
    s.processOption((Options)opts);
    return s;
}

internal partial interface processOption_filtered /*dyn*/ {
    bool isFiltered();
}

internal static void processOption⁔(/*this*/ ref state s, Option opt) {
    switch (opt.type()) {
    case null: {
        break;
    }
    case Options optΔ1: {
        foreach (var (_, o) in range<Option>(optΔ1)) {
            s.processOption(o);
        }
        break;
    }
    case {} ΔoptΔ1 when ΔoptΔ1._<coreOption>(out var optΔ1): {
        var (fopt, ok) = optΔ1._<processOption_filtered>(ᐧ); if (ok && !fopt.isFiltered()) {
            throw panic(fmt.Sprintf("cannot use an unfiltered option: %v"u8, optΔ1));
        }
        s.opts = append(s.opts, (Option)(optΔ1));
        break;
    }
    case {} ΔoptΔ1 when ΔoptΔ1._ᶠ<exporter>(out var optΔ1): {
        s.exporters = append(s.exporters, optΔ1);
        break;
    }
    case reporter optΔ1: {
        s.reporters = append(s.reporters, optΔ1);
        break;
    }
    default: {
        var optΔ1 = opt;
        throw panic(fmt.Sprintf("unknown option %T"u8, optΔ1));
        break;
    }}
}

internal static diff.Result statelessCompare⁔(/*this*/ ж<state> Ꮡs, PathStep step) {
    ref var s = ref Ꮡs.DerefOrNull();

    var (oldResult, oldReporters) = (s.result, s.reporters);
    s.result = new diff.Result();
    s.reporters = default;
    Ꮡs.compareAny(step);
    var res = s.result;
    (s.result, s.reporters) = (oldResult, oldReporters);
    return res;
}

internal static void compareAny⁔(/*this*/ ж<state> Ꮡs, PathStep step) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.curPath.push(step);
    defer(Ꮡs.ᏑcurPath.pop, ref ᒐ);
    {
        ref var r = ref heap(new reporter(), out var Ꮡr);
        foreach (var (_, vᴛ1) in range(s.reporters)) {
            r = vᴛ1;

            r.reporterIface.PushStep(step);
            defer(r.reporterIface.PopStep, ref ᒐ);
        }
    }
    s.recChecker.Check(s.curPath);

    var t = step.Type();
    var (vx, vy) = step.Values();
    {
        var (si, ok) = step._<SliceIndex>(ᐧ); if (ok && si.isSlice && vx.IsValid() && vy.IsValid()) {
            ref var px = ref heap<reflect.Value>(out var Ꮡpx);
            px = vx.Addr();
            ref var py = ref heap<reflect.Value>(out var Ꮡpy);
            py = vy.Addr();
            var (eq, visited) = s.curPtrs.Push(px, py); if (visited) {
                s.report(eq, reportByCycle);
                return;
            }
            defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.Pop(ᴛ1, ᴛ2), Ꮡs.Value.curPtrs, px, py, ref ᒐ);
        }
    }

    if (Ꮡs.tryOptions(t, vx, vy)) {
        return;
    }

    if (s.tryMethod(t, vx, vy)) {
        return;
    }

    switch (t.Kind()) {
    case var ᴛ when ᴛ == reflect.Bool: {
        s.report(vx.Bool() == vy.Bool(), 0);
        break;
    }
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        s.report(vx.Int() == vy.Int(), 0);
        break;
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uintptr: {
        s.report(vx.Uint() == vy.Uint(), 0);
        break;
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        s.report(vx.Float() == vy.Float(), 0);
        break;
    }
    case var ᴛ when ᴛ == reflect.Complex64 || ᴛ == reflect.Complex128: {
        s.report(vx.Complex() == vy.Complex(), 0);
        break;
    }
    case var ᴛ when ᴛ == reflect.String: {
        s.report(vx.String() == vy.String(), 0);
        break;
    }
    case var ᴛ when ᴛ == reflect.Chan || ᴛ == reflect.UnsafePointer: {
        s.report(vx.Pointer() == vy.Pointer(), 0);
        break;
    }
    case var ᴛ when ᴛ == reflect.Func: {
        s.report(vx.IsNil() && vy.IsNil(), 0);
        break;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        Ꮡs.compareStruct(t, vx, vy);
        break;
    }
    case var ᴛ when ᴛ == reflect.Slice || ᴛ == reflect.Array: {
        Ꮡs.compareSlice(t, vx, vy);
        break;
    }
    case var ᴛ when ᴛ == reflect.Map: {
        Ꮡs.compareMap(t, vx, vy);
        break;
    }
    case var ᴛ when ᴛ == reflect.Ptr: {
        Ꮡs.comparePtr(t, vx, vy);
        break;
    }
    case var ᴛ when ᴛ == reflect.Interface: {
        Ꮡs.compareInterface(t, vx, vy);
        break;
    }
    default: {
        throw panic(fmt.Sprintf("%v kind not handled"u8, t.Kind()));
        break;
    }}

} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial bool tryOptions⁔(/*this*/ ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) {
    ref var s = ref Ꮡs.DerefOrNull();

    var opt = s.opts.filter(Ꮡs, t, vx, vy); if (opt != nil) {
        opt.apply(Ꮡs, vx, vy);
        return true;
    }
    return false;
}

internal static partial bool tryMethod⁔(/*this*/ ref state s, reflect.Type t, reflect.Value vx, reflect.Value vy) {
    var (m, ok) = t.MethodByName("Equal");
    if (!ok || !function.IsType(m.Type, function.EqualAssignable)) {
        return false;
    }

    var eq = s.callTTBFunc(m.Func, vx, vy);
    s.report(eq, reportByMethod);
    return true;
}

internal static partial reflect.Value callTRFunc⁔(/*this*/ ж<state> Ꮡs, reflect.Value f, reflect.Value v, Transform step) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (!s.dynChecker.Next()) {
        return f.Call([v])[0];
    }

    var c = new channel<reflect.Value>(0);
    goǃ((ᴛ1, ᴛ2, ᴛ3) => detectRaces(ᴛ1, ᴛ2, ᴛ3), c.AsSendOnly(), f, v);
    var got = ᐸꟷ(c);
    var want = f.Call([v])[0];
    (step.vx, step.vy) = (got, want); if (!Ꮡs.statelessCompare(step).Equal()) {
        (step.vx, step.vy) = (want, want); if (!Ꮡs.statelessCompare(step).Equal()) {
            return want;
        }
        throw panic(fmt.Sprintf("non-deterministic function detected: %s"u8, function.NameOf(f)));
    }
    return want;
}

internal static partial bool callTTBFunc⁔(/*this*/ ref state s, reflect.Value f, reflect.Value x, reflect.Value y) {
    if (!s.dynChecker.Next()) {
        return f.Call([x, y])[0].Bool();
    }

    var c = new channel<reflect.Value>(0);
    goǃ((ᴛ1, ᴛ2, ᴛ3, ᴛ4) => detectRaces(ᴛ1, ᴛ2, ᴛ3, ᴛ4), c.AsSendOnly(), f, y, x);
    var got = ᐸꟷ(c);
    var want = f.Call([x, y])[0].Bool();
    if (!got.IsValid() || got.Bool() != want) {
        throw panic(fmt.Sprintf("non-deterministic or non-symmetric function detected: %s"u8, function.NameOf(f)));
    }
    return want;
}

internal static void detectRaces(channel/*<-*/<reflect.Value> c, reflect.Value f, params ꓸꓸꓸreflectꓸValue vsʗp) { GoFrame ᒐ = default; try {
    var vs = vsʗp.slice();

    ref var ret = ref heap(new reflect.Value(), out var Ꮡret);
    var cʗ1 = c;
    defer([GoFunc("detectRaces.func1")] () => {
        recover();
        cʗ1.ᐸꟷ(Ꮡret.Value);
    }, ref ᒐ);
    ret = f.Call(vs)[0];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void compareStruct⁔(/*this*/ ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) {
    ref var s = ref Ꮡs.DerefOrNull();

    bool addr = default;
    reflect.Value vax = new(nil), vay = new(nil);

    bool mayForce = default, mayForceInit = default;
    var step = new StructField(Ꮡ(new structField()));
    for (nint i = 0; i < t.NumField(); i++) {
        step.typ = t.Field(i).Type;
        step.vx = vx.Field(i);
        step.vy = vy.Field(i);
        step.name = t.Field(i).Name;
        step.idx = i;
        step.unexported = !isExported(step.name);
        if (step.unexported) {
            if (step.name == "_"u8) {
                continue;
            }
            if (!vax.IsValid() || !vay.IsValid()) {
                addr = vx.CanAddr() || vy.CanAddr();
                vax = makeAddressable(vx);
                vay = makeAddressable(vy);
            }
            if (!mayForceInit) {
                foreach (var (_, xf) in range(s.exporters)) {
                    mayForce = mayForce || xf(t);
                }
                mayForceInit = true;
            }
            step.mayForce = mayForce;
            step.paddr = addr;
            step.pvx = vax;
            step.pvy = vay;
            step.field = t.Field(i);
        }
        Ꮡs.compareAny(step);
    }
}

internal static void compareSlice⁔(/*this*/ ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) {
    ref var s = ref Ꮡs.DerefOrNull();
    var indexesXᴷ = new stackAppend<nint>();
    var ignoredXᴷ = new stackAppend<bool>();
    var indexesYᴷ = new stackAppend<nint>();
    var ignoredYᴷ = new stackAppend<bool>();

    ref var isSlice = ref heap<bool>(t.Kind() == reflect.Slice, out var ᏑisSlice);
    if (isSlice && (vx.IsNil() || vy.IsNil())) {
        s.report(vx.IsNil() && vy.IsNil(), 0);
        return;
    }

    ref var step = ref heap<SliceIndex>(new SliceIndex(Ꮡ(new sliceIndex(pathStep: new pathStep(typ: t.Elem()), isSlice: isSlice))), out var Ꮡstep);
    var vxʗ1 = vx;
    var vyʗ1 = vy;
    [GoFunc("(*state).compareSlice.func1")] SliceIndex withIndexes(nint ixΔ1, nint iyΔ1) {
        if (ixΔ1 >= 0) {
            (Ꮡstep.Value.vx, Ꮡstep.Value.xkey) = (vxʗ1.Index(ixΔ1), ixΔ1);
        } else {
            (Ꮡstep.Value.vx, Ꮡstep.Value.xkey) = (new reflect.Value(), -1);
        }
        if (iyΔ1 >= 0) {
            (Ꮡstep.Value.vy, Ꮡstep.Value.ykey) = (vyʗ1.Index(iyΔ1), iyΔ1);
        } else {
            (Ꮡstep.Value.vy, Ꮡstep.Value.ykey) = (new reflect.Value(), -1);
        }
        return Ꮡstep.Value;
    }

    slice<nint> indexesX = default, indexesY = default;
    slice<bool> ignoredX = default, ignoredY = default;
    for (nint ixΔ2 = 0; ixΔ2 < vx.Len(); ixΔ2++) {
        var ignored = Ꮡs.statelessCompare(withIndexes(ixΔ2, -1)).NumDiff == 0;
        if (!ignored) {
            indexesX = append(indexesXᴷ, indexesX, ixΔ2);
        }
        ignoredX = append(ignoredXᴷ, ignoredX, ignored);
    }
    for (nint iyΔ2 = 0; iyΔ2 < vy.Len(); iyΔ2++) {
        var ignored = Ꮡs.statelessCompare(withIndexes(-1, iyΔ2)).NumDiff == 0;
        if (!ignored) {
            indexesY = append(indexesYᴷ, indexesY, iyΔ2);
        }
        ignoredY = append(ignoredYᴷ, ignoredY, ignored);
    }

    var indexesXʗ1 = indexesX;
    var indexesYʗ1 = indexesY;
    var withIndexesʗ1 = withIndexes;
    var edits = diff.Difference(len(indexesX), len(indexesY), [GoFunc("(*state).compareSlice.func2")] (nint ixΔ3, nint iyΔ3) => Ꮡs.statelessCompare(withIndexesʗ1(indexesXʗ1[ixΔ3], indexesYʗ1[iyΔ3])));

    nint ix = default, iy = default;
    while (ix < vx.Len() || iy < vy.Len()) {
        diff.EditType e = default;
        switch (ᐧ) {
        case {} when ix < len(ignoredX) && ignoredX[ix]: {
            e = diff.UniqueX;
            break;
        }
        case {} when iy < len(ignoredY) && ignoredY[iy]: {
            e = diff.UniqueY;
            break;
        }
        default: {
            (e, edits) = (edits[0], edits[1..]);
            break;
        }}

        switch (e) {
        case var ᴛ when ᴛ == diff.UniqueX: {
            Ꮡs.compareAny(withIndexes(ix, -1));
            ix++;
            break;
        }
        case var ᴛ when ᴛ == diff.UniqueY: {
            Ꮡs.compareAny(withIndexes(-1, iy));
            iy++;
            break;
        }
        default: {
            Ꮡs.compareAny(withIndexes(ix, iy));
            ix++;
            iy++;
            break;
        }}

    }
}

internal static void compareMap⁔(/*this*/ ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    if (vx.IsNil() || vy.IsNil()) {
        s.report(vx.IsNil() && vy.IsNil(), 0);
        return;
    }

    var (eq, visited) = s.curPtrs.Push(vx, vy); if (visited) {
        s.report(eq, reportByCycle);
        return;
    }
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.Pop(ᴛ1, ᴛ2), Ꮡs.Value.curPtrs, vx, vy, ref ᒐ);

    var step = new MapIndex(Ꮡ(new mapIndex(pathStep: new pathStep(typ: t.Elem()))));
    foreach (var (_, k) in range(value.SortKeys(appendꓸꓸꓸ(vx.MapKeys(), vy.MapKeys())))) {
        step.vx = vx.MapIndex(k);
        step.vy = vy.MapIndex(k);
        step.key = k;
        if (!step.vx.IsValid() && !step.vy.IsValid()) {
            @string help = "consider providing a Comparer to compare the map";
            throw panic(fmt.Sprintf("%#v has map key with NaNs\n%s"u8, s.curPath, help));
        }
        Ꮡs.compareAny(step);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void comparePtr⁔(/*this*/ ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    if (vx.IsNil() || vy.IsNil()) {
        s.report(vx.IsNil() && vy.IsNil(), 0);
        return;
    }

    var (eq, visited) = s.curPtrs.Push(vx, vy); if (visited) {
        s.report(eq, reportByCycle);
        return;
    }
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.Pop(ᴛ1, ᴛ2), Ꮡs.Value.curPtrs, vx, vy, ref ᒐ);

    (vx, vy) = (vx.Elem(), vy.Elem());
    Ꮡs.compareAny(new Indirect(Ꮡ(new indirect(new pathStep(t.Elem(), vx, vy)))));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void compareInterface⁔(/*this*/ ж<state> Ꮡs, reflect.Type t, reflect.Value vx, reflect.Value vy) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (vx.IsNil() || vy.IsNil()) {
        s.report(vx.IsNil() && vy.IsNil(), 0);
        return;
    }
    (vx, vy) = (vx.Elem(), vy.Elem());
    if (!AreEqual(vx.Type(), vy.Type())) {
        s.report(false, 0);
        return;
    }
    Ꮡs.compareAny(new TypeAssertion(Ꮡ(new typeAssertion(new pathStep(vx.Type(), vx, vy)))));
}

internal static void report⁔(/*this*/ ref state s, bool eq, resultFlags rf) {
    if ((resultFlags)(rf & reportByIgnore) == 0) {
        if (eq) {
            s.result.NumSame++;
            rf |= (resultFlags)(reportEqual);
        } else {
            s.result.NumDiff++;
            rf |= (resultFlags)(reportUnequal);
        }
    }
    foreach (var (_, r) in range(s.reporters)) {
        r.reporterIface.Report(new Result(flags: rf));
    }
}

partial struct recChecker {
    internal nint next;
}

internal static void Check⁔(/*this*/ ref recChecker rc, Path p) {
    var ssᴷ = new stackAppend<@string>();

    const nint minLen = /* 1 << 16 */ 65536;
    if (rc.next == 0) {
        rc.next = minLen;
    }
    if (len(p) < rc.next) {
        return;
    }
    rc.next <<= 1;

    slice<@string> ss = default;
    var m = new map<Option, nint>{};
    foreach (var (_, ps) in range<PathStep>(p)) {
        var (t, ok) = ps._<Transform>(ᐧ); if (ok) {
            var tΔ1 = t.Option();
            if (m[tΔ1] == 1) {
                var tf = tΔ1._<ж<transformer>>().fnc.Type();
                ss = append(ssᴷ, ss, fmt.Sprintf("%v: %v => %v"u8, tΔ1, tf.In(0), tf.Out(0)));
            }
            m[tΔ1]++;
        }
    }
    if (len(ss) > 0) {
        @string warning = "recursive set of Transformers detected";
        @string help = "consider using cmpopts.AcyclicTransformer";
        @string set = strings.Join(ss, "\n\t");
        throw panic(fmt.Sprintf("%s:\n\t%s\n%s"u8, warning, set, help));
    }
}

partial struct dynChecker {
    internal nint curr, next;
}

internal static bool Next⁔(/*this*/ ref dynChecker dc) {
    var ok = dc.curr == dc.next;
    if (ok) {
        dc.curr = 0;
        dc.next++;
    }
    dc.curr++;
    return ok;
}

internal static reflect.Value makeAddressable(reflect.Value v) {
    if (v.CanAddr()) {
        return v;
    }
    var vc = reflect.New(v.Type()).Elem();
    vc.Set(v);
    return vc;
}

} // end cmp_package
