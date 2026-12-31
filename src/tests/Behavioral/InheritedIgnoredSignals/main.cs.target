namespace go;

using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using signal = go.os.signal_package;
using runtime = runtime_package;
using strconv = strconv_package;
using syscall = syscall_package;
using time = time_package;
using go.os;

partial class main_package {

partial struct probe {
    internal @string name;
    internal nint number;
    internal @string mode;
}

internal static void main() {
    if (len(Δos.Args) > 1) {
        child(Δos.Args[1], Δos.Args[2]);
        return;
    }

    if (runtime.GOOS != "linux"u8 && runtime.GOOS != "darwin"u8) {
        fmt.Println("skipped: this system has no inherited ignored signals to read");
        return;
    }

    var (exe, err) = Δos.Executable();
    if (err != nil) {
        fmt.Println("os.Executable:", err);
        return;
    }

    foreach (var (_, p) in range(slice<probe>([
        new("HUP", 1, "send"),
        new("INT", 2, "send"),
        new("QUIT", 3, "send"),
        new("QUIT", 3, "notify"),
        new("TERM", 15, "send"),
        new("TERM", 15, "notify"),
        new("WINCH", 28, "send"),
        new("INT", 2, "notify")
    ]))) {
        @string script = "trap '' "u8 + p.name + @"; exec ""$0"" ""$@"""u8;
        var (@out, errΔ1) = exec.Command("sh", "-c", script, exe, strconv.Itoa(p.number), p.mode).Output();
        fmt.Printf("%s %s: %sexit: %v\n"u8, p.name, p.mode, @out, errΔ1);
    }
}

internal static void child(@string number, @string mode) {
    var (n, err) = strconv.Atoi(number);
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    syscall.Signal sig = (syscall.Signal)n;
    fmt.Println("ignored:", signal.Ignored(new syscall_SignalᴠSignal(sig)));

    (var self, err) = Δos.FindProcess(Δos.Getpid());
    if (err != nil) {
        fmt.Println(err);
        return;
    }

    if (mode == "notify"u8) {
        var c = new channel<Δos.Signal>(1);
        signal.Notify(c.AsSendOnly(), new syscall_SignalᴠSignal(sig));
        self.Signal(new syscall_SignalᴠSignal(sig));
        var cᴛ1 = c;
        var selᴛ2 = time.After((time.Duration)(5000000000L));
        switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
        case 0 when cᴛ1.ꟷᐳ(out var got): {
            fmt.Println("received:", got);
            break;
        }
        case 1 when selᴛ2.ꟷᐳ(out _): {
            fmt.Println("nothing received");
            break;
        }}
        signal.Stop(c.AsSendOnly());
        fmt.Println("ignored after stop:", signal.Ignored(new syscall_SignalᴠSignal(sig)));
    }

    self.Signal(new syscall_SignalᴠSignal(sig));
    time.Sleep(time.Second);
    fmt.Println("survived");
}

} // end main_package
