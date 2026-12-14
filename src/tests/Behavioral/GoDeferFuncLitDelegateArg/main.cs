namespace go;

using fmt = fmt_package;

partial class main_package {

public delegate (bool, error) ConditionFunc();

public delegate bool Pred(nint _);

partial struct poller {
    internal @string name;
}

internal static void run(this poller p, ConditionFunc c, channel<EmptyStruct> done) {
    var (ok, err) = c();
    fmt.Println(p.name, ok, err);
    close(done);
}

internal static void poll(nint n, ConditionFunc c, channel<EmptyStruct> done) {
    var (ok, err) = c();
    fmt.Println("poll", n, ok, err);
    close(done);
}

internal static void pollPlain(Func<(bool, error)> c, channel<EmptyStruct> done) {
    var (ok, err) = c();
    fmt.Println("plain", ok, err);
    close(done);
}

internal static void test(Pred p, nint x, channel<EmptyStruct> done) {
    fmt.Println("pred", x, p(x));
    close(done);
}

internal static void report(ConditionFunc c) {
    var (ok, _) = c();
    fmt.Println("deferred", ok);
}

internal static partial void main() {
    var done = new channel<EmptyStruct>(0);
    goǃ((ᴛ1, ᴛ2) => poll(1, ᴛ1, ᴛ2), [GoFunc("main.func1")] () => (true, default), done);
    ᐸꟷ(done);

    done = new channel<EmptyStruct>(0);
    goǃ(pollPlain, [GoFunc("main.func2")] () => (false, default), done);
    ᐸꟷ(done);

    done = new channel<EmptyStruct>(0);
    goǃ((ᴛ1, ᴛ2) => test(ᴛ1, 3, ᴛ2), [GoFunc("main.func3")] (nint i) => i > 2, done);
    ᐸꟷ(done);

    done = new channel<EmptyStruct>(0);
    ref var p = ref heap<poller>(new poller("method"), out var Ꮡp);
    var pʗ1 = p;
    goǃ((ᴛ1, ᴛ2) => pʗ1.run(ᴛ1, ᴛ2), [GoFunc("main.func4")] () => (true, fmt.Errorf("e%d"u8, (nint)7)), done);
    ᐸꟷ(done);

    func([GoFunc("main.func5")] () => { GoFrame ᒐ = default; try {
        defer(report, [GoFunc("main.func5.1")] () => (true, default), ref ᒐ);
        fmt.Println("body");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
