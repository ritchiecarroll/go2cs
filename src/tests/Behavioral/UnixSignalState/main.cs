namespace go;

using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using signal = go.os.signal_package;
using strings = strings_package;
using syscall = syscall_package;
using time = time_package;
using go.os;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static @string me = Δos.Executable().Item1;

internal static slice<@string> ignored = ["perl", "-e", @"for (sort keys %SIG) { print ""$_ "" if $SIG{$_} eq ""IGNORE"" && $_ !~ /^(FPE|CLD)$/ } print ""\n"""];

internal static void child(@string what) {
    var (@out, err) = exec.Command(ignored[0], ignored[1..].ꓸꓸꓸ).CombinedOutput();
    fmt.Printf("%s: [%s] %v\n"u8, what, strings.TrimSpace((@string)@out), err);
}

internal static void started(@string names, params ꓸꓸꓸstring argsʗp) {
    var args = argsʗp.slice();

    var c = exec.Command("/bin/sh"u8, appendꓸꓸꓸ(slice<@string>(["-c", "trap '' "u8 + names + @"; exec ""$0"" ""$@"""u8, me]), args).ꓸꓸꓸ);
    var (@out, err) = c.Output();
    fmt.Printf("== started with %s ignored, %v: %v\n%s"u8, names, args, err, @out);
}

internal static void send(syscall.Signal s) {
    syscall.Kill(Δos.Getpid(), s);
    time.Sleep(time.Second);
}

internal static void receive(@string what, channel<Δos.Signal> c) {
    var cᴛ1 = c;
    var selᴛ2 = time.After((time.Duration)(10000000000L));
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var s): {
        fmt.Println(what, "delivers", s);
        break;
    }
    case 1 when selᴛ2.ꟷᐳ(out _): {
        fmt.Println(what, "delivers nothing");
        break;
    }}
}

[GoLazy] partial class lazyᴛnamed { internal static map<@string, syscall.Signal> named = new map<@string, syscall.Signal>{["HUP"] = syscall.SIGHUP, ["INT"] = syscall.SIGINT, ["QUIT"] = syscall.SIGQUIT, ["TERM"] = syscall.SIGTERM, ["ABRT"] = syscall.SIGABRT, ["SYS"] = syscall.SIGSYS, ["USR2"] = syscall.SIGUSR2}; }

internal static void again(slice<@string> args) {
    var exprᴛ1 = args[0];
    switch (ᐧ) {
    case {} when exprᴛ1 == "die"u8: {
        send(named[args[1]]);
        fmt.Println("alive");
        break;
    }
    case {} when exprᴛ1 == "inherit"u8: {
        syscall.Signal s = named[args[1]];
        fmt.Println("ignored:", signal.Ignored(new syscall_SignalᴠSignal(s)));
        child("child");
        var c = new channel<Δos.Signal>(1);
        signal.Notify(c.AsSendOnly(), new syscall_SignalᴠSignal(s));
        child("after Notify");
        send(s);
        receive("Notify", c);
        signal.Reset(new syscall_SignalᴠSignal(s));
        child("after Reset");
        break;
    }
    case {} when exprᴛ1 == "exec"u8: {
        if (len(args) > 1) {
            signal.Ignore(new syscall_SignalᴠSignal(named[args[1]]));
            fmt.Println(syscall.Exec("/no/such/program", ["x"], Δos.Environ()));
            signal.Reset(new syscall_SignalᴠSignal(named[args[1]]));
            send(named[args[1]]);
            fmt.Println("not reached");
        }
        signal.Ignore(new syscall_SignalᴠSignal(syscall.SIGTERM), new syscall_SignalᴠSignal(syscall.SIGALRM));
        signal.Notify(new channel<Δos.Signal>(1).AsSendOnly(), new syscall_SignalᴠSignal(syscall.SIGINT));
        var (perl, _) = exec.LookPath("perl");
        var evalᴛ1 = Δos.Environ();
        fmt.Println(syscall.Exec(perl, ignored, evalᴛ1));
        break;
    }}

}

internal static partial void execWhileWriting() {
    var (r, w, err) = Δos.Pipe();

    if (err != nil) {
        throw panic(err);
    }

    r.Close();
    var (stop, stopped) = (new channel<bool>(0), new channel<error>(0));

    var stopʗ1 = stop;
    var stoppedʗ1 = stopped;
    var wʗ1 = w;
    goǃ([GoFunc("execWhileWriting.func1")] () => {
        error errΔ1 = default;

        for (;;) {
            var stopᴛ1 = stopʗ1;
            switch (builtin.trySelect(ᐸꟷ(stopᴛ1, ꓸꓸꓸ))) {
            case 0 when stopᴛ1.ꟷᐳ(out _): {
                stoppedʗ1.ᐸꟷ(errΔ1);
                return;
            }
            default: {
                (_, errΔ1) = wʗ1.Write(slice<byte>("x"u8));
                break;
            }}
        }
    });

    foreach (var _ᴛ1 in range(3000)) {
        err = syscall.Exec("/no/such/program", ["program"], default);
    }

    stop.ᐸꟷ(true);
    fmt.Println("Exec beside writes to a closed pipe:", err, ᐸꟷ(stopped));
}

internal static void main() {
    if (len(Δos.Args) > 1) {
        again(Δos.Args[1..]);
        return;
    }

    child("plain");
    execWhileWriting();

    foreach (var (_, n) in range(slice<@string>(["QUIT", "TERM", "SYS", "USR2"]))) {
        started(n, "die", n);
    }

    foreach (var (_, n) in range(slice<@string>(["HUP", "INT", "QUIT", "TERM"]))) {
        started(n, "inherit", n);
    }

    started("QUIT HUP", "exec");
    started("QUIT HUP", "exec", "TERM");

    foreach (var (_, s) in range(slice<syscall.Signal>([syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGPIPE, syscall.SIGWINCH, syscall.SIGALRM]))) {
        signal.Ignore(new syscall_SignalᴠSignal(s));
        child("Ignore "u8 + s.String());
    }

    signal.Ignore(new syscall_SignalᴠSignal(syscall.SIGCHLD));
    fmt.Println(exec.Command("true").Run());
    signal.Notify(new channel<Δos.Signal>(1).AsSendOnly(), new syscall_SignalᴠSignal(syscall.SIGCHLD));
    fmt.Println(exec.Command("true").Run());

    foreach (var (_, s) in range(slice<syscall.Signal>([syscall.SIGALRM, syscall.SIGVTALRM, syscall.SIGXCPU, syscall.SIGXFSZ, syscall.SIGIO, syscall.SIGURG, syscall.SIGUSR1, syscall.SIGPROF]))) {
        send(s);
        var c = new channel<Δos.Signal>(1);
        signal.Notify(c.AsSendOnly(), new syscall_SignalᴠSignal(s));

        if (s == syscall.SIGPROF) {
            send(s);
            fmt.Println(len(c));
            continue;
        }

        syscall.Kill(Δos.Getpid(), s);
        receive("Notify", c);
    }

    var (p, err) = Δos.StartProcess("/bin/sh", ["sh", "-c", "cat || echo no input; echo x >&2 || echo no error output"], Ꮡ(new Δos.ProcAttr(Files: [default, Δos.Stdout, default])));

    if (err == nil) {
        (_, err) = p.Wait();
    }

    fmt.Println(err);
}

} // end main_package
