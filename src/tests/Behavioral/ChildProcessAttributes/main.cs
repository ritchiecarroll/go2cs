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
    fmt.Printf("%s: %v %v\n"u8, name, err, errors.Is(err, errors.ErrUnsupported));
    foreach (var (_, l) in range(strings.Split(strings.TrimSpace(Ꮡout.String()), "\n"))) {
        fmt.Println("  ", l);
    }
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
    ref var n = ref heap(new int32(), out var Ꮡn);
    ref var zero = ref heap(new int32(), out var Ꮡzero);
    ioctl(m.Fd(), syscall.TIOCSPTLCK, @unsafe.Pointer.FromPinnedBox(Ꮡzero));
    ioctl(m.Fd(), syscall.TIOCGPTN, @unsafe.Pointer.FromPinnedBox(Ꮡn));
    (var s, err) = Δos.OpenFile(fmt.Sprintf("/dev/pts/%d"u8, n), (nint)(Δos.O_RDWR | (nint)syscall.O_NOCTTY), 0);
    if (err != nil) {
        throw panic(err);
    }
    return (m, s);
}

internal static @string readTo(ж<Δos.File> f, @string end) {
    slice<byte> text = default;
    var b = new slice<byte>(100);
    while (!strings.HasSuffix((@string)text, end)) {
        var (n, err) = f.Read(b);
        text = appendꓸꓸꓸ(text, b.slice(0, n));
        if (err != nil) {
            return fmt.Sprint((@string)text, err);
        }
    }
    return (@string)text;
}

internal static void init() { runtime.LockOSThread(); }

internal static readonly @string ids = "id -u; id -g; id -G"u8;
internal static readonly @string caps = "grep -E 'Cap(Prm|Amb)' /proc/self/status"u8;

internal static partial void main() {
    signal.Notify(new channel<Δos.Signal>(1).AsSendOnly(), Δos.Interrupt);

    var (m, s) = pty();
    var sʗ1 = s;
    var tty = [GoFunc("main.func1")] (ж<exec.Cmd> cΔ1) => {
        cΔ1.Stdin = new os_FileжReader(sʗ1);
    };
    @string who = @"test ""$(cut -d' ' -f6 /proc/$$/stat)"" = $$ && echo leader; if (: < /dev/tty) 2>/dev/null; then echo has terminal; else echo no terminal; fi";
    run("setsid", Ꮡ(new syscall.SysProcAttr(Setsid: true)), who, tty);
    run("setctty", Ꮡ(new syscall.SysProcAttr(Setsid: true, Setctty: true)), who, tty);
    run("setctty of a pipe", Ꮡ(new syscall.SysProcAttr(Setsid: true, Setctty: true, Ctty: 1)), who, tty);
    run("setctty without setsid", Ꮡ(new syscall.SysProcAttr(Setctty: true)), who, tty);
    run("noctty", Ꮡ(new syscall.SysProcAttr(Noctty: true)), who);

    var c = exec.Command("/bin/sh", "-c", "trap 'echo interrupted; exit 7' INT; echo ready; while :; do sleep 0.05; done");
    (c.Stdin, c.Stdout, c.Stderr) = (new os_FileжReader(s), new Δos.FileжWriter(s), new Δos.FileжWriter(s));
    c.SysProcAttr = Ꮡ(new syscall.SysProcAttr(Setsid: true, Setctty: true));
    fmt.Println("start", c.Start());
    fmt.Printf("%q\n"u8, readTo(m, "ready\r\n"));
    m.Write([3]);
    fmt.Println("wait", c.Wait());
    fmt.Printf("%q\n"u8, readTo(m, "interrupted\r\n"));

    run("credential", Ꮡ(new syscall.SysProcAttr(Credential: Ꮡ(new syscall.Credential(Uid: 65534, Gid: 65534)))), ids + "; " + caps);
    run("groups", Ꮡ(new syscall.SysProcAttr(Credential: Ꮡ(new syscall.Credential(Uid: 65534, Gid: 65534, Groups: [7, 65534, 9])))), ids);
    run("no setgroups", Ꮡ(new syscall.SysProcAttr(Credential: Ꮡ(new syscall.Credential(Uid: 1, Gid: 1, NoSetGroups: true)))), "id -u; id -g");
    run("ambient", Ꮡ(new syscall.SysProcAttr(Credential: Ꮡ(new syscall.Credential(Uid: 65534, Gid: 65534)), AmbientCaps: [10, 38])), caps);
    run("bad capability", Ꮡ(new syscall.SysProcAttr(AmbientCaps: [63])), caps);
    run("chroot", Ꮡ(new syscall.SysProcAttr(Chroot: "/usr")), "echo", [GoFunc("main.func2")] (ж<exec.Cmd> cΔ2) => {
        cΔ2.Path = "/bin/ls";
        cΔ2.Args = ["ls", "-d", "/sbin", "/lib", "/usr"];
    });
    run("chroot nowhere", Ꮡ(new syscall.SysProcAttr(Chroot: "/nowhere")), "pwd");
    run("dir", Ꮡ(new syscall.SysProcAttr(Setsid: true, Pdeathsig: syscall.SIGTERM)), "pwd; pwd -P", [GoFunc("main.func3")] (ж<exec.Cmd> cΔ3) => {
        cΔ3.Dir = "/usr/bin";
    });
    run("no such dir", Ꮡ(new syscall.SysProcAttr(Pdeathsig: syscall.SIGTERM)), "pwd", [GoFunc("main.func4")] (ж<exec.Cmd> cΔ4) => {
        cΔ4.Dir = "/nowhere";
    });
    run("no such program", Ꮡ(new syscall.SysProcAttr(Pdeathsig: syscall.SIGTERM)), "", [GoFunc("main.func5")] (ж<exec.Cmd> cΔ5) => {
        cΔ5.Path = "/nowhere";
    });
    run("exit code", Ꮡ(new syscall.SysProcAttr(Pdeathsig: syscall.SIGTERM)), "exit 9");
    run("death signal", Ꮡ(new syscall.SysProcAttr(Pdeathsig: syscall.SIGUSR1)), "exec setpriv -d");
    run("signals", Ꮡ(new syscall.SysProcAttr(Pdeathsig: syscall.SIGTERM)), "grep -E 'Sig(Blk|Cgt)' /proc/self/status");
    run("uts", Ꮡ(new syscall.SysProcAttr(Cloneflags: syscall.CLONE_NEWUTS)), "hostname inside; hostname");
    run("unshare", Ꮡ(new syscall.SysProcAttr(Unshareflags: (uintptr)((uintptr)syscall.CLONE_NEWUTS | (uintptr)syscall.CLONE_NEWNS))), "hostname inside; hostname; grep -c shared: /proc/self/mountinfo");
    run("pid", Ꮡ(new syscall.SysProcAttr(Cloneflags: syscall.CLONE_NEWPID)), "echo $$");
    run("pid and death signal", Ꮡ(new syscall.SysProcAttr(Cloneflags: syscall.CLONE_NEWPID, Pdeathsig: syscall.SIGTERM)), "echo $$");
    var maps = slice<syscall.SysProcIDMap>([new(ContainerID: 5, HostID: Δos.Getuid(), Size: 1)]);
    var gmaps = slice<syscall.SysProcIDMap>([new(ContainerID: 6, HostID: Δos.Getgid(), Size: 1)]);
    run("user", Ꮡ(new syscall.SysProcAttr(Cloneflags: syscall.CLONE_NEWUSER, UidMappings: maps, GidMappings: gmaps)), "id -u; id -g; cat /proc/self/uid_map /proc/self/gid_map /proc/self/setgroups");
    run("user, setgroups", Ꮡ(new syscall.SysProcAttr(Cloneflags: syscall.CLONE_NEWUSER, UidMappings: maps, GidMappings: gmaps, GidMappingsEnableSetgroups: true)), "id -u; id -g; cat /proc/self/setgroups");
    run("unshare user", Ꮡ(new syscall.SysProcAttr(Unshareflags: syscall.CLONE_NEWUSER, UidMappings: maps, GidMappings: gmaps)), "id -u; id -g; cat /proc/self/uid_map /proc/self/gid_map /proc/self/setgroups");
    run("user, two IDs", Ꮡ(new syscall.SysProcAttr(Cloneflags: syscall.CLONE_NEWUSER, UidMappings: [new(ContainerID: 0, HostID: 0, Size: 2), new(ContainerID: 1, HostID: 5, Size: 2)])), "id -u");
    run("foreground", Ꮡ(new syscall.SysProcAttr(Foreground: true, Ctty: (nint)s.Fd(), Pdeathsig: syscall.SIGTERM)), "echo");
    ref var pidfd = ref heap(new nint(), out var Ꮡpidfd);
    run("pidfd", Ꮡ(new syscall.SysProcAttr(PidFD: Ꮡpidfd, Pdeathsig: syscall.SIGTERM)), "echo");
    fmt.Println(pidfd > 2);

    var (r, w, _) = Δos.Pipe();
    var b = new slice<byte>(100);
    foreach (var (_, vᴛ1) in range(slice<syscall.Signal>([0, syscall.SIGTERM]))) {
        ref var sig = ref heap(new syscall.Signal(), out var Ꮡsig);
        sig = vᴛ1;

        var (p, err) = Δos.StartProcess("/bin/sh", ["sh", "-c", "exec >&4; for f in 0 1 2 3 4 5 6 7 8 9; do [ -e /proc/$$/fd/$f ] && printf \"$f \"; done; echo; echo in: $(cat <&0 2>&1 | head -c 9 | wc -c)"], Ꮡ(new Δos.ProcAttr(
            Files: [default, default, Δos.Stderr, r, w, s],
            Sys: Ꮡ(new syscall.SysProcAttr(Pdeathsig: sig)))));
        if (err != nil) {
            fmt.Println(err);
            continue;
        }
        (var st, err) = p.Wait();
        var (n, _) = r.Read(b);
        fmt.Printf("files %v %v %q\n"u8, st.OrTypedNil(), err, b.slice(0, n));
    }

    var started = new channel<ж<exec.Cmd>>(0);
    var startedʗ1 = started;
    goǃ([GoFunc("main.func6")] () => {
        runtime.LockOSThread();
        var cΔ6 = exec.Command("/bin/sleep", "20");
        cΔ6.SysProcAttr = Ꮡ(new syscall.SysProcAttr(Pdeathsig: syscall.SIGTERM));
        var err = cΔ6.Start(); if (err != nil) {
            fmt.Println(err);
        }
        startedʗ1.ᐸꟷ(cΔ6);
    });
    fmt.Println("thread ended:", (ᐸꟷ(started)).Wait());
}

} // end main_package
