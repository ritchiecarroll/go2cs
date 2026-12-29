namespace go;

using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using signal = go.os.signal_package;
using runtime = runtime_package;
using strings = strings_package;
using Δsync = sync_package;
using syscall = syscall_package;
using time = time_package;
using @unsafe = unsafe_package;
using go.os;

partial class main_package {

internal static void child(@string name) {
    foreach (var (_, sys) in range(slice<ж<syscall.SysProcAttr>>([default, Ꮡ(new syscall.SysProcAttr(Pdeathsig: syscall.SIGTERM))]))) {
        var c = exec.Command("grep", "SigIgn", "/proc/self/status");
        c.SysProcAttr = sys;
        var (@out, err) = c.CombinedOutput();
        fmt.Printf("%s: %s %v\n"u8, name, strings.Fields((@string)@out)[1], err);
    }
}

internal static void blocked() { GoFrame ᒐ = default; try {
    runtime.LockOSThread();
    defer(runtime.UnlockOSThread, ref ᒐ);

    uintptr setMask = 2;
    ref var set = ref heap(new uint64(), out var Ꮡset);
    set = (uint64)((uint64)1 << (int)(syscall.SIGUSR1 - 1) | (uint64)1 << (int)(syscall.SIGTERM - 1));
    ref var old = ref heap(new uint64(), out var Ꮡold);
    old = 0;
    var ᴋ0 = Ꮡset;
    var ᴋ1 = Ꮡold;
        syscall.RawSyscall6(syscall.SYS_RT_SIGPROCMASK, setMask, (uintptr)ᴋ0, (uintptr)ᴋ1, 8, 0, 0);
    System.GC.KeepAlive(ᴋ0);
    System.GC.KeepAlive(ᴋ1);
    defer([GoFunc("blocked.func1")] () => {
        var ᴋ2 = Ꮡold;
                syscall.RawSyscall6(syscall.SYS_RT_SIGPROCMASK, setMask, (uintptr)ᴋ2, 0, 8, 0, 0);
        System.GC.KeepAlive(ᴋ2);
    }, ref ᒐ);

    foreach (var (_, sys) in range(slice<ж<syscall.SysProcAttr>>([default, Ꮡ(new syscall.SysProcAttr(Pdeathsig: syscall.SIGTERM))]))) {
        var c = exec.Command("grep", "SigBlk", "/proc/self/status");
        c.SysProcAttr = sys;
        var (@out, err) = c.CombinedOutput();
        fmt.Printf("blocked: %s %v\n"u8, strings.Fields((@string)@out)[1], err);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void startedIgnoring(syscall.Signal s) {
    fmt.Println("ignored:", signal.Ignored(new syscall_SignalᴠSignal(s)));
    child("child");

    syscall.Kill(Δos.Getpid(), s);
    time.Sleep(time.Second);
    fmt.Println("alive");

    var ch = new channel<Δos.Signal>(1);
    signal.Notify(ch.AsSendOnly(), new syscall_SignalᴠSignal(s));
    child("after Notify");
    syscall.Kill(Δos.Getpid(), s);

    var chᴛ1 = ch;
    var selᴛ2 = time.After((time.Duration)(10000000000L));
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out _): {
        fmt.Println("delivered");
        break;
    }
    case 1 when selᴛ2.ꟷᐳ(out _): {
        fmt.Println("not delivered");
        break;
    }}

    signal.Reset(new syscall_SignalᴠSignal(s));
    child("after Reset");
}

internal static void replaced(bool ignore) {
    if (ignore) {
        signal.Ignore(new syscall_SignalᴠSignal(syscall.SIGTERM), new syscall_SignalᴠSignal(syscall.SIGALRM), new syscall_SignalᴠSignal(syscall.SIGPIPE));
        signal.Notify(new channel<Δos.Signal>(1).AsSendOnly(), new syscall_SignalᴠSignal(syscall.SIGQUIT), new syscall_SignalᴠSignal(syscall.SIGUSR2));
    }

    fmt.Println(syscall.Exec("/no/such/program", ["program"], Δos.Environ()));
    child("child");
    var (grep, _) = exec.LookPath("grep");
    fmt.Println(syscall.Exec(grep, ["grep", "Sig[BI]", "/proc/self/status"], Δos.Environ()));
}

internal static partial void main() {
    if (len(Δos.Args) > 2) {
        replaced(Δos.Args[2] == "ignore");
        return;
    }

    if (len(Δos.Args) > 1) {
        ref var s = ref heap(new nint(), out var Ꮡs);
        fmt.Sscan(Δos.Args[1], Ꮡs);
        startedIgnoring((syscall.Signal)s);
        return;
    }

    child("plain");
    blocked();

    var (me, _) = Δos.Executable();

    var started = slice<syscall.Signal>([syscall.SIGHUP, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGUSR1, syscall.SIGCHLD, syscall.SIGTSTP, syscall.SIGWINCH]);
    var outputs = new slice<@string>(len(started));
    ref var all = ref heap(new Δsync.WaitGroup(), out var Ꮡall);

    foreach (var (i, s) in range(started)) {
        Ꮡall.Add(1);
        var outputsʗ1 = outputs;
        goǃ([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡall.Done, ref ᒐ);
            var (@out, err) = exec.Command("/bin/sh", "-c", fmt.Sprintf("trap '' %d; exec '%s' %d 2>/dev/null"u8, s, me, s)).Output();
            outputsʗ1[i] = fmt.Sprintf("== started with %v ignored: %v\n%s"u8, s, err, @out);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }

    Ꮡall.Wait();
    fmt.Print(strings.Join(outputs, ""));

    foreach (var (_, how) in range(slice<@string>(["plain", "ignore"]))) {
        foreach (var (_, inherited) in range(slice<@string>(["", "trap '' 1 3 15; "]))) {
            var (@out, err) = exec.Command("/bin/sh", "-c", fmt.Sprintf("%sexec '%s' exec %s"u8, inherited, me, how)).Output();
            fmt.Printf("== Exec, %s, after %q: %v\n%s"u8, how, inherited, err, @out);
        }
    }

    foreach (var (_, s) in range(slice<syscall.Signal>([syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGPIPE, syscall.SIGWINCH, syscall.SIGURG, syscall.SIGCHLD]))) {
        signal.Ignore(new syscall_SignalᴠSignal(s));
        child("Ignore "u8 + s.String());
        signal.Reset(new syscall_SignalᴠSignal(s));
        child("Reset "u8 + s.String());
    }

    signal.Ignore();
    child("Ignore all");
}

} // end main_package
