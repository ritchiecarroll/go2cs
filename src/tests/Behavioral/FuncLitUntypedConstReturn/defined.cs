global using aliasFlag = go.main_package.flag;

namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct name /*@string*/;
partial struct flag /*bool*/;

internal static @string String(this name n) { return "<"u8 + ((@string)n) + ">"u8; }

internal static readonly @string prefix = "p"u8;
internal const bool on = true;

internal static nint count = 3;
internal static name someName = ((name)(@string)"n");
internal static flag someFlag = ((flag)true);

internal static partial void showDefined<T>(Func<T> f) {
    any held = (f()).OrTypedNilOf();
    var (_, isName) = held._<name>(ᐧ);
    var (_, isFlag) = held._<flag>(ᐧ);
    fmt.Printf("%T %T %v %t %t\n"u8, (f).OrTypedNilFunc(), held, held, isName, isFlag);
}

internal static partial void definedResults() {
    var comparison = [GoFunc("definedResults.func1")] flag () => count > 2;
    showDefined(comparison);
    var constant = [GoFunc("definedResults.func2")] flag () => {
        if (count > 5) {
            return on;
        }
        return ((flag)((bool)(count > 2)  &&  (bool)!on));
    };
    showDefined(constant);
    var negated = [GoFunc("definedResults.func3")] aliasFlag () => {
        if (count > 5) {
            return !on;
        }
        return someFlag;
    };
    showDefined(negated);
    var literal = [GoFunc("definedResults.func4")] flag () => {
        switch (count) {
        case 1: {
            return false;
        }
        case 2: {
            return someFlag;
        }}

        return true;
    };
    showDefined(literal);
    var joined = [GoFunc("definedResults.func5")] name () => {
        if (count > 5) {
            return prefix + "x";
        }
        return "a"u8 + "b"u8;
    };
    showDefined(joined);
    var named = [GoFunc("definedResults.func6")] name () => {
        foreach (var i in range(count)) {
            if (i == 5) {
                return prefix;
            }
        }
        return someName;
    };
    showDefined(named);
    var single = [GoFunc("definedResults.func7")] name () => {
        if (count > 2) {
            return (@string)"s";
        }
        return someName;
    };
    showDefined(single);
    var deferred = [GoFunc("definedResults.func8")] name () => { GoFrame ᒐ = default; try {
        defer([GoFunc("definedResults.func8.1")] () => {
            count++;
        }, ref ᒐ);
        return "d"u8 + "e"u8;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } };
    if (count > 2) {
        deferred = [GoFunc("definedResults.func9")] name () => {
            if (count > 100) {
                return someName;
            }
            return ((@string)"f"u8);
        };
    }
    showDefined(deferred);
    var typed = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("definedResults.func10")] () => {
        [GoFunc("definedResults.func10.1")] @string inner() => "i";
        return (name)inner();
    };
    showDefined(typed);
    fmt.Println(comparison(), constant(), negated(), literal(), joined(), named(), single(), deferred(), typed());
}

} // end main_package
