namespace go;

using fmt = fmt_package;

partial class main_package {

internal static channel<nint> gch = new channel<nint>(1);

internal static nint sum(channel<nint> @out, nint a, nint b) {
    nint r = a + b;
    @out.ᐸꟷ(r);
    return r;
}

internal static (nint, error) pair(channel<nint> @out, nint n) {
    @out.ᐸꟷ(n * n);
    return (n * n, default);
}

internal static nint nib() {
    gch.ᐸꟷ(5);
    return 5;
}

internal static void emit(channel<nint> @out) {
    @out.ᐸꟷ(8);
}

internal static partial void main() {
    var @out = new channel<nint>(0);

    goǃ(ᴛ1 => sum(ᴛ1, 3, 4), @out);
    fmt.Println("sum:", ᐸꟷ(@out));

    goǃ(ᴛ1 => pair(ᴛ1, 6), @out);
    fmt.Println("pair:", ᐸꟷ(@out));

    goǃ(() => nib());
    fmt.Println("nib:", ᐸꟷ(gch));

    var outʗ1 = @out;
    goǃ([GoFunc("main.func1")] () => {
        outʗ1.ᐸꟷ(1);
    });
    fmt.Println("lit:", ᐸꟷ(@out));

    goǃ(emit, @out);
    fmt.Println("emit:", ᐸꟷ(@out));

    goǃ([GoFunc("main.func2")] error (channel<nint> o) => { error retErr = default; GoFrame ᒐ = default; try {
        var oʗ1 = o;
        defer([GoFunc("main.func2.1")] () => {
            oʗ1.ᐸꟷ(11);
        }, ref ᒐ);
        retErr = default; goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return retErr; }, @out);
    fmt.Println("litval:", ᐸꟷ(@out));

    goǃ([GoFunc("main.func3")] error (channel<nint> o, nint n) => {
        o.ᐸꟷ(n * 2);
        if (n < 0) {
            return fmt.Errorf("negative %d"u8, n);
        }
        return default;
    }, @out, (nint)6);
    fmt.Println("litmulti:", ᐸꟷ(@out));

    stringAsAny();
    zeroAsAny();
}

partial struct label /*@string*/;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string definedˢ = "defined"u8;

internal static partial void stringAsAny() {
    var any1 = new channel<any>(0);
    @string text = "text";
    var any1ʗ1 = any1;
    goǃ([GoFunc("stringAsAny.func1")] (any x) => {
        any1ʗ1.ᐸꟷ(x);
    }, (any)((@string)"constant"));
    fmt.Println("any constant:", ᐸꟷ(any1));
    var any1ʗ2 = any1;
    goǃ([GoFunc("stringAsAny.func2")] (any x) => {
        any1ʗ2.ᐸꟷ(x);
    }, (any)text);
    fmt.Println("any variable:", ᐸꟷ(any1));
    var any1ʗ3 = any1;
    goǃ([GoFunc("stringAsAny.func3")] (any x) => {
        any1ʗ3.ᐸꟷ(x);
    }, (any)(text + "!"));
    fmt.Println("any expression:", ᐸꟷ(any1));
    foreach (var (_, name) in range(slice<@string>(["loop"]))) {
        var any1ʗ4 = any1;
        goǃ([GoFunc("stringAsAny.func4")] bool (any x) => {
            any1ʗ4.ᐸꟷ(x);
            return true;
        }, (any)name);
        fmt.Println("any loop:", ᐸꟷ(any1));
    }
    var any1ʗ5 = any1;
    goǃ([GoFunc("stringAsAny.func5")] (any x) => {
        any1ʗ5.ᐸꟷ(x);
    }, (label)(@string)definedˢ);
    fmt.Println("any defined:", ᐸꟷ(any1));
    var any1ʗ6 = any1;
    goǃ([GoFunc("stringAsAny.func6")] (any x) => {
        any1ʗ6.ᐸꟷ(x);
    }, (nint)5);
    fmt.Println("any int:", ᐸꟷ(any1));
    var any1ʗ7 = any1;
    goǃ([GoFunc("stringAsAny.func7")] (any x) => {
        any1ʗ7.ᐸꟷ(x);
    }, (any)(default));
    fmt.Println("any nil:", ᐸꟷ(any1));
    var any1ʗ8 = any1;
    goǃ([GoFunc("stringAsAny.func8")] (any x, nint n) => {
        any1ʗ8.ᐸꟷ(x);
    }, text, (nint)1);
    fmt.Println("any two:", ᐸꟷ(any1));
    var any1ʗ9 = any1;
    goǃ([GoFunc("stringAsAny.func9")] (@string x) => {
        any1ʗ9.ᐸꟷ(x);
    }, text);
    fmt.Println("string:", ᐸꟷ(any1));
    var any1ʗ10 = any1;
    [GoFunc("stringAsAny.func10")] void send(any x) {
        any1ʗ10.ᐸꟷ(x);
    }
    var sendʗ1 = send;
    goǃ(sendʗ1, text);
    fmt.Println("any value:", ᐸꟷ(any1));
    var done = new channel<bool>(0);
    var any1ʗ11 = any1;
    var doneʗ1 = done;
    goǃ([GoFunc("stringAsAny.func11")] () => { GoFrame ᒐ = default; try {
        var any1ʗ12 = any1ʗ11;
        defer([GoFunc("stringAsAny.func11.1")] (any x) => {
            any1ʗ12.ᐸꟷ(x);
        }, text, ref ᒐ);
        doneʗ1.ᐸꟷ(true);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    ᐸꟷ(done);
    fmt.Println("any deferred:", ᐸꟷ(any1));
}

} // end main_package
