namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Node {
    internal nint val;
    internal ж<Node> next;
}

public static @string String(this ж<Node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    if (Ꮡn == nil) {
        return "nil";
    }

    return fmt.Sprint(n.val);
}

internal static void advance(ref ж<Node> pp) {
    pp = (pp).next;
}

internal static nint walk(ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    nint sum = 0;

    while (n != nil) {
        sum += n.val;
        advance(ref n);
    }

    return sum;
}

internal static @string rebindInBody(ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    var p = Ꮡn;
    p.ValueSlot = Ꮡ(new Node(val: 30));
    return n.String();
}

internal static @string rebindInClosure(ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    [GoFunc("rebindInClosure.func1")] void f() {
        var p = Ꮡn;
        p.ValueSlot = Ꮡ(new Node(val: 50));
    }
    f();
    return n.String();
}

internal static (@string, @string) readAfterRebind(ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    [GoFunc("readAfterRebind.func1")] @string read() => Ꮡn.ValueSlot.String();
    var p = Ꮡn;
    p.ValueSlot = Ꮡ(new Node(val: 40));
    return (n.String(), read());
}

internal static @string /*out*/ deferredRebind(ж<Node> nʗp) {
    @string @out = default;
    GoFrame ᒐ = default;
    try {
        ref var n = ref heap(nʗp, out var Ꮡn);

        defer([GoFunc("deferredRebind.func1")] () => {
            @out = Ꮡn.ValueSlot.String();
        }, ref ᒐ);
        var p = Ꮡn;
        p.ValueSlot = default;
        @out = "unreached";
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return @out;
}

internal static partial @string goroutineRebind(ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    var done = new channel<EmptyStruct>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("goroutineRebind.func1")] () => {
        var pp = Ꮡn;
        pp.ValueSlot = Ꮡ(new Node(val: 70));
        close(doneʗ1);
    });
    ᐸꟷ(done);
    return n.String();
}

internal static @string nilParam(ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    var p = Ꮡn;
    if (p.ValueSlot == nil) {
        p.ValueSlot = Ꮡ(new Node(val: 80));
    }
    return n.String();
}

internal static @string receiverRebind(this ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    var p = Ꮡn;
    p.ValueSlot = n.next;
    return n.String();
}

internal static @string receiverInClosure(this ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    [GoFunc("(*Node).receiverInClosure.func1")] void f() {
        var p = Ꮡn;
        p.ValueSlot = Ꮡ(new Node(val: 90));
    }
    f();
    return n.String();
}

internal static void touch(this ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    var q = Ꮡn;
    _ = q;
    n.val++;
}

internal static bool touchCompared(this ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    n.val += 10;
    return Ꮡn != nil;
}

internal static @string hop(this ж<Node> nʗp) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    advance(ref n);
    return n.String();
}

internal static void main() {
    var list = Ꮡ(new Node(val: 1, next: Ꮡ(new Node(val: 2, next: Ꮡ(new Node(val: 3))))));

    fmt.Println("walk:", walk(list), "list head unchanged:", list.OrTypedNil());
    fmt.Println("body:", rebindInBody(list), list.OrTypedNil());
    fmt.Println("closure:", rebindInClosure(list), list.OrTypedNil());
    var (ᴛ1, ᴛ2) = readAfterRebind(list);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println("defer:", deferredRebind(list));
    fmt.Println("go:", goroutineRebind(list));
    fmt.Println("nil:", nilParam(nil));
    fmt.Println("receiver:", list.receiverRebind(), list.OrTypedNil());
    fmt.Println("receiver closure:", list.receiverInClosure(), list.OrTypedNil());

    var ptr = Ꮡ(new Node(val: 1, next: Ꮡ(new Node(val: 2))));
    ptr.touch();
    fmt.Println("touch on a pointer:", ptr.val);
    var compared = ptr.touchCompared();
    fmt.Println("compared on a pointer:", compared, ptr.val);
    ref var val = ref heap(new Node(), out var Ꮡval);

    val = new Node(val: 5, next: Ꮡ(new Node(val: 6)));
    Ꮡval.touch();
    fmt.Println("touch on a value:", val.val);
    compared = Ꮡval.touchCompared();
    fmt.Println("compared on a value:", compared, val.val);
    @string hopped = ptr.hop();
    fmt.Println("hop on a pointer:", hopped, ptr.val);
    hopped = Ꮡval.hop();
    fmt.Println("hop on a value:", hopped, val.val);
}

} // end main_package
