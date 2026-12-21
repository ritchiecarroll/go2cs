namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial interface Greeter {
    @string Hello();
}

partial struct MyString /*@string*/;

public static @string Hello(this MyString ms) { return "str:"u8 + ((@string)ms); }

partial struct code /*num:nint*/;

internal static @string Hello(this code c) { return fmt.Sprint("code:", (nint)c); }

partial struct node {
    internal nint n;
}

internal static @string Hello(this ref node p) { return fmt.Sprint("node:", p.n); }

internal static readonly ж<Greeter> Ꮡslot = new StaticBox<Greeter>(default(Greeter));
internal static ref Greeter slot => ref ((StaticBox<Greeter>)Ꮡslot).ValueSlot;

internal static ж<Greeter> slotPtr() { return Ꮡslot; }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string unsafeˢ = "unsafe"u8;
private static readonly @string parenˢ = "paren"u8;
private static readonly @string callˢ = "call"u8;
private static readonly @string ifaceˢ = "iface"u8;
private static readonly @string anyˢ = "any"u8;

internal static partial void main() {
    ref var g = ref heap<Greeter>(out var Ꮡg);

    @unsafe.Pointer ptr = @unsafe.Pointer.FromPinnedBox(Ꮡg);
    (@unsafe.Pointer.To<Greeter>(ptr)).ValueSlot = ((MyString)(@string)unsafeˢ);
    fmt.Println(g.Hello());

    (@unsafe.Pointer.To<Greeter>(ptr)).ValueSlot = ((code)3);
    fmt.Println(g.Hello());

    (@unsafe.Pointer.To<Greeter>(ptr)).ValueSlot = new nodeжGreeter(Ꮡ(new node(7)));
    fmt.Println(g.Hello());

    var p = Ꮡg;
    (p).ValueSlot = ((MyString)(@string)parenˢ);
    fmt.Println(g.Hello());

    slotPtr().ValueSlot = ((MyString)(@string)callˢ);
    fmt.Println(slot.Hello());

    Greeter other = ((MyString)(@string)ifaceˢ);
    (p).ValueSlot = other;
    fmt.Println(g.Hello());

    ref var a = ref heap<any>(out var Ꮡa);
    (Ꮡa).ValueSlot = (MyString)(@string)anyˢ;
    fmt.Println(a._<Greeter>().Hello());
}

} // end main_package
