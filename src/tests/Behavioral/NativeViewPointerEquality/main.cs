namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static void main() { GoFrame ᒐ = default; try {
    var (b, err) = syscall.Mmap(-1, 0, 4096, (nint)((nint)syscall.PROT_READ | (nint)syscall.PROT_WRITE), (nint)((nint)syscall.MAP_ANON | (nint)syscall.MAP_PRIVATE));

    if (err != nil) {
        fmt.Println("mmap:", err);
        return;
    }

    defer(syscall.Munmap, b, ref ᒐ);

    var p = array<byte>.AliasPointer(Ꮡ(b, 0), 8);

    var q = Ꮡ(b, 4);
    var r = p.at<byte>(4);
    fmt.Println("stored slice element == array element:", q == p.at<byte>(4), r == q);
    fmt.Println("different elements                    :", q == p.at<byte>(3), p.at<byte>(5) == q);

    var rebuilt = Ꮡ(b, 4);
    fmt.Println("unsafe.Pointer round trip             :", rebuilt == p.at<byte>(4), r == rebuilt);

    var viaUintptr = @unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 4));
    fmt.Println("uintptr arithmetic                    :", viaUintptr == r, q == viaUintptr);

    var seen = new map<ж<byte>, @string>{[q] = "slice element"};
    fmt.Println("map keyed by one finds the other      :", seen[r]);

    var m = new slice<byte>(8);
    fmt.Println("managed element vs native element     :", Ꮡ(m, 4) == r, q == Ꮡ(m, 4));

    r.Value = 42;
    fmt.Println("one storage                           :", q.Value, b[4], rebuilt.Value);
    answered();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static slice<byte> shared;

internal static void answered() {
    shared = new slice<byte>(256);
    var buf = shared;
    copy(buf[128..], "in the buffer"u8);
    var word = (uint64)(uintptr)Ꮡ(buf, 128);
    array<nint> p = new(2);
    syscall.Pipe(p[..]);
    var (poll, _) = syscall.EpollCreate1(0);
    ref var ev = ref heap<syscall.EpollEvent>(new syscall.EpollEvent(Events: syscall.EPOLLIN, Fd: (int32)(uint32)word, Pad: (int32)(uint32)(word >> 32)), out var Ꮡev);
    fmt.Println("epoll", syscall.EpollCtl(poll, syscall.EPOLL_CTL_ADD, p[0], Ꮡev));
    syscall.Write(p[1], slice<byte>("x"u8));
    var ᴋ0 = Ꮡ(buf, 0);
        var (n, _, _) = syscall.Syscall6(syscall.SYS_EPOLL_PWAIT, (uintptr)poll, (uintptr)ᴋ0, 2, 0, 0, 0);
    System.GC.KeepAlive(ᴋ0);
    runtime.GC();
    var got = Ꮡ(buf, 0).Reinterpret<byte, syscall.EpollEvent>();
    var name = @unsafe.Pointer.To<byte>((@unsafe.Pointer)((uintptr)((uintptr)(uint32)got.Fd | (uintptr)(uint32)got.Pad << 32)));
    fmt.Println("epoll", n, (@string)@unsafe.Slice(name, 13), name == Ꮡ(buf, 128));
    syscall.Close(poll);
    syscall.Close(p[0]);
    syscall.Close(p[1]);
}

} // end main_package
