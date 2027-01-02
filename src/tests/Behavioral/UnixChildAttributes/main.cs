namespace go;

using bytes = bytes_package;
using errors = errors_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using signal = go.os.signal_package;
using runtime = runtime_package;
using strings = strings_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;
using fs = io.fs_package;
using go.os;

partial class main_package {

internal static partial void run(@string name, ж<syscall.SysProcAttr> attr, @string script, params variadic<Action<ж<exec.Cmd>>> changeʗp) {
    var change = changeʗp.sslice();

    var cmd = exec.Command("/bin/sh", "-c", script);
    cmd.SysProcAttr = attr;
    ref var @out = ref heap(new bytes.Buffer(), out var Ꮡout);
    (cmd.Stdout, cmd.Stderr) = (new bytes_BufferжWriter(Ꮡout), new bytes_BufferжWriter(Ꮡout));
    foreach (var (_, f) in range(change)) {
        f(cmd);
    }
    var err = cmd.Run();
    fmt.Printf("%s: %v %v %q\n"u8, name, err, errors.Is(err, errors.ErrUnsupported), Ꮡout.String());
}

internal static void onTerminal(@string name, ж<syscall.SysProcAttr> attr, @string script) {
    var (m, s) = pty();
    var sʗ1 = s;
    run(name, attr, script, [GoFunc("onTerminal.func1")] (ж<exec.Cmd> c) => {
        c.Stdin = new os_FileжReader(sʗ1);
    });
    s.Close();
    m.Close();
}

internal static void ioctl(uintptr fd, uintptr req, @unsafe.Pointer p) {
    var ᴋ0 = p;
        var (_, _, e) = syscall.Syscall(syscall.SYS_IOCTL, fd, req, (uintptr)ᴋ0);
    System.GC.KeepAlive(ᴋ0); if (e != 0) {
        throw panic(e);
    }
}

internal static (ж<Δos.File>, ж<Δos.File>) pty() {
    var (m, err) = Δos.OpenFile("/dev/ptmx", (nint)(Δos.O_RDWR | (nint)syscall.O_NOCTTY), 0);
    if (err != nil) {
        throw panic(err);
    }
    @string name = default;
    if (runtime.GOOS == "linux"u8) {
        ref var n = ref heap(new int32(), out var Ꮡn);
        ref var zero = ref heap(new int32(), out var Ꮡzero);
        ioctl(m.Fd(), 0x40045431, @unsafe.Pointer.FromPinnedBox(Ꮡzero));
        ioctl(m.Fd(), 0x80045430U, @unsafe.Pointer.FromPinnedBox(Ꮡn));
        name = fmt.Sprintf("/dev/pts/%d"u8, n);
    } else {
        ref var b = ref heap(new array<byte>(128), out var Ꮡb);
        ioctl(m.Fd(), 0x20007454, nil);
        ioctl(m.Fd(), 0x20007452, nil);
        ioctl(m.Fd(), 0x40807453, @unsafe.Pointer.FromPinnedBox(Ꮡb.at<byte>(0)));
        var evalᴛ1 = b[..];
        var evalᴛ2 = bytes.IndexByte(evalᴛ1, 0);
        name = (@string)(b.slice(0, evalᴛ2));
    }
    (var s, err) = Δos.OpenFile(name, (nint)(Δos.O_RDWR | (nint)syscall.O_NOCTTY), 0);
    if (err != nil) {
        throw panic(err);
    }
    return (m, s);
}

internal static partial void main() {
    signal.Notify(new channel<Δos.Signal>(1).AsSendOnly(), Δos.Interrupt);

    @string who = @"test $(ps -o pgid= -p $$) = $$ && echo leader; if (: < /dev/tty) 2>/dev/null; then echo has terminal; else echo no terminal; fi";
    onTerminal("setsid", Ꮡ(new syscall.SysProcAttr(Setsid: true)), who);
    onTerminal("setctty", Ꮡ(new syscall.SysProcAttr(Setsid: true, Setctty: true)), who);
    onTerminal("setctty of a pipe", Ꮡ(new syscall.SysProcAttr(Setsid: true, Setctty: true, Ctty: 1)), who);
    onTerminal("setctty without setsid", Ꮡ(new syscall.SysProcAttr(Setctty: true)), who);
    onTerminal("setctty and foreground", Ꮡ(new syscall.SysProcAttr(Setctty: true, Foreground: true)), who);
    onTerminal("setctty of no file", Ꮡ(new syscall.SysProcAttr(Setctty: true, Ctty: 9)), who);
    run("noctty", Ꮡ(new syscall.SysProcAttr(Noctty: true)), who);

    var (m, s) = pty();
    var b = new slice<byte>(100);
    var bʗ1 = b;
    var mʗ1 = m;
    [GoFunc("main.func1")] @string readTo(@string end) {
        slice<byte> text = default;
        while (!strings.Contains((@string)text, end)) {
            var (n, errΔ1) = mʗ1.Read(bʗ1);
            text = appendꓸꓸꓸ(text, bʗ1.slice(0, n));
            if (errΔ1 != nil) {
                return fmt.Sprintf("%s (%v)"u8, text, errΔ1);
            }
        }
        return (@string)text;
    }
    var c = exec.Command("/bin/sh", "-c", "trap 'echo interrupted; exit 7' INT; echo ready; while :; do sleep 0.05; done");
    (c.Stdin, c.Stdout, c.Stderr) = (new os_FileжReader(s), new Δos.FileжWriter(s), new Δos.FileжWriter(s));
    c.SysProcAttr = Ꮡ(new syscall.SysProcAttr(Setsid: true, Setctty: true));
    fmt.Println("start", c.Start());
    fmt.Printf("%q\n"u8, readTo("ready\r\n"));
    m.Write([3]);
    fmt.Printf("%q\n"u8, readTo("interrupted\r\n"));
    fmt.Println("wait", c.Wait());

    var me = Ꮡ(new syscall.Credential(Uid: (uint32)Δos.Getuid(), Gid: (uint32)Δos.Getgid(), NoSetGroups: true));
    @string same = fmt.Sprintf("test $(id -u) = %d && test $(id -g) = %d && echo same"u8, me.Uid, me.Gid);
    run("the same user", Ꮡ(new syscall.SysProcAttr(Credential: me)), same);
    run("another user", Ꮡ(new syscall.SysProcAttr(Credential: Ꮡ(new syscall.Credential(Uid: 1, Gid: 1, NoSetGroups: true)))), "id -u; id -g");
    run("groups", Ꮡ(new syscall.SysProcAttr(Credential: Ꮡ(new syscall.Credential(Uid: 1, Gid: 1, Groups: [7, 1, 9])))), "id -u; id -g");
    run("chroot", Ꮡ(new syscall.SysProcAttr(Chroot: "/usr")), "", [GoFunc("main.func2")] (ж<exec.Cmd> cΔ1) => {
        cΔ1.Path = "/bin/pwd";
        cΔ1.Args = ["pwd"];
        cΔ1.Dir = "/bin";
    });
    run("chroot nowhere", Ꮡ(new syscall.SysProcAttr(Chroot: "/nowhere")), "pwd");
    run("chroot with a NUL", Ꮡ(new syscall.SysProcAttr(Chroot: "/\x00x")), "pwd");
    run("dir", Ꮡ(new syscall.SysProcAttr(Credential: me)), "pwd; "u8 + same, [GoFunc("main.func3")] (ж<exec.Cmd> cΔ2) => {
        cΔ2.Dir = "/usr/bin";
    });
    run("no such dir", Ꮡ(new syscall.SysProcAttr(Credential: me)), "pwd", [GoFunc("main.func4")] (ж<exec.Cmd> cΔ3) => {
        cΔ3.Dir = "/nowhere";
    });
    run("no such program", Ꮡ(new syscall.SysProcAttr(Credential: me)), "", [GoFunc("main.func5")] (ж<exec.Cmd> cΔ4) => {
        cΔ4.Path = "/nowhere";
    });
    run("exit code", Ꮡ(new syscall.SysProcAttr(Credential: me)), "exit 9");
    run("process group", Ꮡ(new syscall.SysProcAttr(Credential: me, Setpgid: true)), "test $(ps -o pgid= -p $$) = $$ && echo leader");
    run("foreground of a pipe", Ꮡ(new syscall.SysProcAttr(Credential: me, Foreground: true, Ctty: 1)), who);

    var (r, w, _) = Δos.Pipe();
    var (@null, _) = Δos.Open(Δos.DevNull);
    var (p, err) = Δos.StartProcess("/bin/sh", ["sh", "-c", "exec >&4; echo x >&2 || echo no error output; cat || echo no input; echo done"], Ꮡ(new Δos.ProcAttr(
        Files: [default, w, default, r, w, @null],
        Sys: Ꮡ(new syscall.SysProcAttr(Credential: me)))));
    if (err != nil) {
        fmt.Println(err);
    } else {
        var (st, errΔ2) = p.Wait();
        w.Close();
        var @out = new slice<byte>(0, 100);
        while (errΔ2 == nil) {
            nint n = default;
            (n, errΔ2) = r.Read(b);
            @out = appendꓸꓸꓸ(@out, b.slice(0, n));
        }
        fmt.Printf("files %v %q\n"u8, st.OrTypedNil(), @out);
    }

    runtime.LockOSThread();
    var t = exec.Command("/bin/sh", "-c", "exit 3");
    t.SysProcAttr = Ꮡ(new syscall.SysProcAttr(Ptrace: true));
    fmt.Println("traced", t.Start());
    if (t.Process != nil) {
        ref var ws = ref heap(new syscall.WaitStatus(), out var Ꮡws);
        var (pid, errΔ3) = syscall.Wait4(t.Process.Pid, Ꮡws, syscall.WUNTRACED, nil);
        fmt.Println(pid == t.Process.Pid, errΔ3, ws.Stopped(), ws.StopSignal());
        fmt.Println(syscall.PtraceDetach(t.Process.Pid));
        (pid, errΔ3) = syscall.Wait4(t.Process.Pid, Ꮡws, 0, nil);
        fmt.Println(pid == t.Process.Pid, errΔ3, ws.Exited(), ws.ExitStatus());
    }

    fmt.Println(strings.Repeat("-", 3), "the end");
}

} // end main_package
