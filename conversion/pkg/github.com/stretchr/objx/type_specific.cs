namespace go.github.com.stretchr;

using ꓸꓸꓸMap = variadic<objx_package.Map>;

partial class objx_package {

internal static map<@string, any> MSI⁔(/*this*/ ref Value v, params variadic<map<@string, any>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    {
        var (s, ok) = v.data._<map<@string, any>>(ᐧ); if (ok) {
            return s;
        }
    }
    {
        var (s, ok) = v.data._<Map>(ᐧ); if (ok) {
            return (map<@string, any>)s;
        }
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static map<@string, any> MustMSI⁔(/*this*/ ref Value v) {
    var (s, ok) = v.data._<Map>(ᐧ); if (ok) {
        return (map<@string, any>)s;
    }
    return v.data._<map<@string, any>>();
}

internal static slice<map<@string, any>> MSISlice⁔(/*this*/ ref Value v, params variadic<slice<map<@string, any>>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (sΔ1, ok) = v.data._<slice<map<@string, any>>>(ᐧ); if (ok) {
        return sΔ1;
    }

    var s = v.ObjxMapSlice();
    if (s == nil) {
        if (len(optionalDefault) == 1) {
            return optionalDefault[0];
        }
        return default;
    }

    var result = new slice<map<@string, any>>(len(s));
    foreach (var i in range(len(s))) {
        result[i] = s[i].Value().MSI();
    }
    return result;
}

internal static slice<map<@string, any>> MustMSISlice⁔(/*this*/ ref Value v) {
    var s = v.MSISlice(); if (s != nil) {
        return s;
    }

    return v.data._<slice<map<@string, any>>>();
}

internal static bool IsMSI⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<map<@string, any>>(ᐧ);
    if (!ok) {
        (_, ok) = v.data._<Map>(ᐧ);
    }
    return ok;
}

internal static bool IsMSISlice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<map<@string, any>>>(ᐧ);
    if (!ok) {
        (_, ok) = v.data._<slice<Map>>(ᐧ);
        if (!ok) {
            var (s, okΔ1) = v.data._<slice<any>>(ᐧ);
            if (okΔ1) {
                foreach (var i in range(len(s))) {
                    switch (s[i].type()) {
                    case Map: {
                        break;
                    }
                    case map<@string, any>: {
                        break;
                    }
                    default: {
                        return false;
                    }}

                }
                return true;
            }
        }
    }
    return ok;
}

internal static ж<Value> EachMSI⁔(/*this*/ ж<Value> Ꮡv, Func<nint, map<@string, any>, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustMSISlice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereMSI⁔(/*this*/ ж<Value> Ꮡv, Func<nint, map<@string, any>, bool> decider) {
    ref var selected = ref heap<slice<map<@string, any>>>(out var Ꮡselected);
    Ꮡv.EachMSI([GoFunc("(*Value).WhereMSI.func1")] (nint index, map<@string, any> val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupMSI⁔(/*this*/ ж<Value> Ꮡv, Func<nint, map<@string, any>, @string> grouper) {
    var groups = new map<@string, slice<map<@string, any>>>();
    var groupsʗ1 = groups;
    Ꮡv.EachMSI([GoFunc("(*Value).GroupMSI.func1")] (nint index, map<@string, any> val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<map<@string, any>>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceMSI⁔(/*this*/ ж<Value> Ꮡv, Func<nint, map<@string, any>, map<@string, any>> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustMSISlice();
    var replaced = new slice<map<@string, any>>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachMSI([GoFunc("(*Value).ReplaceMSI.func1")] (nint index, map<@string, any> val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectMSI⁔(/*this*/ ж<Value> Ꮡv, Func<nint, map<@string, any>, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustMSISlice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachMSI([GoFunc("(*Value).CollectMSI.func1")] (nint index, map<@string, any> val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static Map ObjxMap⁔(/*this*/ ref Value v, params ꓸꓸꓸMap optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    {
        var (s, ok) = v.data._<Map>(ᐧ); if (ok) {
            return s;
        }
    }
    {
        var (s, ok) = v.data._<map<@string, any>>(ᐧ); if (ok) {
            return s;
        }
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return New(default);
}

internal static Map MustObjxMap⁔(/*this*/ ref Value v) {
    var (s, ok) = v.data._<map<@string, any>>(ᐧ); if (ok) {
        return s;
    }
    return v.data._<Map>();
}

internal static slice<Map> ObjxMapSlice⁔(/*this*/ ref Value v, params variadic<slice<Map>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (sΔ1, okΔ1) = v.data._<slice<Map>>(ᐧ); if (okΔ1) {
        return sΔ1;
    }

    var (sΔ2, okΔ2) = v.data._<slice<map<@string, any>>>(ᐧ); if (okΔ2) {
        var resultΔ1 = new slice<Map>(len(sΔ2));
        foreach (var i in range(len(sΔ2))) {
            resultΔ1[i] = sΔ2[i];
        }
        return resultΔ1;
    }

    var (s, ok) = v.data._<slice<any>>(ᐧ);
    if (!ok) {
        if (len(optionalDefault) == 1) {
            return optionalDefault[0];
        }
        return default;
    }

    var result = new slice<Map>(len(s));
    foreach (var i in range(len(s))) {
        switch (s[i].type()) {
        case Map: {
            result[i] = s[i]._<Map>();
            break;
        }
        case map<@string, any>: {
            result[i] = New(s[i]);
            break;
        }
        default: {
            return default;
        }}

    }
    return result;
}

internal static slice<Map> MustObjxMapSlice⁔(/*this*/ ref Value v) {
    var s = v.ObjxMapSlice(); if (s != nil) {
        return s;
    }
    return v.data._<slice<Map>>();
}

internal static bool IsObjxMap⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<Map>(ᐧ);
    if (!ok) {
        (_, ok) = v.data._<map<@string, any>>(ᐧ);
    }
    return ok;
}

internal static bool IsObjxMapSlice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<Map>>(ᐧ);
    if (!ok) {
        (_, ok) = v.data._<slice<map<@string, any>>>(ᐧ);
        if (!ok) {
            var (s, okΔ1) = v.data._<slice<any>>(ᐧ);
            if (okΔ1) {
                foreach (var i in range(len(s))) {
                    switch (s[i].type()) {
                    case Map: {
                        break;
                    }
                    case map<@string, any>: {
                        break;
                    }
                    default: {
                        return false;
                    }}

                }
                return true;
            }
        }
    }

    return ok;
}

internal static ж<Value> EachObjxMap⁔(/*this*/ ж<Value> Ꮡv, Func<nint, Map, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustObjxMapSlice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereObjxMap⁔(/*this*/ ж<Value> Ꮡv, Func<nint, Map, bool> decider) {
    ref var selected = ref heap<slice<Map>>(out var Ꮡselected);
    Ꮡv.EachObjxMap([GoFunc("(*Value).WhereObjxMap.func1")] (nint index, Map val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupObjxMap⁔(/*this*/ ж<Value> Ꮡv, Func<nint, Map, @string> grouper) {
    var groups = new map<@string, slice<Map>>();
    var groupsʗ1 = groups;
    Ꮡv.EachObjxMap([GoFunc("(*Value).GroupObjxMap.func1")] (nint index, Map val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<Map>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceObjxMap⁔(/*this*/ ж<Value> Ꮡv, Func<nint, Map, Map> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustObjxMapSlice();
    var replaced = new slice<Map>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachObjxMap([GoFunc("(*Value).ReplaceObjxMap.func1")] (nint index, Map val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectObjxMap⁔(/*this*/ ж<Value> Ꮡv, Func<nint, Map, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustObjxMapSlice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachObjxMap([GoFunc("(*Value).CollectObjxMap.func1")] (nint index, Map val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

} // end objx_package
