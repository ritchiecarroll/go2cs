namespace go.github.com.stretchr;

using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸbool = variadic<bool>;
using ꓸꓸꓸcomplex128 = variadic<complex128>;
using ꓸꓸꓸcomplex64 = variadic<complex64>;
using ꓸꓸꓸfloat32 = variadic<float32>;
using ꓸꓸꓸfloat64 = variadic<float64>;
using ꓸꓸꓸint16 = variadic<int16>;
using ꓸꓸꓸint32 = variadic<int32>;
using ꓸꓸꓸint64 = variadic<int64>;
using ꓸꓸꓸint8 = variadic<int8>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸnuint = variadic<nuint>;
using ꓸꓸꓸstring = variadic<@string>;
using ꓸꓸꓸuint16 = variadic<uint16>;
using ꓸꓸꓸuint32 = variadic<uint32>;
using ꓸꓸꓸuint64 = variadic<uint64>;
using ꓸꓸꓸuint8 = variadic<uint8>;
using ꓸꓸꓸuintptr = variadic<uintptr>;

partial class objx_package {

internal static any Inter⁔(/*this*/ ref Value v, params ꓸꓸꓸany optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<any>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static any MustInter⁔(/*this*/ ref Value v) {
    return v.data._<any>();
}

internal static slice<any> InterSlice⁔(/*this*/ ref Value v, params variadic<slice<any>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<any>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<any> MustInterSlice⁔(/*this*/ ref Value v) {
    return v.data._<slice<any>>();
}

internal static bool IsInter⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<any>(ᐧ);
    return ok;
}

internal static bool IsInterSlice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<any>>(ᐧ);
    return ok;
}

internal static ж<Value> EachInter⁔(/*this*/ ж<Value> Ꮡv, Func<nint, any, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustInterSlice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereInter⁔(/*this*/ ж<Value> Ꮡv, Func<nint, any, bool> decider) {
    ref var selected = ref heap<slice<any>>(out var Ꮡselected);
    Ꮡv.EachInter([GoFunc("(*Value).WhereInter.func1")] (nint index, any val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupInter⁔(/*this*/ ж<Value> Ꮡv, Func<nint, any, @string> grouper) {
    var groups = new map<@string, slice<any>>();
    var groupsʗ1 = groups;
    Ꮡv.EachInter([GoFunc("(*Value).GroupInter.func1")] (nint index, any val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<any>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceInter⁔(/*this*/ ж<Value> Ꮡv, Func<nint, any, any> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustInterSlice();
    var replaced = new slice<any>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachInter([GoFunc("(*Value).ReplaceInter.func1")] (nint index, any val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectInter⁔(/*this*/ ж<Value> Ꮡv, Func<nint, any, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustInterSlice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachInter([GoFunc("(*Value).CollectInter.func1")] (nint index, any val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static bool Bool⁔(/*this*/ ref Value v, params ꓸꓸꓸbool optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<bool>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return false;
}

internal static bool MustBool⁔(/*this*/ ref Value v) {
    return v.data._<bool>();
}

internal static slice<bool> BoolSlice⁔(/*this*/ ref Value v, params variadic<slice<bool>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<bool>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<bool> MustBoolSlice⁔(/*this*/ ref Value v) {
    return v.data._<slice<bool>>();
}

internal static bool IsBool⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<bool>(ᐧ);
    return ok;
}

internal static bool IsBoolSlice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<bool>>(ᐧ);
    return ok;
}

internal static ж<Value> EachBool⁔(/*this*/ ж<Value> Ꮡv, Func<nint, bool, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustBoolSlice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereBool⁔(/*this*/ ж<Value> Ꮡv, Func<nint, bool, bool> decider) {
    ref var selected = ref heap<slice<bool>>(out var Ꮡselected);
    Ꮡv.EachBool([GoFunc("(*Value).WhereBool.func1")] (nint index, bool val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupBool⁔(/*this*/ ж<Value> Ꮡv, Func<nint, bool, @string> grouper) {
    var groups = new map<@string, slice<bool>>();
    var groupsʗ1 = groups;
    Ꮡv.EachBool([GoFunc("(*Value).GroupBool.func1")] (nint index, bool val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<bool>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceBool⁔(/*this*/ ж<Value> Ꮡv, Func<nint, bool, bool> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustBoolSlice();
    var replaced = new slice<bool>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachBool([GoFunc("(*Value).ReplaceBool.func1")] (nint index, bool val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectBool⁔(/*this*/ ж<Value> Ꮡv, Func<nint, bool, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustBoolSlice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachBool([GoFunc("(*Value).CollectBool.func1")] (nint index, bool val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static @string Str⁔(/*this*/ ref Value v, params ꓸꓸꓸstring optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<@string>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return "";
}

internal static @string MustStr⁔(/*this*/ ref Value v) {
    return v.data._<@string>();
}

internal static slice<@string> StrSlice⁔(/*this*/ ref Value v, params variadic<slice<@string>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<@string>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<@string> MustStrSlice⁔(/*this*/ ref Value v) {
    return v.data._<slice<@string>>();
}

internal static bool IsStr⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<@string>(ᐧ);
    return ok;
}

internal static bool IsStrSlice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<@string>>(ᐧ);
    return ok;
}

internal static ж<Value> EachStr⁔(/*this*/ ж<Value> Ꮡv, Func<nint, @string, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustStrSlice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereStr⁔(/*this*/ ж<Value> Ꮡv, Func<nint, @string, bool> decider) {
    ref var selected = ref heap<slice<@string>>(out var Ꮡselected);
    Ꮡv.EachStr([GoFunc("(*Value).WhereStr.func1")] (nint index, @string val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupStr⁔(/*this*/ ж<Value> Ꮡv, Func<nint, @string, @string> grouper) {
    var groups = new map<@string, slice<@string>>();
    var groupsʗ1 = groups;
    Ꮡv.EachStr([GoFunc("(*Value).GroupStr.func1")] (nint index, @string val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<@string>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceStr⁔(/*this*/ ж<Value> Ꮡv, Func<nint, @string, @string> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustStrSlice();
    var replaced = new slice<@string>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachStr([GoFunc("(*Value).ReplaceStr.func1")] (nint index, @string val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectStr⁔(/*this*/ ж<Value> Ꮡv, Func<nint, @string, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustStrSlice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachStr([GoFunc("(*Value).CollectStr.func1")] (nint index, @string val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static nint Int⁔(/*this*/ ref Value v, params ꓸꓸꓸnint optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    {
        var (s, ok) = v.data._<nint>(ᐧ); if (ok) {
            return s;
        }
    }
    {
        var (s, ok) = v.data._<float64>(ᐧ); if (ok) {
            if ((float64)trunc<nint>(s) == s) {
                return trunc<nint>(s);
            }
        }
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static nint MustInt⁔(/*this*/ ref Value v) {
    var (s, ok) = v.data._<float64>(ᐧ); if (ok) {
        if ((float64)trunc<nint>(s) == s) {
            return trunc<nint>(s);
        }
    }
    return v.data._<nint>();
}

internal static slice<nint> IntSlice⁔(/*this*/ ref Value v, params variadic<slice<nint>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<nint>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<nint> MustIntSlice⁔(/*this*/ ref Value v) {
    return v.data._<slice<nint>>();
}

internal static bool IsInt⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<nint>(ᐧ);
    return ok;
}

internal static bool IsIntSlice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<nint>>(ᐧ);
    return ok;
}

internal static ж<Value> EachInt⁔(/*this*/ ж<Value> Ꮡv, Func<nint, nint, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustIntSlice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereInt⁔(/*this*/ ж<Value> Ꮡv, Func<nint, nint, bool> decider) {
    ref var selected = ref heap<slice<nint>>(out var Ꮡselected);
    Ꮡv.EachInt([GoFunc("(*Value).WhereInt.func1")] (nint index, nint val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupInt⁔(/*this*/ ж<Value> Ꮡv, Func<nint, nint, @string> grouper) {
    var groups = new map<@string, slice<nint>>();
    var groupsʗ1 = groups;
    Ꮡv.EachInt([GoFunc("(*Value).GroupInt.func1")] (nint index, nint val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<nint>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceInt⁔(/*this*/ ж<Value> Ꮡv, Func<nint, nint, nint> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustIntSlice();
    var replaced = new slice<nint>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachInt([GoFunc("(*Value).ReplaceInt.func1")] (nint index, nint val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectInt⁔(/*this*/ ж<Value> Ꮡv, Func<nint, nint, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustIntSlice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachInt([GoFunc("(*Value).CollectInt.func1")] (nint index, nint val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static int8 Int8⁔(/*this*/ ref Value v, params ꓸꓸꓸint8 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<int8>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static int8 MustInt8⁔(/*this*/ ref Value v) {
    return v.data._<int8>();
}

internal static slice<int8> Int8Slice⁔(/*this*/ ref Value v, params variadic<slice<int8>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<int8>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<int8> MustInt8Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<int8>>();
}

internal static bool IsInt8⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<int8>(ᐧ);
    return ok;
}

internal static bool IsInt8Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<int8>>(ᐧ);
    return ok;
}

internal static ж<Value> EachInt8⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int8, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustInt8Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereInt8⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int8, bool> decider) {
    ref var selected = ref heap<slice<int8>>(out var Ꮡselected);
    Ꮡv.EachInt8([GoFunc("(*Value).WhereInt8.func1")] (nint index, int8 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupInt8⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int8, @string> grouper) {
    var groups = new map<@string, slice<int8>>();
    var groupsʗ1 = groups;
    Ꮡv.EachInt8([GoFunc("(*Value).GroupInt8.func1")] (nint index, int8 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<int8>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceInt8⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int8, int8> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustInt8Slice();
    var replaced = new slice<int8>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachInt8([GoFunc("(*Value).ReplaceInt8.func1")] (nint index, int8 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectInt8⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int8, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustInt8Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachInt8([GoFunc("(*Value).CollectInt8.func1")] (nint index, int8 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static int16 Int16⁔(/*this*/ ref Value v, params ꓸꓸꓸint16 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<int16>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static int16 MustInt16⁔(/*this*/ ref Value v) {
    return v.data._<int16>();
}

internal static slice<int16> Int16Slice⁔(/*this*/ ref Value v, params variadic<slice<int16>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<int16>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<int16> MustInt16Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<int16>>();
}

internal static bool IsInt16⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<int16>(ᐧ);
    return ok;
}

internal static bool IsInt16Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<int16>>(ᐧ);
    return ok;
}

internal static ж<Value> EachInt16⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int16, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustInt16Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereInt16⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int16, bool> decider) {
    ref var selected = ref heap<slice<int16>>(out var Ꮡselected);
    Ꮡv.EachInt16([GoFunc("(*Value).WhereInt16.func1")] (nint index, int16 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupInt16⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int16, @string> grouper) {
    var groups = new map<@string, slice<int16>>();
    var groupsʗ1 = groups;
    Ꮡv.EachInt16([GoFunc("(*Value).GroupInt16.func1")] (nint index, int16 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<int16>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceInt16⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int16, int16> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustInt16Slice();
    var replaced = new slice<int16>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachInt16([GoFunc("(*Value).ReplaceInt16.func1")] (nint index, int16 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectInt16⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int16, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustInt16Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachInt16([GoFunc("(*Value).CollectInt16.func1")] (nint index, int16 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static int32 Int32⁔(/*this*/ ref Value v, params ꓸꓸꓸint32 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<int32>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static int32 MustInt32⁔(/*this*/ ref Value v) {
    return v.data._<int32>();
}

internal static slice<int32> Int32Slice⁔(/*this*/ ref Value v, params variadic<slice<int32>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<int32>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<int32> MustInt32Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<int32>>();
}

internal static bool IsInt32⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<int32>(ᐧ);
    return ok;
}

internal static bool IsInt32Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<int32>>(ᐧ);
    return ok;
}

internal static ж<Value> EachInt32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int32, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustInt32Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereInt32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int32, bool> decider) {
    ref var selected = ref heap<slice<int32>>(out var Ꮡselected);
    Ꮡv.EachInt32([GoFunc("(*Value).WhereInt32.func1")] (nint index, int32 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupInt32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int32, @string> grouper) {
    var groups = new map<@string, slice<int32>>();
    var groupsʗ1 = groups;
    Ꮡv.EachInt32([GoFunc("(*Value).GroupInt32.func1")] (nint index, int32 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<int32>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceInt32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int32, int32> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustInt32Slice();
    var replaced = new slice<int32>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachInt32([GoFunc("(*Value).ReplaceInt32.func1")] (nint index, int32 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectInt32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int32, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustInt32Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachInt32([GoFunc("(*Value).CollectInt32.func1")] (nint index, int32 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static int64 Int64⁔(/*this*/ ref Value v, params ꓸꓸꓸint64 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<int64>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static int64 MustInt64⁔(/*this*/ ref Value v) {
    return v.data._<int64>();
}

internal static slice<int64> Int64Slice⁔(/*this*/ ref Value v, params variadic<slice<int64>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<int64>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<int64> MustInt64Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<int64>>();
}

internal static bool IsInt64⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<int64>(ᐧ);
    return ok;
}

internal static bool IsInt64Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<int64>>(ᐧ);
    return ok;
}

internal static ж<Value> EachInt64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int64, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustInt64Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereInt64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int64, bool> decider) {
    ref var selected = ref heap<slice<int64>>(out var Ꮡselected);
    Ꮡv.EachInt64([GoFunc("(*Value).WhereInt64.func1")] (nint index, int64 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupInt64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int64, @string> grouper) {
    var groups = new map<@string, slice<int64>>();
    var groupsʗ1 = groups;
    Ꮡv.EachInt64([GoFunc("(*Value).GroupInt64.func1")] (nint index, int64 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<int64>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceInt64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int64, int64> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustInt64Slice();
    var replaced = new slice<int64>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachInt64([GoFunc("(*Value).ReplaceInt64.func1")] (nint index, int64 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectInt64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, int64, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustInt64Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachInt64([GoFunc("(*Value).CollectInt64.func1")] (nint index, int64 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static nuint Uint⁔(/*this*/ ref Value v, params ꓸꓸꓸnuint optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<nuint>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static nuint MustUint⁔(/*this*/ ref Value v) {
    return v.data._<nuint>();
}

internal static slice<nuint> UintSlice⁔(/*this*/ ref Value v, params variadic<slice<nuint>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<nuint>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<nuint> MustUintSlice⁔(/*this*/ ref Value v) {
    return v.data._<slice<nuint>>();
}

internal static bool IsUint⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<nuint>(ᐧ);
    return ok;
}

internal static bool IsUintSlice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<nuint>>(ᐧ);
    return ok;
}

internal static ж<Value> EachUint⁔(/*this*/ ж<Value> Ꮡv, Func<nint, nuint, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustUintSlice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereUint⁔(/*this*/ ж<Value> Ꮡv, Func<nint, nuint, bool> decider) {
    ref var selected = ref heap<slice<nuint>>(out var Ꮡselected);
    Ꮡv.EachUint([GoFunc("(*Value).WhereUint.func1")] (nint index, nuint val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupUint⁔(/*this*/ ж<Value> Ꮡv, Func<nint, nuint, @string> grouper) {
    var groups = new map<@string, slice<nuint>>();
    var groupsʗ1 = groups;
    Ꮡv.EachUint([GoFunc("(*Value).GroupUint.func1")] (nint index, nuint val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<nuint>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceUint⁔(/*this*/ ж<Value> Ꮡv, Func<nint, nuint, nuint> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUintSlice();
    var replaced = new slice<nuint>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachUint([GoFunc("(*Value).ReplaceUint.func1")] (nint index, nuint val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectUint⁔(/*this*/ ж<Value> Ꮡv, Func<nint, nuint, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUintSlice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachUint([GoFunc("(*Value).CollectUint.func1")] (nint index, nuint val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static uint8 Uint8⁔(/*this*/ ref Value v, params ꓸꓸꓸuint8 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<uint8>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static uint8 MustUint8⁔(/*this*/ ref Value v) {
    return v.data._<uint8>();
}

internal static slice<uint8> Uint8Slice⁔(/*this*/ ref Value v, params variadic<slice<uint8>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<uint8>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<uint8> MustUint8Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<uint8>>();
}

internal static bool IsUint8⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<uint8>(ᐧ);
    return ok;
}

internal static bool IsUint8Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<uint8>>(ᐧ);
    return ok;
}

internal static ж<Value> EachUint8⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint8, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustUint8Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereUint8⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint8, bool> decider) {
    ref var selected = ref heap<slice<uint8>>(out var Ꮡselected);
    Ꮡv.EachUint8([GoFunc("(*Value).WhereUint8.func1")] (nint index, uint8 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupUint8⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint8, @string> grouper) {
    var groups = new map<@string, slice<uint8>>();
    var groupsʗ1 = groups;
    Ꮡv.EachUint8([GoFunc("(*Value).GroupUint8.func1")] (nint index, uint8 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<uint8>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceUint8⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint8, uint8> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUint8Slice();
    var replaced = new slice<uint8>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachUint8([GoFunc("(*Value).ReplaceUint8.func1")] (nint index, uint8 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectUint8⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint8, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUint8Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachUint8([GoFunc("(*Value).CollectUint8.func1")] (nint index, uint8 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static uint16 Uint16⁔(/*this*/ ref Value v, params ꓸꓸꓸuint16 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<uint16>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static uint16 MustUint16⁔(/*this*/ ref Value v) {
    return v.data._<uint16>();
}

internal static slice<uint16> Uint16Slice⁔(/*this*/ ref Value v, params variadic<slice<uint16>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<uint16>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<uint16> MustUint16Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<uint16>>();
}

internal static bool IsUint16⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<uint16>(ᐧ);
    return ok;
}

internal static bool IsUint16Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<uint16>>(ᐧ);
    return ok;
}

internal static ж<Value> EachUint16⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint16, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustUint16Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereUint16⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint16, bool> decider) {
    ref var selected = ref heap<slice<uint16>>(out var Ꮡselected);
    Ꮡv.EachUint16([GoFunc("(*Value).WhereUint16.func1")] (nint index, uint16 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupUint16⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint16, @string> grouper) {
    var groups = new map<@string, slice<uint16>>();
    var groupsʗ1 = groups;
    Ꮡv.EachUint16([GoFunc("(*Value).GroupUint16.func1")] (nint index, uint16 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<uint16>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceUint16⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint16, uint16> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUint16Slice();
    var replaced = new slice<uint16>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachUint16([GoFunc("(*Value).ReplaceUint16.func1")] (nint index, uint16 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectUint16⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint16, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUint16Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachUint16([GoFunc("(*Value).CollectUint16.func1")] (nint index, uint16 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static uint32 Uint32⁔(/*this*/ ref Value v, params ꓸꓸꓸuint32 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<uint32>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static uint32 MustUint32⁔(/*this*/ ref Value v) {
    return v.data._<uint32>();
}

internal static slice<uint32> Uint32Slice⁔(/*this*/ ref Value v, params variadic<slice<uint32>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<uint32>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<uint32> MustUint32Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<uint32>>();
}

internal static bool IsUint32⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<uint32>(ᐧ);
    return ok;
}

internal static bool IsUint32Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<uint32>>(ᐧ);
    return ok;
}

internal static ж<Value> EachUint32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint32, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustUint32Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereUint32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint32, bool> decider) {
    ref var selected = ref heap<slice<uint32>>(out var Ꮡselected);
    Ꮡv.EachUint32([GoFunc("(*Value).WhereUint32.func1")] (nint index, uint32 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupUint32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint32, @string> grouper) {
    var groups = new map<@string, slice<uint32>>();
    var groupsʗ1 = groups;
    Ꮡv.EachUint32([GoFunc("(*Value).GroupUint32.func1")] (nint index, uint32 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<uint32>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceUint32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint32, uint32> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUint32Slice();
    var replaced = new slice<uint32>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachUint32([GoFunc("(*Value).ReplaceUint32.func1")] (nint index, uint32 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectUint32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint32, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUint32Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachUint32([GoFunc("(*Value).CollectUint32.func1")] (nint index, uint32 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static uint64 Uint64⁔(/*this*/ ref Value v, params ꓸꓸꓸuint64 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<uint64>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static uint64 MustUint64⁔(/*this*/ ref Value v) {
    return v.data._<uint64>();
}

internal static slice<uint64> Uint64Slice⁔(/*this*/ ref Value v, params variadic<slice<uint64>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<uint64>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<uint64> MustUint64Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<uint64>>();
}

internal static bool IsUint64⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<uint64>(ᐧ);
    return ok;
}

internal static bool IsUint64Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<uint64>>(ᐧ);
    return ok;
}

internal static ж<Value> EachUint64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint64, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustUint64Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereUint64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint64, bool> decider) {
    ref var selected = ref heap<slice<uint64>>(out var Ꮡselected);
    Ꮡv.EachUint64([GoFunc("(*Value).WhereUint64.func1")] (nint index, uint64 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupUint64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint64, @string> grouper) {
    var groups = new map<@string, slice<uint64>>();
    var groupsʗ1 = groups;
    Ꮡv.EachUint64([GoFunc("(*Value).GroupUint64.func1")] (nint index, uint64 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<uint64>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceUint64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint64, uint64> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUint64Slice();
    var replaced = new slice<uint64>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachUint64([GoFunc("(*Value).ReplaceUint64.func1")] (nint index, uint64 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectUint64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uint64, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUint64Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachUint64([GoFunc("(*Value).CollectUint64.func1")] (nint index, uint64 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static uintptr Uintptr⁔(/*this*/ ref Value v, params ꓸꓸꓸuintptr optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<uintptr>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0;
}

internal static uintptr MustUintptr⁔(/*this*/ ref Value v) {
    return v.data._<uintptr>();
}

internal static slice<uintptr> UintptrSlice⁔(/*this*/ ref Value v, params variadic<slice<uintptr>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<uintptr>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<uintptr> MustUintptrSlice⁔(/*this*/ ref Value v) {
    return v.data._<slice<uintptr>>();
}

internal static bool IsUintptr⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<uintptr>(ᐧ);
    return ok;
}

internal static bool IsUintptrSlice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<uintptr>>(ᐧ);
    return ok;
}

internal static ж<Value> EachUintptr⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uintptr, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustUintptrSlice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereUintptr⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uintptr, bool> decider) {
    ref var selected = ref heap<slice<uintptr>>(out var Ꮡselected);
    Ꮡv.EachUintptr([GoFunc("(*Value).WhereUintptr.func1")] (nint index, uintptr val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupUintptr⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uintptr, @string> grouper) {
    var groups = new map<@string, slice<uintptr>>();
    var groupsʗ1 = groups;
    Ꮡv.EachUintptr([GoFunc("(*Value).GroupUintptr.func1")] (nint index, uintptr val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<uintptr>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceUintptr⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uintptr, uintptr> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUintptrSlice();
    var replaced = new slice<uintptr>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachUintptr([GoFunc("(*Value).ReplaceUintptr.func1")] (nint index, uintptr val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectUintptr⁔(/*this*/ ж<Value> Ꮡv, Func<nint, uintptr, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustUintptrSlice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachUintptr([GoFunc("(*Value).CollectUintptr.func1")] (nint index, uintptr val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static float32 Float32⁔(/*this*/ ref Value v, params ꓸꓸꓸfloat32 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<float32>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0F;
}

internal static float32 MustFloat32⁔(/*this*/ ref Value v) {
    return v.data._<float32>();
}

internal static slice<float32> Float32Slice⁔(/*this*/ ref Value v, params variadic<slice<float32>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<float32>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<float32> MustFloat32Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<float32>>();
}

internal static bool IsFloat32⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<float32>(ᐧ);
    return ok;
}

internal static bool IsFloat32Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<float32>>(ᐧ);
    return ok;
}

internal static ж<Value> EachFloat32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, float32, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustFloat32Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereFloat32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, float32, bool> decider) {
    ref var selected = ref heap<slice<float32>>(out var Ꮡselected);
    Ꮡv.EachFloat32([GoFunc("(*Value).WhereFloat32.func1")] (nint index, float32 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupFloat32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, float32, @string> grouper) {
    var groups = new map<@string, slice<float32>>();
    var groupsʗ1 = groups;
    Ꮡv.EachFloat32([GoFunc("(*Value).GroupFloat32.func1")] (nint index, float32 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<float32>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceFloat32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, float32, float32> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustFloat32Slice();
    var replaced = new slice<float32>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachFloat32([GoFunc("(*Value).ReplaceFloat32.func1")] (nint index, float32 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectFloat32⁔(/*this*/ ж<Value> Ꮡv, Func<nint, float32, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustFloat32Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachFloat32([GoFunc("(*Value).CollectFloat32.func1")] (nint index, float32 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static float64 Float64⁔(/*this*/ ref Value v, params ꓸꓸꓸfloat64 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<float64>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0D;
}

internal static float64 MustFloat64⁔(/*this*/ ref Value v) {
    return v.data._<float64>();
}

internal static slice<float64> Float64Slice⁔(/*this*/ ref Value v, params variadic<slice<float64>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<float64>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<float64> MustFloat64Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<float64>>();
}

internal static bool IsFloat64⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<float64>(ᐧ);
    return ok;
}

internal static bool IsFloat64Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<float64>>(ᐧ);
    return ok;
}

internal static ж<Value> EachFloat64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, float64, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustFloat64Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereFloat64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, float64, bool> decider) {
    ref var selected = ref heap<slice<float64>>(out var Ꮡselected);
    Ꮡv.EachFloat64([GoFunc("(*Value).WhereFloat64.func1")] (nint index, float64 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupFloat64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, float64, @string> grouper) {
    var groups = new map<@string, slice<float64>>();
    var groupsʗ1 = groups;
    Ꮡv.EachFloat64([GoFunc("(*Value).GroupFloat64.func1")] (nint index, float64 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<float64>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceFloat64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, float64, float64> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustFloat64Slice();
    var replaced = new slice<float64>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachFloat64([GoFunc("(*Value).ReplaceFloat64.func1")] (nint index, float64 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectFloat64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, float64, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustFloat64Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachFloat64([GoFunc("(*Value).CollectFloat64.func1")] (nint index, float64 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static complex64 Complex64⁔(/*this*/ ref Value v, params ꓸꓸꓸcomplex64 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<complex64>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0F;
}

internal static complex64 MustComplex64⁔(/*this*/ ref Value v) {
    return v.data._<complex64>();
}

internal static slice<complex64> Complex64Slice⁔(/*this*/ ref Value v, params variadic<slice<complex64>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<complex64>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<complex64> MustComplex64Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<complex64>>();
}

internal static bool IsComplex64⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<complex64>(ᐧ);
    return ok;
}

internal static bool IsComplex64Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<complex64>>(ᐧ);
    return ok;
}

internal static ж<Value> EachComplex64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, complex64, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustComplex64Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereComplex64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, complex64, bool> decider) {
    ref var selected = ref heap<slice<complex64>>(out var Ꮡselected);
    Ꮡv.EachComplex64([GoFunc("(*Value).WhereComplex64.func1")] (nint index, complex64 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupComplex64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, complex64, @string> grouper) {
    var groups = new map<@string, slice<complex64>>();
    var groupsʗ1 = groups;
    Ꮡv.EachComplex64([GoFunc("(*Value).GroupComplex64.func1")] (nint index, complex64 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<complex64>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceComplex64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, complex64, complex64> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustComplex64Slice();
    var replaced = new slice<complex64>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachComplex64([GoFunc("(*Value).ReplaceComplex64.func1")] (nint index, complex64 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectComplex64⁔(/*this*/ ж<Value> Ꮡv, Func<nint, complex64, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustComplex64Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachComplex64([GoFunc("(*Value).CollectComplex64.func1")] (nint index, complex64 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

internal static complex128 Complex128⁔(/*this*/ ref Value v, params ꓸꓸꓸcomplex128 optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<complex128>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return 0D;
}

internal static complex128 MustComplex128⁔(/*this*/ ref Value v) {
    return v.data._<complex128>();
}

internal static slice<complex128> Complex128Slice⁔(/*this*/ ref Value v, params variadic<slice<complex128>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    var (s, ok) = v.data._<slice<complex128>>(ᐧ); if (ok) {
        return s;
    }
    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }
    return default;
}

internal static slice<complex128> MustComplex128Slice⁔(/*this*/ ref Value v) {
    return v.data._<slice<complex128>>();
}

internal static bool IsComplex128⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<complex128>(ᐧ);
    return ok;
}

internal static bool IsComplex128Slice⁔(/*this*/ ref Value v) {
    var (_, ok) = v.data._<slice<complex128>>(ᐧ);
    return ok;
}

internal static ж<Value> EachComplex128⁔(/*this*/ ж<Value> Ꮡv, Func<nint, complex128, bool> callback) {
    ref var v = ref Ꮡv.DerefOrNull();

    foreach (var (index, val) in range(v.MustComplex128Slice())) {
        var carryon = callback(index, val);
        if (!carryon) {
            break;
        }
    }
    return Ꮡv;
}

internal static ж<Value> WhereComplex128⁔(/*this*/ ж<Value> Ꮡv, Func<nint, complex128, bool> decider) {
    ref var selected = ref heap<slice<complex128>>(out var Ꮡselected);
    Ꮡv.EachComplex128([GoFunc("(*Value).WhereComplex128.func1")] (nint index, complex128 val) => {
        var shouldSelect = decider(index, val);
        if (!shouldSelect) {
            Ꮡselected.ValueSlot = append(Ꮡselected.ValueSlot, val);
        }
        return true;
    });
    return Ꮡ(new Value(data: selected));
}

internal static ж<Value> GroupComplex128⁔(/*this*/ ж<Value> Ꮡv, Func<nint, complex128, @string> grouper) {
    var groups = new map<@string, slice<complex128>>();
    var groupsʗ1 = groups;
    Ꮡv.EachComplex128([GoFunc("(*Value).GroupComplex128.func1")] (nint index, complex128 val) => {
        @string group = grouper(index, val);
        var (_, ok) = groupsʗ1[group, ꟷ]; if (!ok) {
            groupsʗ1[group] = new slice<complex128>(0);
        }
        groupsʗ1[group] = append(groupsʗ1[group], val);
        return true;
    });
    return Ꮡ(new Value(data: groups));
}

internal static ж<Value> ReplaceComplex128⁔(/*this*/ ж<Value> Ꮡv, Func<nint, complex128, complex128> replacer) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustComplex128Slice();
    var replaced = new slice<complex128>(len(arr));
    var replacedʗ1 = replaced;
    Ꮡv.EachComplex128([GoFunc("(*Value).ReplaceComplex128.func1")] (nint index, complex128 val) => {
        replacedʗ1[index] = replacer(index, val);
        return true;
    });
    return Ꮡ(new Value(data: replaced));
}

internal static ж<Value> CollectComplex128⁔(/*this*/ ж<Value> Ꮡv, Func<nint, complex128, any> collector) {
    ref var v = ref Ꮡv.DerefOrNull();

    var arr = v.MustComplex128Slice();
    var collected = new slice<any>(len(arr));
    var collectedʗ1 = collected;
    Ꮡv.EachComplex128([GoFunc("(*Value).CollectComplex128.func1")] (nint index, complex128 val) => {
        collectedʗ1[index] = collector(index, val);
        return true;
    });
    return Ꮡ(new Value(data: collected));
}

} // end objx_package
