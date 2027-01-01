namespace go;

using fmt = fmt_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static bool invoked;

internal static uintptr onLocale(uintptr lpLocaleString) {
    invoked = true;
    return 1;
}

internal static uintptr onLocaleOther(uintptr lpLocaleString) {
    return 0;
}

internal static void nonConforming() { }

internal static uintptr wantLParam => /* uintptr(0x5A5A5A5A) */ 1515870810;

internal static uintptr seenLParam;

internal static uintptr onTimeFormat(uintptr timeFormatString, uintptr lparam) {
    seenLParam = lparam;
    return 0;
}

internal static readonly @string callbackPanicText = "callback panic"u8;

internal static uintptr onTimeFormatPanics(uintptr timeFormatString, uintptr lparam) {
    throw panic(callbackPanicText);
}

partial struct pair {
    internal uint32 a, b;
}

partial struct PWSTR /*ж<uint16>*/;

internal static partial void pointerParameters(ж<syscall.LazyProc> enumSystemLocalesW, ж<syscall.LazyProc> enumTimeFormatsEx) {
    enumSystemLocalesW.Call(syscall.NewCallback([GoFunc("pointerParameters.func1")] uintptr (ж<uint16> name) => {
        fmt.Println("text:", name != nil, name != nil && name.Value != 0);
        return (uintptr)(0);
    }), (uintptr)0x1);

    var p = Ꮡ(new pair(1, 2));
    [GoFunc("pointerParameters.func2")] void each(uintptr cb, @unsafe.Pointer arg) {
        var ᴋ0 = arg;
        enumTimeFormatsEx.Call(cb, 0, 0, (uintptr)ᴋ0);
        System.GC.KeepAlive(ᴋ0);
    }
    var pʗ1 = p;
    each(syscall.NewCallback([GoFunc("pointerParameters.func3")] uintptr (ж<uint16> format, ж<pair> q) => {
        fmt.Println("struct:", format.Value != 0, q.a, q == pʗ1);
        q.b += 5;
        return (uintptr)(0);
    }), @unsafe.Pointer.FromPinnedBox(p));
    each(syscall.NewCallback([GoFunc("pointerParameters.func4")] PWSTR (PWSTR format, uintptr _) => {
        fmt.Println("named:", format != nil, format.Value != 0);
        return default;
    }), nil);
    var pʗ2 = p;
    each(syscall.NewCallback([GoFunc("pointerParameters.func5")] uintptr (@unsafe.Pointer format, @unsafe.Pointer q) => {
        fmt.Println("unsafe.Pointer:", ~@unsafe.Pointer.To<uint16>(format) != 0, (@unsafe.Pointer.To<pair>(q)).b, q == @unsafe.Pointer.FromPinnedBox(pʗ2));
        (@unsafe.Pointer.To<pair>(q)).b += 5;
        return (uintptr)(0);
    }), @unsafe.Pointer.FromPinnedBox(p));
    each(syscall.NewCallback([GoFunc("pointerParameters.func6")] @unsafe.Pointer (uintptr format, ж<pair> q) => {
        fmt.Println("nil:", q == nil);
        return default;
    }), nil);
    fmt.Println("written:", p.b);
}

internal static void main() {
    var kernel32 = syscall.NewLazyDLL("kernel32.dll");
    var enumSystemLocalesW = kernel32.NewProc("EnumSystemLocalesW");

    var cb1 = syscall.NewCallback(onLocale);
    var cb2 = syscall.NewCallback(onLocale);
    fmt.Println("same-func-same-pointer:", cb1 == cb2);

    var cbOther = syscall.NewCallback(onLocaleOther);
    fmt.Println("different-func-different-pointer:", cbOther != cb1);

    enumSystemLocalesW.Call(cb1, (uintptr)0x1);
    fmt.Println("callback-invoked:", invoked);

    var enumTimeFormatsEx = kernel32.NewProc("EnumTimeFormatsEx");
    uintptr localeNameUserDefault = 0;
    enumTimeFormatsEx.Call(syscall.NewCallback(onTimeFormat), localeNameUserDefault, 0, wantLParam);
    fmt.Printf("lparam-round-trip: %#x (want %#x)\n"u8, seenLParam, wantLParam);

    fmt.Println("nonconforming-refusal:", refusalText());

    pointerParameters(enumSystemLocalesW, enumTimeFormatsEx);

    fmt.Println("callback-panic-unwinds:", panicUnwindText(enumTimeFormatsEx));
}

internal static @string /*out*/ panicUnwindText(ж<syscall.LazyProc> enumTimeFormatsEx) { @string @out = default; GoFrame ᒐ = default; try {
    defer([GoFunc("panicUnwindText.func1")] () => {
        var switchᴛ1 = recover();
        switch (switchᴛ1.type()) {
        case null: {
            @out = "<no-panic>";
            break;
        }
        case @string r: {
            @out = r;
            break;
        }
        default: {
            var r = switchᴛ1;
            @out = fmt.Sprintf("<non-string-panic:%T>"u8, r);
            break;
        }}
    }, ref ᒐ);
    uintptr localeNameUserDefault = 0;
    enumTimeFormatsEx.Call(syscall.NewCallback(onTimeFormatPanics), localeNameUserDefault, 0, wantLParam);
    @out = "<no-panic>";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }

internal static @string /*out*/ refusalText() { @string @out = default; GoFrame ᒐ = default; try {
    defer([GoFunc("refusalText.func1")] () => {
        var switchᴛ2 = recover();
        switch (switchᴛ2.type()) {
        case null: {
            @out = "<no-panic>";
            break;
        }
        case @string r: {
            @out = r;
            break;
        }
        default: {
            var r = switchᴛ2;
            @out = fmt.Sprintf("<non-string-panic:%T>"u8, r);
            break;
        }}
    }, ref ᒐ);
    syscall.NewCallback(nonConforming);
    @out = "<no-panic>";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }

} // end main_package
