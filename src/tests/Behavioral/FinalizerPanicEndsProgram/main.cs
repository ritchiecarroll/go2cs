namespace go;

using bytes = bytes_package;
using errors = errors_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using runtime = runtime_package;
using strings = strings_package;
using time = time_package;
using @unsafe = unsafe_package;
using go.os;

partial class main_package {

partial struct inner {
    internal nint n;
    internal array<byte> buf = new(64);
}

partial struct obj {
    internal slice<nint> s;
    internal ж<inner> p;
}

internal static partial uintptr number(ж<obj> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    return (uintptr)o.p.Ꮡbuf;
}

internal static partial void register(@string how) {
    var o = Ꮡ(new obj(s: new slice<nint>(3), p: Ꮡ(new inner())));
    var howᴛ1 = how;
    switch (ᐧ) {
    case {} when howᴛ1 == "index"u8: {
        runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("register.func1")] (ж<obj> oΔ5) => {
            fmt.Println("finalizer");
            fmt.Println(oΔ5.s[len(how)]);
        });
        break;
    }
    case {} when howᴛ1 == "error"u8: {
        runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("register.func2")] nint (ж<obj> oΔ6) => { GoFrame ᒐ = default; try {
            defer(() => fmt.Println("deferred"), ref ᒐ);
            throw panic(errors.New("an error of mine"));
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } });
        break;
    }
    case {} when howᴛ1 == "cleanup"u8: {
        runtime.AddCleanup(o, [GoFunc("register.func3")] (nint n) => {
            throw panic(fmt.Sprint("cleanup ", n));
        }, 3);
        break;
    }
    case {} when howᴛ1 == "nil map"u8: {
        runtime.AddCleanup(o, [GoFunc("register.func4")] (map<nint, nint> m) => {
            m[1] = 1;
        }, (map<nint, nint>)(default));
        break;
    }
    case {} when howᴛ1 == "recovered"u8: {
        runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("register.func5")] (ж<obj> oΔ7) => { GoFrame ᒐ = default; try {
            defer([GoFunc("register.func5.1")] () => {
                fmt.Println("recovered", recover());
            }, ref ᒐ);
            throw panic("x");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        break;
    }
    case {} when howᴛ1 == "address"u8: {
        var first = number(o);
        runtime.SetFinalizer(o.OrTypedNil(), [GoFunc("register.func6")] (ж<obj> oΔ8) => {
            var n = number(oΔ8);
            (@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(oΔ8.p.Ꮡbuf), 5))).Value = 7;
            fmt.Println("address", n == first, n == number(oΔ8), oΔ8.p.buf[5]);
        });
        break;
    }}

}

internal static void child(@string how) {
    register(how);
    for (nint i = 0; i < 20; i++) {
        runtime.GC();
        time.Sleep(5 * time.Millisecond);
    }
    fmt.Println("main ends");
}

internal static void main() {
    if (len(Δos.Args) > 1) {
        child(Δos.Args[1]);
        return;
    }
    var (self, err) = Δos.Executable();
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    foreach (var (_, how) in range(slice<@string>(["index", "error", "cleanup", "nil map", "recovered", "address"]))) {
        ref var @out = ref heap(new bytes.Buffer(), out var Ꮡout);
        ref var report = ref heap(new bytes.Buffer(), out var Ꮡreport);
        var cmd = exec.Command(self, how);
        (cmd.Stdout, cmd.Stderr) = (new bytes_BufferжWriter(Ꮡout), new bytes_BufferжWriter(Ꮡreport));
        var errΔ1 = cmd.Run();
        var (line, _, _) = strings.Cut(Ꮡreport.String(), "\n");
        fmt.Printf("%s: %v\n%s%s\n"u8, how, errΔ1, Ꮡout.String(), line);
    }
}

} // end main_package
