namespace go.github.com.lib;

using bytes = bytes_package;
using sql = database.sql_package;
using driver = database.sql.driver_package;
using hex = encoding.hex_package;
using fmt = fmt_package;
using reflect = reflect_package;
using strconv = strconv_package;
using strings = strings_package;
using database;
using database.sql;
using encoding;
using oid = go.github.com.lib.pq.oid_package;

partial class pq_package {

internal static reflect.Type typeByteSlice = reflect.TypeOf(slice<byte>([]));
internal static reflect.Type typeDriverValuer = reflect.TypeOf((ж<driver.Valuer>)nil).Elem();
internal static reflect.Type typeSQLScanner = reflect.TypeOf((ж<sql.Scanner>)nil).Elem();

public partial interface Array_R0 /*dyn*/ :
    driver.Valuer,
    sql.Scanner
{
}

public static Array_R0 Array(any a) {
    switch (a.type()) {
    case slice<bool> aΔ1ᴛ1: {
        ref var aΔ1 = ref heap(aΔ1ᴛ1, out var ᏑaΔ1);
        return new BoolArrayжArray_R0(ᏑaΔ1.Reinterpret<slice<bool>, BoolArray>());
    }
    case slice<float64> aΔ1ᴛ2: {
        ref var aΔ1 = ref heap(aΔ1ᴛ2, out var ᏑaΔ1);
        return new Float64ArrayжArray_R0(ᏑaΔ1.Reinterpret<slice<float64>, Float64Array>());
    }
    case slice<float32> aΔ1ᴛ3: {
        ref var aΔ1 = ref heap(aΔ1ᴛ3, out var ᏑaΔ1);
        return new Float32ArrayжArray_R0(ᏑaΔ1.Reinterpret<slice<float32>, Float32Array>());
    }
    case slice<int64> aΔ1ᴛ4: {
        ref var aΔ1 = ref heap(aΔ1ᴛ4, out var ᏑaΔ1);
        return new Int64ArrayжArray_R0(ᏑaΔ1.Reinterpret<slice<int64>, Int64Array>());
    }
    case slice<int32> aΔ1ᴛ5: {
        ref var aΔ1 = ref heap(aΔ1ᴛ5, out var ᏑaΔ1);
        return new Int32ArrayжArray_R0(ᏑaΔ1.Reinterpret<slice<int32>, Int32Array>());
    }
    case slice<@string> aΔ1ᴛ6: {
        ref var aΔ1 = ref heap(aΔ1ᴛ6, out var ᏑaΔ1);
        return new StringArrayжArray_R0(ᏑaΔ1.Reinterpret<slice<@string>, StringArray>());
    }
    case slice<slice<byte>> aΔ1ᴛ7: {
        ref var aΔ1 = ref heap(aΔ1ᴛ7, out var ᏑaΔ1);
        return new ByteaArrayжArray_R0(ᏑaΔ1.Reinterpret<slice<slice<byte>>, ByteaArray>());
    }
    case ж<slice<bool>> aΔ1: {
        return new BoolArrayжArray_R0(aΔ1.Reinterpret<slice<bool>, BoolArray>());
    }
    case ж<slice<float64>> aΔ1: {
        return new Float64ArrayжArray_R0(aΔ1.Reinterpret<slice<float64>, Float64Array>());
    }
    case ж<slice<float32>> aΔ1: {
        return new Float32ArrayжArray_R0(aΔ1.Reinterpret<slice<float32>, Float32Array>());
    }
    case ж<slice<int64>> aΔ1: {
        return new Int64ArrayжArray_R0(aΔ1.Reinterpret<slice<int64>, Int64Array>());
    }
    case ж<slice<int32>> aΔ1: {
        return new Int32ArrayжArray_R0(aΔ1.Reinterpret<slice<int32>, Int32Array>());
    }
    case ж<slice<@string>> aΔ1: {
        return new StringArrayжArray_R0(aΔ1.Reinterpret<slice<@string>, StringArray>());
    }
    case ж<slice<slice<byte>>> aΔ1: {
        return new ByteaArrayжArray_R0(aΔ1.Reinterpret<slice<slice<byte>>, ByteaArray>());
    }}

    return new GenericArray(a);
}

partial interface ArrayDelimiter {
    @string ArrayDelimiter();
}

partial struct BoolArray /*[]bool*/;

internal static error Scan⁔(/*this*/ ref BoolArray a, any src) {
    switch (src.type()) {
    case slice<byte> srcΔ1: {
        return a.scanBytes(srcΔ1);
    }
    case @string srcΔ1: {
        return a.scanBytes(slice<byte>(srcΔ1));
    }
    case null: {
        a = default;
        return default;
    }}

    return fmt.Errorf("pq: cannot convert %T to BoolArray"u8, src);
}

internal static error scanBytes⁔(/*this*/ ref BoolArray a, slice<byte> src) {
    var (elems, err) = scanLinearArray(src, [(byte)','], "BoolArray");
    if (err != nil) {
        return err;
    }
    if (a != nil && len(elems) == 0) {
        a = (a)[..0];
    } else {
        var b = new BoolArray(len(elems));
        foreach (var (i, v) in range(elems)) {
            if (len(v) != 1) {
                return fmt.Errorf("pq: could not parse boolean array index %d: invalid boolean %q"u8, i, v);
            }
            switch (v[0]) {
            case (byte)'t': {
                b[i] = true;
                break;
            }
            case (byte)'f': {
                b[i] = false;
                break;
            }
            default: {
                return fmt.Errorf("pq: could not parse boolean array index %d: invalid boolean %q"u8, i, v);
            }}

        }
        a = b;
    }
    return default;
}

internal static (driverꓸValue, error) Value⁔(/*this*/ BoolArray a) {
    if (a == nil) {
        return (default, default);
    }

    nint n = len(a); if (n > 0) {
        var b = new slice<byte>(1 + 2 * n);

        for (nint i = 0; i < n; i++) {
            b[2 * i] = (byte)',';
            if (a[i]) {
                b[1 + 2 * i] = (byte)'t';
            } else {
                b[1 + 2 * i] = (byte)'f';
            }
        }

        b[0] = (byte)'{';
        b[2 * n] = (byte)'}';

        return ((@string)b, default);
    }

    return ((@string)"{}", default);
}

partial struct ByteaArray /*[]slice<byte>*/;

internal static error Scan⁔(/*this*/ ref ByteaArray a, any src) {
    switch (src.type()) {
    case slice<byte> srcΔ1: {
        return a.scanBytes(srcΔ1);
    }
    case @string srcΔ1: {
        return a.scanBytes(slice<byte>(srcΔ1));
    }
    case null: {
        a = default;
        return default;
    }}

    return fmt.Errorf("pq: cannot convert %T to ByteaArray"u8, src);
}

internal static error scanBytes⁔(/*this*/ ref ByteaArray a, slice<byte> src) {
    var (elems, err) = scanLinearArray(src, [(byte)','], "ByteaArray");
    if (err != nil) {
        return err;
    }
    if (a != nil && len(elems) == 0) {
        a = (a)[..0];
    } else {
        var b = new ByteaArray(len(elems));
        foreach (var (i, v) in range(elems)) {
            (b[i], err) = parseBytea(v);
            if (err != nil) {
                return fmt.Errorf("could not parse bytea array index %d: %w"u8, i, err);
            }
        }
        a = b;
    }
    return default;
}

internal static (driverꓸValue, error) Value⁔(/*this*/ ByteaArray a) {
    if (a == nil) {
        return (default, default);
    }

    nint n = len(a); if (n > 0) {
        nint size = 1 + 6 * n;
        foreach (var (_, x) in range<slice<byte>>(a)) {
            size += hex.EncodedLen(len(x));
        }

        var b = new slice<byte>(size);

        for ((nint i, var s) = (0, b); i < n; i++) {
            nint o = copy(s, @",""\\x"u8);
            o += hex.Encode(s.slice(o), a[i]);
            s[o] = (byte)'"';
            s = s.slice(o + 1);
        }

        b[0] = (byte)'{';
        b[size - 1] = (byte)'}';

        return ((@string)b, default);
    }

    return ((@string)"{}", default);
}

partial struct Float64Array /*[]float64*/;

internal static error Scan⁔(/*this*/ ref Float64Array a, any src) {
    switch (src.type()) {
    case slice<byte> srcΔ1: {
        return a.scanBytes(srcΔ1);
    }
    case @string srcΔ1: {
        return a.scanBytes(slice<byte>(srcΔ1));
    }
    case null: {
        a = default;
        return default;
    }}

    return fmt.Errorf("pq: cannot convert %T to Float64Array"u8, src);
}

internal static error scanBytes⁔(/*this*/ ref Float64Array a, slice<byte> src) {
    var (elems, err) = scanLinearArray(src, [(byte)','], "Float64Array");
    if (err != nil) {
        return err;
    }
    if (a != nil && len(elems) == 0) {
        a = (a)[..0];
    } else {
        var b = new Float64Array(len(elems));
        foreach (var (i, v) in range(elems)) {
            (b[i], err) = strconv.ParseFloat((@string)v, 64);
            if (err != nil) {
                return fmt.Errorf("pq: parsing array element index %d: %w"u8, i, err);
            }
        }
        a = b;
    }
    return default;
}

internal static (driverꓸValue, error) Value⁔(/*this*/ Float64Array a) {
    var bᴷ = new stackAppend<byte>();

    if (a == nil) {
        return (default, default);
    }

    nint n = len(a); if (n > 0) {
        var b = new slice<byte>(1, 1 + 2 * n);
        b[0] = (byte)'{';

        b = strconv.AppendFloat(b, a[0], (byte)'f', -1, 64);
        for (nint i = 1; i < n; i++) {
            b = append(bᴷ, b, (byte)',');
            b = strconv.AppendFloat(b, a[i], (byte)'f', -1, 64);
        }

        return ((@string)append(b, (byte)'}'), default);
    }

    return ((@string)"{}", default);
}

partial struct Float32Array /*[]float32*/;

internal static error Scan⁔(/*this*/ ref Float32Array a, any src) {
    switch (src.type()) {
    case slice<byte> srcΔ1: {
        return a.scanBytes(srcΔ1);
    }
    case @string srcΔ1: {
        return a.scanBytes(slice<byte>(srcΔ1));
    }
    case null: {
        a = default;
        return default;
    }}

    return fmt.Errorf("pq: cannot convert %T to Float32Array"u8, src);
}

internal static error scanBytes⁔(/*this*/ ref Float32Array a, slice<byte> src) {
    var (elems, err) = scanLinearArray(src, [(byte)','], "Float32Array");
    if (err != nil) {
        return err;
    }
    if (a != nil && len(elems) == 0) {
        a = (a)[..0];
    } else {
        var b = new Float32Array(len(elems));
        foreach (var (i, v) in range(elems)) {
            var (x, errΔ1) = strconv.ParseFloat((@string)v, 32);
            if (errΔ1 != nil) {
                return fmt.Errorf("pq: parsing array element index %d: %w"u8, i, errΔ1);
            }
            b[i] = (float32)x;
        }
        a = b;
    }
    return default;
}

internal static (driverꓸValue, error) Value⁔(/*this*/ Float32Array a) {
    var bᴷ = new stackAppend<byte>();

    if (a == nil) {
        return (default, default);
    }

    nint n = len(a); if (n > 0) {
        var b = new slice<byte>(1, 1 + 2 * n);
        b[0] = (byte)'{';

        b = strconv.AppendFloat(b, (float64)a[0], (byte)'f', -1, 32);
        for (nint i = 1; i < n; i++) {
            b = append(bᴷ, b, (byte)',');
            b = strconv.AppendFloat(b, (float64)a[i], (byte)'f', -1, 32);
        }

        return ((@string)append(b, (byte)'}'), default);
    }

    return ((@string)"{}", default);
}

partial struct GenericArray {
    public any A;
}

internal static (reflect.Type, Func<slice<byte>, reflect.Value, error>, @string) evaluateDestination⁔(/*this*/ GenericArray _, reflect.Type rt) {
    Func<slice<byte>, reflect.Value, error> assign = default;
    @string del = ",";

    {
        if (reflect.PointerTo(rt).Implements(typeSQLScanner)) {
            assign = [GoFunc("GenericArray.evaluateDestination.func1")] (slice<byte> src, reflect.Value dest) => {
                error err = default;
                var ss = dest.Addr().Interface()._<sql.Scanner>();
                if (src == nil) {
                    err = ss.Scan(default);
                } else {
                    err = ss.Scan(src);
                }
                return err;
            };
            goto FoundType;
        }

        assign = [GoFunc("GenericArray.evaluateDestination.func2")] (slice<byte> _Δp0, reflect.Value _Δp1) => fmt.Errorf("pq: scanning to %s is not implemented; only sql.Scanner"u8, rt);
    }

FoundType:
    var (ad, ok) = reflect.Zero(rt).Interface()._<ArrayDelimiter>(ᐧ); if (ok) {
        del = ad.ArrayDelimiter();
    }

    return (rt, assign, del);
}

internal static error Scan⁔(/*this*/ GenericArray a, any src) {
    var dpv = reflect.ValueOf(a.A);
    switch (ᐧ) {
    case {} when dpv.Kind() != reflect.Pointer: {
        return fmt.Errorf("pq: destination %T is not a pointer to array or slice"u8, a.A);
    }
    case {} when dpv.IsNil(): {
        return fmt.Errorf("pq: destination %T is nil"u8, a.A);
    }}

    var dv = dpv.Elem();
    switch (dv.Kind()) {
    case var ᴛ when ᴛ == reflect.Slice: {
        break;
    }
    case var ᴛ when ᴛ == reflect.Array: {
        break;
    }
    default: {
        return fmt.Errorf("pq: destination %T is not a pointer to array or slice"u8, a.A);
    }}

    switch (src.type()) {
    case slice<byte> srcΔ1: {
        return a.scanBytes(srcΔ1, dv);
    }
    case @string srcΔ1: {
        return a.scanBytes(slice<byte>(srcΔ1), dv);
    }
    case null: {
        if (dv.Kind() == reflect.Slice) {
            dv.Set(reflect.Zero(dv.Type()));
            return default;
        }
        break;
    }}

    return fmt.Errorf("pq: cannot convert %T to %s"u8, src, dv.Type());
}

internal static error scanBytes⁔(/*this*/ GenericArray a, slice<byte> src, reflect.Value dv) {
    var (dtype, assign, del) = a.evaluateDestination(dv.Type().Elem());
    var (dims, elems, err) = parseArray(src, slice<byte>(del));
    if (err != nil) {
        return err;
    }

    if (len(dims) > 1) {
        return fmt.Errorf("pq: scanning from multidimensional ARRAY%s is not implemented"u8,
            strings.Replace(fmt.Sprint(dims), " ", "][", -1));
    }

    if (len(dims) == 0) {
        dims = append(dims, (nint)0);
    }

    for ((nint i, var rt) = (0, dv.Type()); i < len(dims); (i, rt) = (i + 1, rt.Elem())) {
        switch (rt.Kind()) {
        case var ᴛ when ᴛ == reflect.Slice: {
            break;
        }
        case var ᴛ when ᴛ == reflect.Array: {
            if (rt.Len() != dims[i]) {
                return fmt.Errorf("pq: cannot convert ARRAY%s to %s"u8,
                    strings.Replace(fmt.Sprint(dims), " ", "][", -1), dv.Type());
            }
            break;
        }
        default: {
            break;
        }}

    }

    var values = reflect.MakeSlice(reflect.SliceOf(dtype), len(elems), len(elems));
    foreach (var (i, e) in range(elems)) {
        var errΔ1 = assign(e, values.Index(i));
        if (errΔ1 != nil) {
            return fmt.Errorf("pq: parsing array element index %d: %w"u8, i, errΔ1);
        }
    }

    switch (dv.Kind()) {
    case var ᴛ when ᴛ == reflect.Slice: {
        dv.Set(values.Slice(0, dims[0]));
        break;
    }
    case var ᴛ when ᴛ == reflect.Array: {
        for (nint i = 0; i < dims[0]; i++) {
            dv.Index(i).Set(values.Index(i));
        }
        break;
    }}

    return default;
}

internal static (driverꓸValue, error) Value⁔(/*this*/ GenericArray a) {
    if (a.A == nil) {
        return (default, default);
    }

    var rv = reflect.ValueOf(a.A);

    switch (rv.Kind()) {
    case var ᴛ when ᴛ == reflect.Slice: {
        if (rv.IsNil()) {
            return (default, default);
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Array: {
        break;
    }
    default: {
        return (default, fmt.Errorf("pq: unable to convert %T to array"u8, a.A));
    }}

    nint n = rv.Len(); if (n > 0) {
        var b = new slice<byte>(0, 1 + 2 * n);

        (b, _, var err) = appendArray(b, rv, n);
        return ((@string)b, err);
    }

    return ((@string)"{}", default);
}

partial struct Int64Array /*[]int64*/;

internal static error Scan⁔(/*this*/ ref Int64Array a, any src) {
    switch (src.type()) {
    case slice<byte> srcΔ1: {
        return a.scanBytes(srcΔ1);
    }
    case @string srcΔ1: {
        return a.scanBytes(slice<byte>(srcΔ1));
    }
    case null: {
        a = default;
        return default;
    }}

    return fmt.Errorf("pq: cannot convert %T to Int64Array"u8, src);
}

internal static error scanBytes⁔(/*this*/ ref Int64Array a, slice<byte> src) {
    var (elems, err) = scanLinearArray(src, [(byte)','], "Int64Array");
    if (err != nil) {
        return err;
    }
    if (a != nil && len(elems) == 0) {
        a = (a)[..0];
    } else {
        var b = new Int64Array(len(elems));
        foreach (var (i, v) in range(elems)) {
            (b[i], err) = strconv.ParseInt((@string)v, 10, 64);
            if (err != nil) {
                return fmt.Errorf("pq: parsing array element index %d: %w"u8, i, err);
            }
        }
        a = b;
    }
    return default;
}

internal static (driverꓸValue, error) Value⁔(/*this*/ Int64Array a) {
    var bᴷ = new stackAppend<byte>();

    if (a == nil) {
        return (default, default);
    }

    nint n = len(a); if (n > 0) {
        var b = new slice<byte>(1, 1 + 2 * n);
        b[0] = (byte)'{';

        b = strconv.AppendInt(b, a[0], 10);
        for (nint i = 1; i < n; i++) {
            b = append(bᴷ, b, (byte)',');
            b = strconv.AppendInt(b, a[i], 10);
        }

        return ((@string)append(b, (byte)'}'), default);
    }

    return ((@string)"{}", default);
}

partial struct Int32Array /*[]int32*/;

internal static error Scan⁔(/*this*/ ref Int32Array a, any src) {
    switch (src.type()) {
    case slice<byte> srcΔ1: {
        return a.scanBytes(srcΔ1);
    }
    case @string srcΔ1: {
        return a.scanBytes(slice<byte>(srcΔ1));
    }
    case null: {
        a = default;
        return default;
    }}

    return fmt.Errorf("pq: cannot convert %T to Int32Array"u8, src);
}

internal static error scanBytes⁔(/*this*/ ref Int32Array a, slice<byte> src) {
    var (elems, err) = scanLinearArray(src, [(byte)','], "Int32Array");
    if (err != nil) {
        return err;
    }
    if (a != nil && len(elems) == 0) {
        a = (a)[..0];
    } else {
        var b = new Int32Array(len(elems));
        foreach (var (i, v) in range(elems)) {
            var (x, errΔ1) = strconv.ParseInt((@string)v, 10, 32);
            if (errΔ1 != nil) {
                return fmt.Errorf("pq: parsing array element index %d: %w"u8, i, errΔ1);
            }
            b[i] = (int32)x;
        }
        a = b;
    }
    return default;
}

internal static (driverꓸValue, error) Value⁔(/*this*/ Int32Array a) {
    var bᴷ = new stackAppend<byte>();

    if (a == nil) {
        return (default, default);
    }

    nint n = len(a); if (n > 0) {
        var b = new slice<byte>(1, 1 + 2 * n);
        b[0] = (byte)'{';

        b = strconv.AppendInt(b, (int64)a[0], 10);
        for (nint i = 1; i < n; i++) {
            b = append(bᴷ, b, (byte)',');
            b = strconv.AppendInt(b, (int64)a[i], 10);
        }

        return ((@string)append(b, (byte)'}'), default);
    }

    return ((@string)"{}", default);
}

partial struct StringArray /*[]@string*/;

internal static error Scan⁔(/*this*/ ref StringArray a, any src) {
    switch (src.type()) {
    case slice<byte> srcΔ1: {
        return a.scanBytes(srcΔ1);
    }
    case @string srcΔ1: {
        return a.scanBytes(slice<byte>(srcΔ1));
    }
    case null: {
        a = default;
        return default;
    }}

    return fmt.Errorf("pq: cannot convert %T to StringArray"u8, src);
}

internal static error scanBytes⁔(/*this*/ ref StringArray a, slice<byte> src) {
    var (elems, err) = scanLinearArray(src, [(byte)','], "StringArray");
    if (err != nil) {
        return err;
    }
    if (a != nil && len(elems) == 0) {
        a = (a)[..0];
    } else {
        var b = new StringArray(len(elems));
        foreach (var (i, v) in range(elems)) {
            b[i] = (@string)v; if (v == nil) {
                return fmt.Errorf("pq: parsing array element index %d: cannot convert nil to string"u8, i);
            }
        }
        a = b;
    }
    return default;
}

internal static (driverꓸValue, error) Value⁔(/*this*/ StringArray a) {
    var bᴷ = new stackAppend<byte>();

    if (a == nil) {
        return (default, default);
    }

    nint n = len(a); if (n > 0) {
        var b = new slice<byte>(1, 1 + 3 * n);
        b[0] = (byte)'{';

        b = appendArrayQuotedBytes(b, slice<byte>(a[0]));
        for (nint i = 1; i < n; i++) {
            b = append(bᴷ, b, (byte)',');
            b = appendArrayQuotedBytes(b, slice<byte>(a[i]));
        }

        return ((@string)append(b, (byte)'}'), default);
    }

    return ((@string)"{}", default);
}

internal static (slice<byte>, @string, error) appendArray(slice<byte> b, reflect.Value rv, nint n) {
    @string del = default;
    error err = default;

    b = append(b, (byte)'{');

    (b, del, err) = appendArrayElement(b, rv.Index(0)); if (err != nil) {
        return (b, del, err);
    }

    for (nint i = 1; i < n; i++) {
        b = append(b, del.ꓸꓸꓸ);
        (b, del, err) = appendArrayElement(b, rv.Index(i)); if (err != nil) {
            return (b, del, err);
        }
    }

    return (append(b, (byte)'}'), del, default);
}

internal static (slice<byte>, @string, error) appendArrayElement(slice<byte> b, reflect.Value rv) {
    reflect.Kind k = rv.Kind(); if (k == reflect.Array || k == reflect.Slice) {
        var t = rv.Type(); if (!AreEqual(t, typeByteSlice) && !t.Implements(typeDriverValuer)) {
            nint n = rv.Len(); if (n > 0) {
                return appendArray(b, rv, n);
            }

            return (b, "", default);
        }
    }

    @string del = ",";
    error err = default;
    any iv = rv.Interface();

    var (ad, ok) = iv._<ArrayDelimiter>(ᐧ); if (ok) {
        del = ad.ArrayDelimiter();
    }

    (iv, err) = driver.DefaultParameterConverter.ConvertValue(iv); if (err != nil) {
        return (b, del, err);
    }

    switch (iv.type()) {
    case null: {
        return (append(b, ((@string)"NULL").ꓸꓸꓸ), del, default);
    }
    case slice<byte> v: {
        return (appendArrayQuotedBytes(b, v), del, default);
    }
    case @string v: {
        return (appendArrayQuotedBytes(b, slice<byte>(v)), del, default);
    }}

    (b, err) = appendValue(b, iv);
    return (b, del, err);
}

internal static slice<byte> appendArrayQuotedBytes(slice<byte> b, slice<byte> v) {
    b = append(b, (byte)'"');
    for (;;) {
        nint i = bytes.IndexAny(v, @"""\");
        if (i < 0) {
            b = appendꓸꓸꓸ(b, v);
            break;
        }
        if (i > 0) {
            b = appendꓸꓸꓸ(b, v.slice(0, i));
        }
        b = append(b, (byte)'\\', v[i]);
        v = v.slice(i + 1);
    }
    return append(b, (byte)'"');
}

internal static (slice<byte>, error) appendValue(slice<byte> b, driverꓸValue v) {
    var (enc, err) = encode(v, 0);
    if (err != nil) {
        return (default, err);
    }
    return (appendꓸꓸꓸ(b, enc), default);
}

internal static (slice<nint> dims, slice<slice<byte>> elems, error err) parseArray(slice<byte> src, slice<byte> del) {
    slice<nint> dims = default;
    slice<slice<byte>> elems = default;
    error err = default;

    nint depth = default, i = default;

    if (len(src) < 1 || src[0] != '{') {
        return (default, default, fmt.Errorf("pq: unable to parse array; expected %q at offset %d"u8, (rune)'{', (nint)0));
    }

Open:
    while (i < len(src)) {
        switch (src[i]) {
        case (byte)'{': {
            depth++;
            i++;
            break;
        }
        case (byte)'}': {
            elems = new slice<slice<byte>>(0);
            goto Close;
            break;
        }
        default: {
            goto break_Open;
            break;
        }}

continue_Open:;
    }
break_Open:;
    dims = new slice<nint>(i);

Element:
    while (i < len(src)) {
        switch (src[i]) {
        case (byte)'{': {
            if (depth == len(dims)) {
                goto break_Element;
            }
            depth++;
            dims[depth - 1] = 0;
            i++;
            break;
        }
        case (byte)'"': {
            slice<byte> elem = slice<byte>([]);
            bool escape = default;
            for (i++; i < len(src); i++) {
                if (escape) {
                    elem = append(elem, src[i]);
                    escape = false;
                } else {
                    switch (src[i]) {
                    default: {
                        elem = append(elem, src[i]);
                        break;
                    }
                    case (byte)'\\': {
                        escape = true;
                        break;
                    }
                    case (byte)'"': {
                        elems = append(elems, elem);
                        i++;
                        goto break_Element;
                        break;
                    }}

                }
            }
            break;
        }
        default: {
            for (nint start = i; i < len(src); i++) {
                if (bytes.HasPrefix(src.slice(i), del) || src[i] == '}') {
                    var elem = src.slice(start, i);
                    if (len(elem) == 0) {
                        return (default, default, fmt.Errorf("pq: unable to parse array; unexpected %q at offset %d"u8, src[i], i));
                    }
                    if (bytes.Equal(elem, slice<byte>("NULL"u8))) {
                        elem = default;
                    }
                    elems = append(elems, elem);
                    goto break_Element;
                }
            }
            break;
        }}

continue_Element:;
    }
break_Element:;

    while (i < len(src)) {
        if (bytes.HasPrefix(src.slice(i), del) && depth > 0) {
            dims[depth - 1]++;
            i += len(del);
            goto Element;
        } else if (src[i] == '}' && depth > 0) {
            dims[depth - 1]++;
            depth--;
            i++;
        } else {
            return (default, default, fmt.Errorf("pq: unable to parse array; unexpected %q at offset %d"u8, src[i], i));
        }
    }

Close:
    while (i < len(src)) {
        if (src[i] == '}' && depth > 0) {
            depth--;
            i++;
        } else {
            return (default, default, fmt.Errorf("pq: unable to parse array; unexpected %q at offset %d"u8, src[i], i));
        }
continue_Close:;
    }
break_Close:;
    if (depth > 0) {
        err = fmt.Errorf("pq: unable to parse array; expected %q at offset %d"u8, (rune)'}', i);
    }
    if (err == nil) {
        foreach (var (_, d) in range(dims)) {
            if ((len(elems) % d) != 0) {
                err = fmt.Errorf("pq: multidimensional arrays must have elements with matching dimensions"u8);
            }
        }
    }
    return (dims, elems, err);
}

internal static (slice<slice<byte>> elems, error err) scanLinearArray(slice<byte> src, slice<byte> del, @string typ) {
    slice<slice<byte>> elems = default;
    error err = default;

    (var dims, elems, err) = parseArray(src, del);
    if (err != nil) {
        return (default, err);
    }
    if (len(dims) > 1) {
        return (default, fmt.Errorf("pq: cannot convert ARRAY%s to %s"u8, strings.Replace(fmt.Sprint(dims), " ", "][", -1), typ));
    }
    return (elems, err);
}

} // end pq_package
