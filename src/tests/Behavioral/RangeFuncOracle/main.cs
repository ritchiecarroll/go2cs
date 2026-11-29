namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct T {
    internal bool failed;
}

public static void Logf(this ref T t, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    fmt.Printf("    %s\n"u8, fmt.Sprintf(format, args.ꓸꓸꓸ));
}

public static void Error(this ref T t, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    t.failed = true;
    fmt.Printf("    ERROR: %s"u8, fmt.Sprintln(args.ꓸꓸꓸ));
}

public static void Errorf(this ref T t, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    t.failed = true;
    fmt.Printf("    ERROR: %s\n"u8, fmt.Sprintf(format, args.ꓸꓸꓸ));
}

internal static void run(@string name, Action<ж<T>> test) {
    var t = Ꮡ(new T());
    fmt.Printf("=== RUN   %s\n"u8, name);

    var tʗ1 = t;
    func([GoFunc("run.func1")] () => {
        GoFrame ᒐ = default;
        try {
            var tʗ2 = tʗ1;
            defer([GoFunc("run.func1.1")] () => {
                var r = recover(); if (r != nil) {
                    tʗ2.failed = true;
                    fmt.Printf("    PANIC: %v\n"u8, r);
                }
            }, ref ᒐ);

            test(tʗ1);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();

    if (t.failed) {
        fmt.Printf("--- FAIL: %s\n"u8, name);
    } else {
        fmt.Printf("--- PASS: %s\n"u8, name);
    }
}

internal static void main() {
    run("TestNoVars", TestNoVars);
    run("TestCheck", TestCheck);
    run("TestCooperativeBadOfSliceIndex", TestCooperativeBadOfSliceIndex);
    run("TestCooperativeBadOfSliceIndexCheck", TestCooperativeBadOfSliceIndexCheck);
    run("TestTrickyIterAll", TestTrickyIterAll);
    run("TestTrickyIterOne", TestTrickyIterOne);
    run("TestTrickyIterZero", TestTrickyIterZero);
    run("TestTrickyIterZeroCheck", TestTrickyIterZeroCheck);
    run("TestTrickyIterEcho", TestTrickyIterEcho);
    run("TestTrickyIterEcho2", TestTrickyIterEcho2);
    run("TestBreak1", TestBreak1);
    run("TestBreak2", TestBreak2);
    run("TestContinue", TestContinue);
    run("TestBreak3", TestBreak3);
    run("TestBreak1BadA", TestBreak1BadA);
    run("TestBreak1BadB", TestBreak1BadB);
    run("TestMultiCont0", TestMultiCont0);
    run("TestMultiCont1", TestMultiCont1);
    run("TestMultiCont2", TestMultiCont2);
    run("TestMultiCont3", TestMultiCont3);
    run("TestMultiBreak0", TestMultiBreak0);
    run("TestMultiBreak1", TestMultiBreak1);
    run("TestMultiBreak2", TestMultiBreak2);
    run("TestMultiBreak3", TestMultiBreak3);
    run("TestPanickyIterator1", TestPanickyIterator1);
    run("TestPanickyIterator1Check", TestPanickyIterator1Check);
    run("TestPanickyIterator2", TestPanickyIterator2);
    run("TestPanickyIterator2Check", TestPanickyIterator2Check);
    run("TestPanickyIterator3", TestPanickyIterator3);
    run("TestPanickyIterator3Check", TestPanickyIterator3Check);
    run("TestPanickyIterator4", TestPanickyIterator4);
    run("TestPanickyIterator4Check", TestPanickyIterator4Check);
    run("TestVeryBad1", TestVeryBad1);
    run("TestVeryBad2", TestVeryBad2);
    run("TestVeryBadCheck", TestVeryBadCheck);
    run("TestOk", TestOk);
    run("TestBreak1BadDefer", TestBreak1BadDefer);
    run("TestReturns", TestReturns);
    run("TestGotoA", TestGotoA);
    run("TestGotoB", TestGotoB);
    run("TestPanicReturns", TestPanicReturns);
    run("TestRunBodyAfterPanic", TestRunBodyAfterPanic);
    run("TestRunBodyAfterPanicCheck", TestRunBodyAfterPanicCheck);
    run("TestTwoLevelReturn", TestTwoLevelReturn);
    run("TestTwoLevelReturnCheck", TestTwoLevelReturnCheck);
    run("Test70035", Test70035);
}

} // end main_package
