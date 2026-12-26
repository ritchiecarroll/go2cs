// Converted from Go source: "bool.go" in module github.com/spf13/pflag@v1.0.9.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.github.com.spf13;

using strconv = strconv_package;

partial class pflag_package {

partial interface boolFlag :
    Value
{
    bool IsBoolFlag();
}

partial struct boolValue /*bool*/;

internal static ж<boolValue> newBoolValue(bool val, ж<bool> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p = val;
    return Ꮡp.Reinterpret<bool, boolValue>();
}

internal static error Set⁔(/*this*/ ref boolValue b, @string s) {
    var (v, err) = strconv.ParseBool(s);
    b = (boolValue)v;
    return err;
}

internal static @string Type⁔(/*this*/ ref boolValue b) {
    return "bool";
}

internal static @string String⁔(/*this*/ ref boolValue b) { return strconv.FormatBool((bool)(b)); }

internal static bool IsBoolFlag⁔(/*this*/ ref boolValue b) { return true; }

internal static (any, error) boolConv(@string sval) {
    var (ᴛ1, ᴛ2) = strconv.ParseBool(sval);
    return (ᴛ1, ᴛ2);
}

internal static (bool, error) GetBool⁔(/*this*/ ж<FlagSet> Ꮡf, @string name) {
    var (val, err) = Ꮡf.getFlagType(name, "bool", boolConv);
    if (err != nil) {
        return (false, err);
    }
    return (val._<bool>(), default);
}

internal static void BoolVar⁔(/*this*/ ж<FlagSet> Ꮡf, ж<bool> p, @string name, bool value, @string usage) {
    Ꮡf.BoolVarP(p, name, "", value, usage);
}

internal static void BoolVarP⁔(/*this*/ ж<FlagSet> Ꮡf, ж<bool> p, @string name, @string shorthand, bool value, @string usage) {
    var flag = Ꮡf.VarPF(new boolValueжValue(newBoolValue(value, p)), name, shorthand, usage);
    flag.NoOptDefVal = "true";
}

public static void BoolVar(ж<bool> p, @string name, bool value, @string usage) {
    BoolVarP(p, name, "", value, usage);
}

public static void BoolVarP(ж<bool> p, @string name, @string shorthand, bool value, @string usage) {
    var evalᴛ1 = newBoolValue(value, p);
    var flag = CommandLine.VarPF(new boolValueжValue(evalᴛ1), name, shorthand, usage);
    flag.NoOptDefVal = "true";
}

internal static ж<bool> Bool⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, bool value, @string usage) {
    return Ꮡf.BoolP(name, "", value, usage);
}

internal static ж<bool> BoolP⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, @string shorthand, bool value, @string usage) {
    var p = @new<bool>();
    Ꮡf.BoolVarP(p, name, shorthand, value, usage);
    return p;
}

public static ж<bool> Bool(@string name, bool value, @string usage) {
    return BoolP(name, "", value, usage);
}

public static ж<bool> BoolP(@string name, @string shorthand, bool value, @string usage) {
    var b = CommandLine.BoolP(name, shorthand, value, usage);
    return b;
}

} // end pflag_package
