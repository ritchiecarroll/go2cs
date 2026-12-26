// Converted from Go source: "float32.go" in module github.com/spf13/pflag@v1.0.9.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.github.com.spf13;

using strconv = strconv_package;

partial class pflag_package {

partial struct float32Value /*num:float32*/;

internal static ж<float32Value> newFloat32Value(float32 val, ж<float32> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p = val;
    return Ꮡp.Reinterpret<float32, float32Value>();
}

internal static error Set⁔(/*this*/ ref float32Value f, @string s) {
    var (v, err) = strconv.ParseFloat(s, 32);
    f = (float32Value)(float32)v;
    return err;
}

internal static @string Type⁔(/*this*/ ref float32Value f) {
    return "float32";
}

internal static @string String⁔(/*this*/ ref float32Value f) { return strconv.FormatFloat((float64)(f), (byte)'g', -1, 32); }

internal static (any, error) float32Conv(@string sval) {
    var (v, err) = strconv.ParseFloat(sval, 32);
    if (err != nil) {
        return ((nint)0, err);
    }
    return ((float32)v, default);
}

internal static (float32, error) GetFloat32⁔(/*this*/ ж<FlagSet> Ꮡf, @string name) {
    var (val, err) = Ꮡf.getFlagType(name, "float32", float32Conv);
    if (err != nil) {
        return (0F, err);
    }
    return (val._<float32>(), default);
}

internal static partial void Float32Var⁔(/*this*/ ж<FlagSet> Ꮡf, ж<float32> p, @string name, float32 value, @string usage) {
    Ꮡf.VarP(new float32ValueжValue(newFloat32Value(value, p)), name, "", usage);
}

internal static partial void Float32VarP⁔(/*this*/ ж<FlagSet> Ꮡf, ж<float32> p, @string name, @string shorthand, float32 value, @string usage) {
    Ꮡf.VarP(new float32ValueжValue(newFloat32Value(value, p)), name, shorthand, usage);
}

public static partial void Float32Var(ж<float32> p, @string name, float32 value, @string usage) {
    var evalᴛ1 = newFloat32Value(value, p);
    CommandLine.VarP(new float32ValueжValue(evalᴛ1), name, "", usage);
}

public static partial void Float32VarP(ж<float32> p, @string name, @string shorthand, float32 value, @string usage) {
    var evalᴛ1 = newFloat32Value(value, p);
    CommandLine.VarP(new float32ValueжValue(evalᴛ1), name, shorthand, usage);
}

internal static ж<float32> Float32⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, float32 value, @string usage) {
    var p = @new<float32>();
    Ꮡf.Float32VarP(p, name, "", value, usage);
    return p;
}

internal static ж<float32> Float32P⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, @string shorthand, float32 value, @string usage) {
    var p = @new<float32>();
    Ꮡf.Float32VarP(p, name, shorthand, value, usage);
    return p;
}

public static ж<float32> Float32(@string name, float32 value, @string usage) {
    return CommandLine.Float32P(name, "", value, usage);
}

public static ж<float32> Float32P(@string name, @string shorthand, float32 value, @string usage) {
    return CommandLine.Float32P(name, shorthand, value, usage);
}

} // end pflag_package
