namespace go.WindowsCallbackInInit;

using syscall = syscall_package;

partial class hook_package {

public static readonly ж<slice<@string>> ᏑOrder = new StaticBox<slice<@string>>(default(slice<@string>));
public static ref slice<@string> Order => ref ((StaticBox<slice<@string>>)ᏑOrder).ValueSlot;

public static readonly ж<uintptr> ᏑMade = new StaticBox<uintptr>(default(uintptr));
public static ref uintptr Made => ref ((StaticBox<uintptr>)ᏑMade).ValueSlot;

internal static ж<syscall.LazyProc> enumerate = syscall.NewLazyDLL("kernel32.dll").NewProc("EnumSystemLocalesW");

internal static nint calls;

internal static void init() {
    Count("hook's init");
    Made = Make();
}

public static uintptr Make() {
    return syscall.NewCallback(seen);
}

internal static uintptr seen(uintptr name) {
    if (name != 0) {
        calls++;
    }

    return 0;
}

public static nint Call() {
    enumerate.Call(Made, 1);
    return calls;
}

public static nint Count(@string name) {
    Order = append(Order, name);
    return len(Order);
}

} // end hook_package
