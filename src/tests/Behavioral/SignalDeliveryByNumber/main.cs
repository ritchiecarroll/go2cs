namespace go;

using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using signal = go.os.signal_package;
using syscall = syscall_package;
using time = time_package;
using go.os;

partial class main_package {

internal static channel<Δos.Signal> got = new channel<Δos.Signal>(1);

internal static void send(@string what, syscall.Signal s, time.Duration wait) {
    syscall.Kill(Δos.Getpid(), s);

    var gotᴛ1 = got;
    var selᴛ2 = time.After(wait);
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

internal static void main() {
    if (len(Δos.Args) > 1) {
        ref var s = ref heap(new nint(), out var Ꮡs);
        fmt.Sscan(Δos.Args[1], Ꮡs);
        syscall.Kill(Δos.Getpid(), (syscall.Signal)s);
        time.Sleep((time.Duration)(10000000000L));
        return;
    }

    var (r, w, _) = Δos.Pipe();
    r.Close();
    var (_, err) = w.Write(slice<byte>("x"u8));
    fmt.Println(err);
    signal.Notify(got.AsSendOnly(), new syscall_SignalᴠSignal(syscall.SIGPIPE));
    (_, err) = w.Write(slice<byte>("x"u8));
    fmt.Println(err, ᐸꟷ(got));
    signal.Stop(got.AsSendOnly());

    time.Duration @short = /* 100 * time.Millisecond */ 100000000;
    time.Duration @long = /* 10 * time.Second */ 10000000000;

    foreach (var (_, s) in range(slice<syscall.Signal>([syscall.SIGPIPE, syscall.SIGALRM, syscall.SIGXCPU, syscall.SIGXFSZ, syscall.SIGVTALRM, syscall.SIGIO, syscall.SIGPWR, 35, 50, 64]))) {
        send("no Notify", s, @short);
        signal.Notify(got.AsSendOnly(), new syscall_SignalᴠSignal(s));
        send("Notify", s, @long);
        signal.Stop(got.AsSendOnly());
        send("Stop", s, @short);
        signal.Ignore(new syscall_SignalᴠSignal(s));
        send("Ignore", s, @short);
    }

    foreach (var (_, s) in range(slice<syscall.Signal>([syscall.SIGABRT, syscall.SIGSTKFLT, syscall.SIGSYS]))) {
        signal.Notify(got.AsSendOnly(), new syscall_SignalᴠSignal(s));
        send("Notify", s, @long);
        send("again", s, @long);
        signal.Ignore(new syscall_SignalᴠSignal(s));
        send("Ignore", s, @short);

        var (me, _) = Δos.Executable();
        var errΔ1 = exec.Command(me, fmt.Sprint((nint)s)).Run();
        fmt.Printf("%d %v, no Notify: %v\n"u8, s, s, errΔ1);
    }
}

} // end main_package
