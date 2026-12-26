// Converted from Go source: "string_array.go" in module github.com/spf13/pflag@v1.0.9.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.github.com.spf13;

partial class pflag_package {

partial struct stringArrayValue {
    internal ж<slice<@string>> value;
    internal bool changed;
}

internal static ж<stringArrayValue> newStringArrayValue(slice<@string> val, ж<slice<@string>> p) {
    var ssv = @new<stringArrayValue>();
    ssv.value = p;
    ssv.value.ValueSlot = val;
    return ssv;
}

internal static error Set⁔(/*this*/ ref stringArrayValue s, @string val) {
    if (!s.changed) {
        s.value.ValueSlot = [val];
        s.changed = true;
    } else {
        s.value.ValueSlot = append(s.value.ValueSlot, val);
    }
    return default;
}

internal static error Append⁔(/*this*/ ref stringArrayValue s, @string val) {
    s.value.ValueSlot = append(s.value.ValueSlot, val);
    return default;
}

internal static error Replace⁔(/*this*/ ref stringArrayValue s, slice<@string> val) {
    var @out = new slice<@string>(len(val));
    foreach (var (i, d) in range(val)) {
        @out[i] = d;
    }
    s.value.ValueSlot = @out;
    return default;
}

internal static slice<@string> GetSlice⁔(/*this*/ ref stringArrayValue s) {
    var @out = new slice<@string>(len(s.value.ValueSlot));
    foreach (var (i, d) in range(s.value.ValueSlot)) {
        @out[i] = d;
    }
    return @out;
}

internal static @string Type⁔(/*this*/ ref stringArrayValue s) {
    return "stringArray";
}

internal static @string String⁔(/*this*/ ref stringArrayValue s) {
    var (str, _) = writeAsCSV(s.value.ValueSlot);
    return "["u8 + str + "]"u8;
}

internal static (any, error) stringArrayConv(@string sval) {
    sval = sval.slice(1, len(sval) - 1);
    if (len(sval) == 0) {
        return (slice<@string>([]), default);
    }
    var (ᴛ1, ᴛ2) = readAsCSV(sval);
    return (ᴛ1, ᴛ2);
}

internal static (slice<@string>, error) GetStringArray⁔(/*this*/ ж<FlagSet> Ꮡf, @string name) {
    var (val, err) = Ꮡf.getFlagType(name, "stringArray", stringArrayConv);
    if (err != nil) {
        return (slice<@string>([]), err);
    }
    return (val._<slice<@string>>(), default);
}

internal static partial void StringArrayVar⁔(/*this*/ ж<FlagSet> Ꮡf, ж<slice<@string>> p, @string name, slice<@string> value, @string usage) {
    Ꮡf.VarP(new stringArrayValueжValue(newStringArrayValue(value, p)), name, "", usage);
}

internal static partial void StringArrayVarP⁔(/*this*/ ж<FlagSet> Ꮡf, ж<slice<@string>> p, @string name, @string shorthand, slice<@string> value, @string usage) {
    Ꮡf.VarP(new stringArrayValueжValue(newStringArrayValue(value, p)), name, shorthand, usage);
}

public static partial void StringArrayVar(ж<slice<@string>> p, @string name, slice<@string> value, @string usage) {
    var evalᴛ1 = newStringArrayValue(value, p);
    CommandLine.VarP(new stringArrayValueжValue(evalᴛ1), name, "", usage);
}

public static partial void StringArrayVarP(ж<slice<@string>> p, @string name, @string shorthand, slice<@string> value, @string usage) {
    var evalᴛ1 = newStringArrayValue(value, p);
    CommandLine.VarP(new stringArrayValueжValue(evalᴛ1), name, shorthand, usage);
}

internal static ж<slice<@string>> StringArray⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, slice<@string> value, @string usage) {
    ref var p = ref heap<slice<@string>>(slice<@string>([]), out var Ꮡp);
    Ꮡf.StringArrayVarP(Ꮡp, name, "", value, usage);
    return Ꮡp;
}

internal static ж<slice<@string>> StringArrayP⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<@string> value, @string usage) {
    ref var p = ref heap<slice<@string>>(slice<@string>([]), out var Ꮡp);
    Ꮡf.StringArrayVarP(Ꮡp, name, shorthand, value, usage);
    return Ꮡp;
}

public static ж<slice<@string>> StringArray(@string name, slice<@string> value, @string usage) {
    return CommandLine.StringArrayP(name, "", value, usage);
}

public static ж<slice<@string>> StringArrayP(@string name, @string shorthand, slice<@string> value, @string usage) {
    return CommandLine.StringArrayP(name, shorthand, value, usage);
}

} // end pflag_package
