namespace go;

using fmt = fmt_package;
using hook = WindowsCallbackInInit.hook_package;
using WindowsCallbackInInit;

partial class main_package {

internal static nint early = hook.Count("main's variable");

internal static void init() {
    hook.Count("main's init");
}

internal static void main() {
    fmt.Println(hook.Order);
    var evalᴛ1 = hook.Make();
    fmt.Println("same callback:", hook.Made == evalᴛ1);
    fmt.Println("calls:", hook.Call(), "early:", early);
}

} // end main_package
