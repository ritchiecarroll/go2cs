namespace go;

using fmt = fmt_package;
using lib = global::go.go.dflib_package;
using dflib = global::go.go.dflib_package;
using ꓸꓸꓸConditionFunc = variadic<main_package.ConditionFunc>;

partial class main_package {

public delegate (bool, error) ConditionFunc();

public delegate bool Pred(nint _);

public delegate bool Check<T>(T _);

partial struct poller {
    internal @string name;
}

internal static partial void run(this poller p, ConditionFunc c, channel<EmptyStruct> done) {
    var (ok, err) = c();
    fmt.Println(p.name, ok, err);
    close(done);
}

internal static partial void poll(nint n, ConditionFunc c, channel<EmptyStruct> done) {
    var (ok, err) = c();
    fmt.Println("poll", n, ok, err);
    close(done);
}

internal static partial void pollPlain(Func<(bool, error)> c, channel<EmptyStruct> done) {
    var (ok, err) = c();
    fmt.Println("plain", ok, err);
    close(done);
}

internal static partial void test(Pred p, nint x, channel<EmptyStruct> done) {
    fmt.Println("pred", x, p(x));
    close(done);
}

internal static partial void runCheck(Check<nint> c, channel<EmptyStruct> done) {
    fmt.Println("check", c(4));
    close(done);
}

internal static partial void all(channel<EmptyStruct> done, params ꓸꓸꓸConditionFunc fsʗp) {
    var fs = fsʗp.sslice();

    foreach (var (i, f) in range(fs)) {
        var (ok, err) = f();
        fmt.Println("all", i, ok, err);
    }
    close(done);
}

internal static partial void report(ConditionFunc c) {
    var (ok, _) = c();
    fmt.Println("deferred", ok);
}

internal static partial void main() {
    var done = new channel<EmptyStruct>(0);
    goǃ((ᴛ1, ᴛ2) => poll(1, ᴛ1, ᴛ2), (ConditionFunc)([GoFunc("main.func1")] () => (true, default)), done);
    ᐸꟷ(done);

    done = new channel<EmptyStruct>(0);
    goǃ(pollPlain, [GoFunc("main.func2")] (bool, error) () => (false, default), done);
    ᐸꟷ(done);

    done = new channel<EmptyStruct>(0);
    goǃ((ᴛ1, ᴛ2) => test(ᴛ1, 3, ᴛ2), (Pred)([GoFunc("main.func3")] (nint i) => i > 2), done);
    ᐸꟷ(done);

    done = new channel<EmptyStruct>(0);
    ref var p = ref heap<poller>(new poller("method"), out var Ꮡp);
    var pʗ1 = p;
    goǃ((ᴛ1, ᴛ2) => pʗ1.run(ᴛ1, ᴛ2), (ConditionFunc)([GoFunc("main.func4")] () => (true, fmt.Errorf("e%d"u8, (nint)7))), done);
    ᐸꟷ(done);

    func([GoFunc("main.func5")] () => { GoFrame ᒐ = default; try {
        defer(report, (ConditionFunc)([GoFunc("main.func5.1")] () => (true, default)), ref ᒐ);
        fmt.Println("body");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    done = new channel<EmptyStruct>(0);
    goǃ((ᴛ1, ᴛ2) => lib.Poll("lib go", ᴛ1, ᴛ2), (lib.ConditionFunc)([GoFunc("main.func6")] () => (true, default)), done);
    ᐸꟷ(done);

    func([GoFunc("main.func7")] () => { GoFrame ᒐ = default; try {
        var d = new channel<EmptyStruct>(0);
        defer((ᴛ1, ᴛ2) => lib.Poll("lib defer", ᴛ1, ᴛ2), (lib.ConditionFunc)([GoFunc("main.func7.1")] () => (false, default)), d, ref ᒐ);
        fmt.Println("lib body");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    done = new channel<EmptyStruct>(0);
    goǃ(lib.Report, (lib.StatusFunc)([GoFunc("main.func8")] () => 3), done);
    ᐸꟷ(done);

    done = new channel<EmptyStruct>(0);
    goǃ(lib.ReportPlain, [GoFunc("main.func9")] lib.Status () => 5, done);
    ᐸꟷ(done);

    done = new channel<EmptyStruct>(0);
    goǃ(runCheck, (Check<nint>)([GoFunc("main.func10")] (nint i) => i % 2 == 0), done);
    ᐸꟷ(done);

    done = new channel<EmptyStruct>(0);

    goǃ((ᴛ1, ᴛ2, ᴛ3) => all(ᴛ1, ᴛ2, ᴛ3), done, (ConditionFunc)([GoFunc("main.func11")] () => (true, default)), (ConditionFunc)([GoFunc("main.func12")] () => (false, default)));
    ᐸꟷ(done);

    pollPlain([GoFunc("main.func13")] () => (false, default), new channel<EmptyStruct>(0));
}

} // end main_package
