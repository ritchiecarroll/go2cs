// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Converted from Go source: "golangflag.go" in module github.com/spf13/pflag@v1.0.9.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.github.com.spf13;

using goflag = flag_package;
using reflect = reflect_package;
using strings = strings_package;
using time = time_package;
using flag = flag_package;

partial class pflag_package {

internal static bool isGotestFlag(@string flag) {
    return strings.HasPrefix(flag, "-test.");
}

internal static bool isGotestShorthandFlag(@string flag) {
    return strings.HasPrefix(flag, "test.");
}

partial struct flagValueWrapper {
    internal goflag.Value inner;
    internal @string flagType;
}

partial interface goBoolFlag :
    goflag.Value
{
    bool IsBoolFlag();
}

internal static partial Value wrapFlagValue(goflag.Value v) {
    var (pvΔ1, ok) = v._<Value>(ᐧ); if (ok) {
        return pvΔ1;
    }

    var pv = Ꮡ(new flagValueWrapper(
        inner: v
    ));

    var t = reflect.TypeOf(v);
    if (t.Kind() == reflect.Interface || t.Kind() == reflect.Ptr) {
        t = t.Elem();
    }

    pv.flagType = strings.TrimSuffix(t.Name(), "Value");
    return new flagValueWrapperжValue(pv);
}

internal static partial @string String⁔(/*this*/ ref flagValueWrapper v) {
    return v.inner.String();
}

internal static partial error Set⁔(/*this*/ ref flagValueWrapper v, @string s) {
    return v.inner.Set(s);
}

internal static @string Type⁔(/*this*/ ref flagValueWrapper v) {
    return v.flagType;
}

public static partial ж<Flag> PFlagFromGoFlag(ж<goflag.Flag> Ꮡgoflag) {
    ref var goflagΔ1 = ref Ꮡgoflag.DerefOrNull();

    var evalᴛ1 = wrapFlagValue(goflagΔ1.Value);
    var evalᴛ2 = goflagΔ1.Value.String();
    var flag = Ꮡ(new Flag(
        Name: goflagΔ1.Name,
        Usage: goflagΔ1.Usage,
        Value: evalᴛ1,
        DefValue: evalᴛ2
    ));
    if (len(flag.Name) == 1) {
        flag.Shorthand = flag.Name;
    }
    var (fv, ok) = goflagΔ1.Value._<goBoolFlag>(ᐧ); if (ok && fv.IsBoolFlag()) {
        flag.NoOptDefVal = "true";
    }
    return flag;
}

internal static void AddGoFlag⁔(/*this*/ ж<FlagSet> Ꮡf, ж<goflag.Flag> Ꮡgoflag) {
    ref var goflagΔ1 = ref Ꮡgoflag.DerefOrNull();

    if (Ꮡf.Lookup(goflagΔ1.Name) != nil) {
        return;
    }
    var newflag = PFlagFromGoFlag(Ꮡgoflag);
    Ꮡf.AddFlag(newflag);
}

internal static void AddGoFlagSet⁔(/*this*/ ж<FlagSet> Ꮡf, ж<goflag.FlagSet> ᏑnewSet) {
    ref var f = ref Ꮡf.DerefOrNull();
    ref var newSet = ref ᏑnewSet.DerefOrNull();

    if (ᏑnewSet == nil) {
        return;
    }
    newSet.VisitAll([GoFunc("(*FlagSet).AddGoFlagSet.func1")] (ж<goflag.Flag> goflagΔ1) => {
        Ꮡf.AddGoFlag(goflagΔ1);
    });
    if (f.addedGoFlagSets == nil) {
        f.addedGoFlagSets = new slice<ж<goflag.FlagSet>>(0);
    }
    f.addedGoFlagSets = append(f.addedGoFlagSets, ᏑnewSet);
}

internal static void CopyToGoFlagSet⁔(/*this*/ ref FlagSet f, ж<goflag.FlagSet> newSet) {
    f.VisitAll([GoFunc("(*FlagSet).CopyToGoFlagSet.func1")] (ж<Flag> flag) => {
        @string usage = flag.Usage;
        if (flag.Deprecated != ""u8) {
            usage += " (DEPRECATED: "u8 + flag.Deprecated + ")"u8;
        }

        switch ((~flag).Value.type()) {
        case ж<stringValue> value: {
            newSet.Value.StringVar(value.Reinterpret<stringValue, @string>(), flag.Name, flag.DefValue, usage);
            break;
        }
        case ж<intValue> value: {
            newSet.Value.IntVar(value.Reinterpret<intValue, nint>(), flag.Name, ~value.Reinterpret<intValue, nint>(), usage);
            break;
        }
        case ж<int64Value> value: {
            newSet.Value.Int64Var(value.Reinterpret<int64Value, int64>(), flag.Name, ~value.Reinterpret<int64Value, int64>(), usage);
            break;
        }
        case ж<uintValue> value: {
            newSet.Value.UintVar(value.Reinterpret<uintValue, nuint>(), flag.Name, ~value.Reinterpret<uintValue, nuint>(), usage);
            break;
        }
        case ж<uint64Value> value: {
            newSet.Value.Uint64Var(value.Reinterpret<uint64Value, uint64>(), flag.Name, ~value.Reinterpret<uint64Value, uint64>(), usage);
            break;
        }
        case ж<durationValue> value: {
            newSet.Value.DurationVar(value.Reinterpret<durationValue, time.Duration>(), flag.Name, ~value.Reinterpret<durationValue, time.Duration>(), usage);
            break;
        }
        case ж<float64Value> value: {
            newSet.Value.Float64Var(value.Reinterpret<float64Value, float64>(), flag.Name, ~value.Reinterpret<float64Value, float64>(), usage);
            break;
        }
        default: {
            var value = (~flag).Value;
            newSet.Value.Var((~flag).Value, flag.Name, usage);
            break;
        }}
    });
}

public static error ParseSkippedFlags(slice<@string> osArgs, ж<goflag.FlagSet> goFlagSet) {
    slice<@string> skippedFlags = default;
    foreach (var (_, f) in range(osArgs)) {
        if (isGotestFlag(f)) {
            skippedFlags = append(skippedFlags, f);
        }
    }
    return goFlagSet.Parse(skippedFlags);
}

} // end pflag_package
