namespace go;

using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using signal = go.os.signal_package;
using syscall = syscall_package;
using time = time_package;
using System.Runtime.CompilerServices;
using go.os;

partial class main_package {

internal static error /*err*/ execNothing(nint times) {
    error err = default;

    foreach (var _ᴛ1 in range(times)) {
        err = syscall.Exec("/no/such/program", ["program"], default);
    }

    return err;
}

internal static partial void beside(@string what, Func<error> raise, Func<error> @do) {
    var (stop, stopped) = (new channel<bool>(0), new channel<error>(0));

    var stopʗ1 = stop;
    var stoppedʗ1 = stopped;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("beside.func1")] () => {
        error errΔ1 = default;

        for (;;) {
            var stopᴛ1 = stopʗ1;
            switch (builtin.trySelect(ᐸꟷ(stopᴛ1, ꓸꓸꓸ))) {
            case 0 when stopᴛ1.ꟷᐳ(out _): {
                stoppedʗ1.ᐸꟷ(errΔ1);
                return;
            }
            default: {
                errΔ1 = raise();
                break;
            }}
        }
    });

    var err = @do();
    stop.ᐸꟷ(true);
    fmt.Println(what + ":", err, ᐸꟷ(stopped));
}

internal static void afterIgnoringAll() {
    signal.Ignore();
    fmt.Println("a child of a program that ignores everything:", exec.Command("true").Run());
    var c = new channel<Δos.Signal>(1);
    signal.Notify(c.AsSendOnly(), new syscall_SignalᴠSignal(syscall.SIGINT), new syscall_SignalᴠSignal(syscall.SIGABRT));

    foreach (var (_, s) in range(slice<syscall.Signal>([syscall.SIGINT, syscall.SIGABRT, syscall.SIGABRT, syscall.SIGINT]))) {
        syscall.Kill(Δos.Getpid(), s);
        receive(c);
    }
}

internal static void receive(channel<Δos.Signal> c) {
    var cᴛ1 = c;
    var selᴛ3 = time.After((time.Duration)(10000000000L));
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ3, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var s): {
        fmt.Println("Notify delivers", s);
        break;
    }
    case 1 when selᴛ3.ꟷᐳ(out _): {
        fmt.Println("Notify delivers nothing");
        break;
    }}
}

internal static partial void main() {
    if (len(Δos.Args) > 1) {
        afterIgnoringAll();
        return;
    }

    var (r, w, err) = Δos.Pipe();

    if (err != nil) {
        throw panic(err);
    }

    r.Close();
    var wʗ1 = w;
    var write = [GoFunc("main.func1")] () => {
        var (_, errΔ1) = wʗ1.Write(slice<byte>("x"u8));
        return errΔ1;
    };
    var terminate = [GoFunc("main.func2")] () => {
        time.Sleep(20 * time.Microsecond);
        return syscall.Kill(Δos.Getpid(), syscall.SIGTERM);
    };
    var manyExecs = [GoFunc("main.func3")] () => execNothing(30000);

    var manyChildren = [GoFunc("main.func4")] () => {
        error errΔ2 = default;
        foreach (var _ᴛ1 in range(300)) {
            var e = exec.Command("true").Run(); if (e != nil) {
                errΔ2 = e;
            }
        }

        return errΔ2;
    };

    beside("Execs beside writes to a closed pipe", write, manyExecs);

    signal.Ignore(new syscall_SignalᴠSignal(syscall.SIGPIPE), new syscall_SignalᴠSignal(syscall.SIGTERM));
    execNothing(1);
    beside("Execs beside writes, SIGPIPE ignored", write, manyExecs);
    beside("Execs beside ignored SIGTERMs", terminate, manyExecs);
    beside("Children beside ignored SIGTERMs", terminate, manyChildren);
    fmt.Println("ignored:", signal.Ignored(new syscall_SignalᴠSignal(syscall.SIGPIPE)), signal.Ignored(new syscall_SignalᴠSignal(syscall.SIGTERM)));

    var c = new channel<Δos.Signal>(1);
    signal.Notify(c.AsSendOnly(), new syscall_SignalᴠSignal(syscall.SIGTERM));
    execNothing(1);
    fmt.Println("ignored:", signal.Ignored(new syscall_SignalᴠSignal(syscall.SIGTERM)), terminate());
    receive(c);

    var (me, _) = Δos.Executable();
    (var @out, err) = exec.Command("/bin/sh", "-c", @"trap '' INT; exec ""$0"" again", me).CombinedOutput();
    fmt.Printf("%s%v\n"u8, @out, err);
}

} // end main_package
