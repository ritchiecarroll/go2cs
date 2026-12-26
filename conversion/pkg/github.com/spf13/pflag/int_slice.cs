// Converted from Go source: "int_slice.go" in module github.com/spf13/pflag@v1.0.9.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.github.com.spf13;

using fmt = fmt_package;
using strconv = strconv_package;
using strings = strings_package;

partial class pflag_package {

partial struct intSliceValue {
    internal ж<slice<nint>> value;
    internal bool changed;
}

internal static ж<intSliceValue> newIntSliceValue(slice<nint> val, ж<slice<nint>> p) {
    var isv = @new<intSliceValue>();
    isv.value = p;
    isv.value.ValueSlot = val;
    return isv;
}

internal static error Set⁔(/*this*/ ref intSliceValue s, @string val) {
    var ss = strings.Split(val, ",");
    var @out = new slice<nint>(len(ss));
    foreach (var (i, d) in range(ss)) {
        error err = default;
        (@out[i], err) = strconv.Atoi(d);
        if (err != nil) {
            return err;
        }
    }
    if (!s.changed) {
        s.value.ValueSlot = @out;
    } else {
        s.value.ValueSlot = appendꓸꓸꓸ(s.value.ValueSlot, @out);
    }
    s.changed = true;
    return default;
}

internal static @string Type⁔(/*this*/ ref intSliceValue s) {
    return "intSlice";
}

internal static @string String⁔(/*this*/ ref intSliceValue s) {
    var @out = new slice<@string>(len(s.value.ValueSlot));
    foreach (var (i, d) in range(s.value.ValueSlot)) {
        @out[i] = fmt.Sprintf("%d"u8, d);
    }
    return "["u8 + strings.Join(@out, ",") + "]"u8;
}

internal static error Append⁔(/*this*/ ref intSliceValue s, @string val) {
    var (i, err) = strconv.Atoi(val);
    if (err != nil) {
        return err;
    }
    s.value.ValueSlot = append(s.value.ValueSlot, i);
    return default;
}

internal static error Replace⁔(/*this*/ ref intSliceValue s, slice<@string> val) {
    var @out = new slice<nint>(len(val));
    foreach (var (i, d) in range(val)) {
        error err = default;
        (@out[i], err) = strconv.Atoi(d);
        if (err != nil) {
            return err;
        }
    }
    s.value.ValueSlot = @out;
    return default;
}

internal static slice<@string> GetSlice⁔(/*this*/ ref intSliceValue s) {
    var @out = new slice<@string>(len(s.value.ValueSlot));
    foreach (var (i, d) in range(s.value.ValueSlot)) {
        @out[i] = strconv.Itoa(d);
    }
    return @out;
}

internal static (any, error) intSliceConv(@string val) {
    val = strings.Trim(val, "[]");
    if (len(val) == 0) {
        return (slice<nint>([]), default);
    }
    var ss = strings.Split(val, ",");
    var @out = new slice<nint>(len(ss));
    foreach (var (i, d) in range(ss)) {
        error err = default;
        (@out[i], err) = strconv.Atoi(d);
        if (err != nil) {
            return (default, err);
        }
    }
    return (@out, default);
}

internal static (slice<nint>, error) GetIntSlice⁔(/*this*/ ж<FlagSet> Ꮡf, @string name) {
    var (val, err) = Ꮡf.getFlagType(name, "intSlice", intSliceConv);
    if (err != nil) {
        return (slice<nint>([]), err);
    }
    return (val._<slice<nint>>(), default);
}

internal static partial void IntSliceVar⁔(/*this*/ ж<FlagSet> Ꮡf, ж<slice<nint>> p, @string name, slice<nint> value, @string usage) {
    Ꮡf.VarP(new intSliceValueжValue(newIntSliceValue(value, p)), name, "", usage);
}

internal static partial void IntSliceVarP⁔(/*this*/ ж<FlagSet> Ꮡf, ж<slice<nint>> p, @string name, @string shorthand, slice<nint> value, @string usage) {
    Ꮡf.VarP(new intSliceValueжValue(newIntSliceValue(value, p)), name, shorthand, usage);
}

public static partial void IntSliceVar(ж<slice<nint>> p, @string name, slice<nint> value, @string usage) {
    var evalᴛ1 = newIntSliceValue(value, p);
    CommandLine.VarP(new intSliceValueжValue(evalᴛ1), name, "", usage);
}

public static partial void IntSliceVarP(ж<slice<nint>> p, @string name, @string shorthand, slice<nint> value, @string usage) {
    var evalᴛ1 = newIntSliceValue(value, p);
    CommandLine.VarP(new intSliceValueжValue(evalᴛ1), name, shorthand, usage);
}

internal static ж<slice<nint>> IntSlice⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, slice<nint> value, @string usage) {
    ref var p = ref heap<slice<nint>>(slice<nint>([]), out var Ꮡp);
    Ꮡf.IntSliceVarP(Ꮡp, name, "", value, usage);
    return Ꮡp;
}

internal static ж<slice<nint>> IntSliceP⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<nint> value, @string usage) {
    ref var p = ref heap<slice<nint>>(slice<nint>([]), out var Ꮡp);
    Ꮡf.IntSliceVarP(Ꮡp, name, shorthand, value, usage);
    return Ꮡp;
}

public static ж<slice<nint>> IntSlice(@string name, slice<nint> value, @string usage) {
    return CommandLine.IntSliceP(name, "", value, usage);
}

public static ж<slice<nint>> IntSliceP(@string name, @string shorthand, slice<nint> value, @string usage) {
    return CommandLine.IntSliceP(name, shorthand, value, usage);
}

} // end pflag_package
