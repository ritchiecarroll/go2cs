namespace go;

using fmt = fmt_package;
using os = os_package;
using syscall = syscall_package;

partial class main_package {

internal static void main() {
    fmt.Println("load");
    var (h, err) = syscall.LoadLibrary("kernel32.dll");
    fmt.Println("loaded", h != 0, err);
    @string name = "GetVersion";
    if (len(os.Args) > 1) {
        name = os.Args[1];
    }
    fmt.Println("get", name);
    (var proc, err) = syscall.GetProcAddress(h, name);
    fmt.Println("got", proc != 0, err);
    fmt.Println("call");
    var (r, _, _) = syscall.SyscallN(proc, 0, 0, 0);
    fmt.Println("called", r != 0);
    fmt.Println("free", syscall.FreeLibrary(h));
}

} // end main_package
