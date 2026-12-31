namespace go.github.com.stretchr;

using fmt = fmt_package;
using strconv = strconv_package;

partial class objx_package {

partial struct Value {
    internal any data;
}

internal static any Data⁔(/*this*/ ref Value v) {
    return v.data;
}

internal static @string String⁔(/*this*/ ж<Value> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    switch (ᐧ) {
    case {} when Ꮡv.IsNil(): {
        return "";
    }
    case {} when v.IsStr(): {
        return v.Str();
    }
    case {} when v.IsBool(): {
        return strconv.FormatBool(v.Bool());
    }
    case {} when v.IsFloat32(): {
        return strconv.FormatFloat((float64)v.Float32(), (byte)'f', -1, 32);
    }
    case {} when v.IsFloat64(): {
        return strconv.FormatFloat(v.Float64(), (byte)'f', -1, 64);
    }
    case {} when v.IsInt(): {
        return strconv.FormatInt((int64)v.Int(), 10);
    }
    case {} when v.IsInt8(): {
        return strconv.FormatInt((int64)v.Int8(), 10);
    }
    case {} when v.IsInt16(): {
        return strconv.FormatInt((int64)v.Int16(), 10);
    }
    case {} when v.IsInt32(): {
        return strconv.FormatInt((int64)v.Int32(), 10);
    }
    case {} when v.IsInt64(): {
        return strconv.FormatInt(v.Int64(), 10);
    }
    case {} when v.IsUint(): {
        return strconv.FormatUint((uint64)v.Uint(), 10);
    }
    case {} when v.IsUint8(): {
        return strconv.FormatUint((uint64)v.Uint8(), 10);
    }
    case {} when v.IsUint16(): {
        return strconv.FormatUint((uint64)v.Uint16(), 10);
    }
    case {} when v.IsUint32(): {
        return strconv.FormatUint((uint64)v.Uint32(), 10);
    }
    case {} when v.IsUint64(): {
        return strconv.FormatUint(v.Uint64(), 10);
    }}

    return fmt.Sprintf("%#v"u8, v.Data());
}

internal static slice<@string> StringSlice⁔(/*this*/ ref Value v, params variadic<slice<@string>> optionalDefaultʗp) {
    var optionalDefault = optionalDefaultʗp.sslice();

    switch (ᐧ) {
    case {} when v.IsStrSlice(): {
        return v.MustStrSlice();
    }
    case {} when v.IsBoolSlice(): {
        var Δslice = v.MustBoolSlice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatBool(iv);
        }
        return vals;
    }
    case {} when v.IsFloat32Slice(): {
        var Δslice = v.MustFloat32Slice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatFloat((float64)iv, (byte)'f', -1, 32);
        }
        return vals;
    }
    case {} when v.IsFloat64Slice(): {
        var Δslice = v.MustFloat64Slice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatFloat(iv, (byte)'f', -1, 64);
        }
        return vals;
    }
    case {} when v.IsIntSlice(): {
        var Δslice = v.MustIntSlice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatInt((int64)iv, 10);
        }
        return vals;
    }
    case {} when v.IsInt8Slice(): {
        var Δslice = v.MustInt8Slice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatInt((int64)iv, 10);
        }
        return vals;
    }
    case {} when v.IsInt16Slice(): {
        var Δslice = v.MustInt16Slice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatInt((int64)iv, 10);
        }
        return vals;
    }
    case {} when v.IsInt32Slice(): {
        var Δslice = v.MustInt32Slice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatInt((int64)iv, 10);
        }
        return vals;
    }
    case {} when v.IsInt64Slice(): {
        var Δslice = v.MustInt64Slice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatInt(iv, 10);
        }
        return vals;
    }
    case {} when v.IsUintSlice(): {
        var Δslice = v.MustUintSlice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatUint((uint64)iv, 10);
        }
        return vals;
    }
    case {} when v.IsUint8Slice(): {
        var Δslice = v.MustUint8Slice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatUint((uint64)iv, 10);
        }
        return vals;
    }
    case {} when v.IsUint16Slice(): {
        var Δslice = v.MustUint16Slice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatUint((uint64)iv, 10);
        }
        return vals;
    }
    case {} when v.IsUint32Slice(): {
        var Δslice = v.MustUint32Slice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatUint((uint64)iv, 10);
        }
        return vals;
    }
    case {} when v.IsUint64Slice(): {
        var Δslice = v.MustUint64Slice();
        var vals = new slice<@string>(len(Δslice));
        foreach (var (i, iv) in range(Δslice)) {
            vals[i] = strconv.FormatUint(iv, 10);
        }
        return vals;
    }}

    if (len(optionalDefault) == 1) {
        return optionalDefault[0];
    }

    return [];
}

} // end objx_package
