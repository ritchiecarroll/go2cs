namespace go;

using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using signal = go.os.signal_package;
using syscall = syscall_package;
using time = time_package;
using go.os;
using ꓸꓸꓸsyscallꓸSignal = variadic<syscall_package.Signal>;

partial class main_package {

internal static channel<Δos.Signal> got = new channel<Δos.Signal>(1);

internal static channel<Δos.Signal> mark = new channel<Δos.Signal>(1);

internal static void want(@string what, syscall.Signal s) {
    syscall.Kill(Δos.Getpid(), s);

    var gotᴛ1 = got;
    var selᴛ2 = time.After((time.Duration)(25000000000L));
    switch (select(ᐸꟷ(gotᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when gotᴛ1.ꟷᐳ(out var g): {
        fmt.Printf("%d %v, %s: %v\n"u8, s, s, what, g);
        break;
    }
    case 1 when selᴛ2.ꟷᐳ(out _): {
        fmt.Printf("%d %v, %s: nothing\n"u8, s, s, what);
        break;
    }}
}

internal static void drop(@string what, params ꓸꓸꓸsyscallꓸSignal signalsʗp) {
    var signals = signalsʗp.sslice();

    foreach (var (_, s) in range(signals)) {
        syscall.Kill(Δos.Getpid(), s);
    }

    syscall.Kill(Δos.Getpid(), syscall.SIGUSR1);
    ᐸꟷ(mark);

    var gotᴛ1 = got;
    var selᴛ4 = time.After(time.Second);
    switch (select(ᐸꟷ(gotᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ4, ꓸꓸꓸ))) {
    case 0 when gotᴛ1.ꟷᐳ(out var g): {
        fmt.Printf("%s: %v\n"u8, what, g);
        break;
    }
    case 1 when selᴛ4.ꟷᐳ(out _): {
        fmt.Printf("%s: nothing\n"u8, what);
        break;
    }}
}

internal static void main() {
    if (len(Δos.Args) > 1) {
        ref var s = ref heap(new nint(), out var Ꮡs);
        fmt.Sscan(Δos.Args[1], Ꮡs);
        syscall.Kill(Δos.Getpid(), (syscall.Signal)s);
        time.Sleep((time.Duration)(25000000000L));
        return;
    }

    signal.Notify(mark.AsSendOnly(), new syscall_SignalᴠSignal(syscall.SIGUSR1));

    var (r, w, _) = Δos.Pipe();
    r.Close();
    var (_, err) = w.Write(slice<byte>("x"u8));
    fmt.Println(err);
    signal.Notify(got.AsSendOnly(), new syscall_SignalᴠSignal(syscall.SIGPIPE));
    (_, err) = w.Write(slice<byte>("x"u8));
    fmt.Println(err, ᐸꟷ(got));
    signal.Stop(got.AsSendOnly());

    var signals = slice<syscall.Signal>([syscall.SIGPIPE, syscall.SIGALRM, syscall.SIGXCPU, syscall.SIGXFSZ, syscall.SIGVTALRM, syscall.SIGIO, syscall.SIGPWR, 35, 50, 64]);

    drop("no Notify"u8, append(signals, syscall.SIGPROF).ꓸꓸꓸ);

    foreach (var (_, s) in range(signals)) {
        signal.Notify(got.AsSendOnly(), new syscall_SignalᴠSignal(s));

        if (s != syscall.SIGPIPE) {
            want("Notify", s);
        }
    }

    signal.Notify(got.AsSendOnly(), new syscall_SignalᴠSignal(syscall.SIGPROF));
    drop("Notify(SIGPROF), which is the profiler's", syscall.SIGPROF);

    signal.Stop(got.AsSendOnly());
    drop("Stop"u8, signals.ꓸꓸꓸ);

    foreach (var (_, s) in range(signals)) {
        signal.Ignore(new syscall_SignalᴠSignal(s));
    }

    drop("Ignore"u8, signals.ꓸꓸꓸ);

    foreach (var (_, s) in range(slice<syscall.Signal>([syscall.SIGABRT, syscall.SIGSTKFLT, syscall.SIGSYS]))) {
        signal.Notify(got.AsSendOnly(), new syscall_SignalᴠSignal(s));
        want("Notify", s);
        want("again", s);

        var (me, _) = Δos.Executable();
        var errΔ1 = exec.Command(me, fmt.Sprint((nint)s)).Run();
        fmt.Printf("%d %v, no Notify: %v\n"u8, s, s, errΔ1);

        signal.Ignore(new syscall_SignalᴠSignal(s));
        drop("Ignore", s);
    }
}

} // end main_package
