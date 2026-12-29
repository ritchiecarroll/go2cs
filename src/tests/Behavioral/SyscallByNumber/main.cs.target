namespace go;

using fmt = fmt_package;
using os = os_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static void main() {
    var (pid, _, errno) = syscall.Syscall(syscall.SYS_GETPID, 0, 0, 0);
    fmt.Println((nint)pid == os.Getpid(), errno);
    (pid, _, errno) = syscall.RawSyscall(syscall.SYS_GETPID, 0, 0, 0);
    fmt.Println((nint)pid == os.Getpid(), errno);
    ref var ws = ref heap(new array<uint16>(4), out var Ꮡws);
    var ᴋ0 = Ꮡws;
        (_, _, errno) = syscall.Syscall(syscall.SYS_IOCTL, 999, syscall.TIOCGWINSZ, (uintptr)ᴋ0);
    System.GC.KeepAlive(ᴋ0);
    fmt.Println(errno);
    var b = slice<byte>("written\n"u8);
    var ᴋ1 = Ꮡ(b, 0);
        (var n, _, errno) = syscall.Syscall6(syscall.SYS_WRITE, 1, (uintptr)ᴋ1, (uintptr)len(b), 0, 0, 0);
    System.GC.KeepAlive(ᴋ1);
    fmt.Println(n, errno);
}

} // end main_package
