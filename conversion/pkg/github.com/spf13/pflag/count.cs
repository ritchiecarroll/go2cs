// Converted from Go source: "count.go" in module github.com/spf13/pflag@v1.0.9.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.github.com.spf13;

using strconv = strconv_package;

partial class pflag_package {

partial struct countValue /*num:nint*/;

internal static ж<countValue> newCountValue(nint val, ж<nint> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p = val;
    return Ꮡp.Reinterpret<nint, countValue>();
}

internal static error Set⁔(/*this*/ ref countValue i, @string s) {
    if (s == "+1"u8) {
        i = i + 1;
        return default;
    }
    var (v, err) = strconv.ParseInt(s, 0, 0);
    i = (countValue)(nint)v;
    return err;
}

internal static @string Type⁔(/*this*/ ref countValue i) {
    return "count";
}

internal static @string String⁔(/*this*/ ref countValue i) { return strconv.Itoa((nint)(i)); }

internal static (any, error) countConv(@string sval) {
    var (i, err) = strconv.Atoi(sval);
    if (err != nil) {
        return (default, err);
    }
    return (i, default);
}

internal static (nint, error) GetCount⁔(/*this*/ ж<FlagSet> Ꮡf, @string name) {
    var (val, err) = Ꮡf.getFlagType(name, "count", countConv);
    if (err != nil) {
        return (0, err);
    }
    return (val._<nint>(), default);
}

internal static void CountVar⁔(/*this*/ ж<FlagSet> Ꮡf, ж<nint> p, @string name, @string usage) {
    Ꮡf.CountVarP(p, name, "", usage);
}

internal static void CountVarP⁔(/*this*/ ж<FlagSet> Ꮡf, ж<nint> p, @string name, @string shorthand, @string usage) {
    var flag = Ꮡf.VarPF(new countValueжValue(newCountValue(0, p)), name, shorthand, usage);
    flag.NoOptDefVal = "+1";
}

public static void CountVar(ж<nint> p, @string name, @string usage) {
    CommandLine.CountVar(p, name, usage);
}

public static void CountVarP(ж<nint> p, @string name, @string shorthand, @string usage) {
    CommandLine.CountVarP(p, name, shorthand, usage);
}

internal static ж<nint> Count⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, @string usage) {
    var p = @new<nint>();
    Ꮡf.CountVarP(p, name, "", usage);
    return p;
}

internal static ж<nint> CountP⁔(/*this*/ ж<FlagSet> Ꮡf, @string name, @string shorthand, @string usage) {
    var p = @new<nint>();
    Ꮡf.CountVarP(p, name, shorthand, usage);
    return p;
}

public static ж<nint> Count(@string name, @string usage) {
    return CommandLine.CountP(name, "", usage);
}

public static ж<nint> CountP(@string name, @string shorthand, @string usage) {
    return CommandLine.CountP(name, shorthand, usage);
}

} // end pflag_package
