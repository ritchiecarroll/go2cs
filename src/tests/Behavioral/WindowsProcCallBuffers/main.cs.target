namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static slice<slice<byte>> churn;

internal static void garbage() {
    for (nint i = 0; i < 1000; i++) {
        churn = append(churn, new slice<byte>(40 + i % 50));
    }

    churn = default;
}

internal static void send(syscall.Handle pipe, @string text) {
    for (nint i = 0; i < 3; i++) {
        garbage();
        runtime.GC();
    }

    ref var done = ref heap(new uint32(), out var Ꮡdone);

    var err = syscall.WriteFile(pipe, slice<byte>(text), Ꮡdone, nil); if (err != nil) {
        fmt.Println("WriteFile:", err);
    }
}

internal static partial void main() {
    ref var pipe = ref heap(new array<syscall.Handle>(2), out var Ꮡpipe);

    var err = syscall.Pipe(pipe[..]); if (err != nil) {
        fmt.Println("Pipe:", err);
        return;
    }

    var kernel32 = syscall.NewLazyDLL("kernel32.dll");
    var lazy = kernel32.NewProc("ReadFile");
    const nint rounds = 20;
    nint whole = 0;

    for (nint i = 0; i < rounds; i++) {
        @string text = fmt.Sprintf("message %02d"u8, i);
        garbage();
        var buf = new slice<byte>(64);
        var count = new slice<uint32>(1);
        goǃ(send, pipe[1], text);
        var ᴋ0 = false ? Ꮡ(buf, 0) : default;
        var ᴋ1 = false ? Ꮡ(count, 0) : default;
        var (ok, _, _) = lazy.Call((uintptr)pipe[0], (uintptr)(ᴋ0 = Ꮡ(buf, 0)), (uintptr)len(buf),
            (uintptr)(ᴋ1 = Ꮡ(count, 0)), 0);
        System.GC.KeepAlive(ᴋ0);
        System.GC.KeepAlive(ᴋ1);

        if (ok != 0 && ((sstring)(buf.slice(0, (nint)(count[0])))) == text) {
            whole++;
        }
    }

    fmt.Println("LazyProc.Call:", whole, "of", (nint)(rounds));

    var dll = syscall.MustLoadDLL("kernel32.dll");
    var proc = dll.MustFindProc("ReadFile");
    whole = 0;

    for (nint i = 0; i < rounds; i++) {
        @string text = fmt.Sprintf("message %02d"u8, i);
        garbage();
        var buf = new slice<byte>(64);
        ref var count = ref heap(new uint32(), out var Ꮡcount);
        goǃ(send, pipe[1], text);

        var ᴋ2 = false ? Ꮡ(buf, 0) : default;
        var ᴋ3 = false ? Ꮡcount : default;
        var (ok, _, _) = proc.Call((uintptr)pipe[0], (uintptr)(ᴋ2 = Ꮡ(buf, 0)), (uintptr)len(buf),
            (uintptr)(ᴋ3 = Ꮡcount), 0);
        System.GC.KeepAlive(ᴋ2);
        System.GC.KeepAlive(ᴋ3); if (ok != 0 && ((sstring)(buf.slice(0, (nint)(count)))) == text) {
            whole++;
        }
    }

    fmt.Println("Proc.Call:", whole, "of", (nint)(rounds));
}

} // end main_package
