namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct node {
    internal nint kind;
}

internal static nint Val(this node n) { return n.kind; }

internal static nint Kind(this ref node n) { return n.kind; }

internal static void Show(this node n, @string tag) { fmt.Println(tag, n.kind); }

internal static void Report(this node n, @string tag) {
    fmt.Println(tag, n.kind);
    Ꮡwg.Done();
}

partial struct holder {
    internal ж<node> attrs;
    internal node inner;
}

internal static readonly ж<Δsync.WaitGroup> Ꮡwg = new StaticBox<Δsync.WaitGroup>(default(Δsync.WaitGroup));
internal static ref Δsync.WaitGroup wg => ref ((StaticBox<Δsync.WaitGroup>)Ꮡwg).ValueSlot;

internal static void use(@string tag, Func<nint> f) { fmt.Println(tag, f()); }

internal static void goUse(@string tag, Func<nint> f, channel<bool> ready) {
    ᐸꟷ(ready);
    fmt.Println(tag, f());
    Ꮡwg.Done();
}

internal static partial void viaParam(ж<node> Ꮡn) {
    GoFrame ᒐ = default;
    try {
        ref var n = ref Ꮡn.DerefOrNull();

        var ready = new channel<bool>(0);
        Ꮡwg.Add(1);
        var recvʗ1 = n;
        goǃ((ᴛ1, ᴛ2) => goUse("go param", ᴛ1, ᴛ2), () => recvʗ1.Val(), ready);
        var recvʗ2 = n;
        defer(ᴛ1 => use("defer param", ᴛ1), () => recvʗ2.Val(), ref ᒐ);
        n.kind = 77;
        ready.ᐸꟷ(true);
        Ꮡwg.Wait();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void viaField(ref holder h) {
    GoFrame ᒐ = default;
    try {
        var (first, second) = (new channel<bool>(0), new channel<bool>(0));
        Ꮡwg.Add(2);
        var recvʗ1 = ~h.attrs;
        goǃ((ᴛ1, ᴛ2) => goUse("go field", ᴛ1, ᴛ2), () => recvʗ1.Val(), first);
        var recvʗ2 = h.inner;
        goǃ((ᴛ1, ᴛ2) => goUse("go value field", ᴛ1, ᴛ2), () => recvʗ2.Val(), second);
        var recvʗ3 = ~h.attrs;
        defer(ᴛ1 => use("defer field", ᴛ1), () => recvʗ3.Val(), ref ᒐ);
        var recvʗ4 = h.inner;
        defer(ᴛ1 => use("defer value field", ᴛ1), () => recvʗ4.Val(), ref ᒐ);
        h.attrs.kind = 78;
        h.inner.kind = 79;
        first.ᐸꟷ(true);
        second.ᐸꟷ(true);
        Ꮡwg.Wait();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void valueLocal() {
    GoFrame ᒐ = default;
    try {
        ref var v = ref heap<node>(new node(kind: 1), out var Ꮡv);
        var ready = new channel<bool>(0);
        Ꮡwg.Add(1);
        var vʗ1 = v;
        goǃ((ᴛ1, ᴛ2) => goUse("go local", ᴛ1, ᴛ2), () => vʗ1.Val(), ready);
        var vʗ2 = v;
        defer(ᴛ1 => use("defer local", ᴛ1), () => vʗ2.Val(), ref ᒐ);
        v = new node(kind: 2);
        ready.ᐸꟷ(true);
        Ꮡwg.Wait();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void callee() {
    GoFrame ᒐ = default;
    try {
        ref var v = ref heap<node>(new node(kind: 3), out var Ꮡv);
        Ꮡwg.Add(1);
        var vʗ1 = v;
        goǃ(() => vʗ1.Report("go callee"));
        var vʗ2 = v;
        defer((ᴛ0, ᴛ1) => ᴛ0.Show(ᴛ1), vʗ2, (@string)"defer callee", ref ᒐ);
        v = new node(kind: 4);
        Ꮡwg.Wait();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static partial void pointerNearMiss(ж<node> Ꮡn) {
    GoFrame ᒐ = default;
    try {
        ref var n = ref Ꮡn.DerefOrNull();

        var ready = new channel<bool>(0);
        Ꮡwg.Add(1);
        goǃ((ᴛ1, ᴛ2) => goUse("go pointer", ᴛ1, ᴛ2), Ꮡn.Kind, ready);
        defer(ᴛ1 => use("defer pointer", ᴛ1), Ꮡn.Kind, ref ᒐ);
        n.kind = 80;
        ready.ᐸꟷ(true);
        Ꮡwg.Wait();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static Action inLiteral(ж<holder> h) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("inLiteral.func1")] () => {
        GoFrame ᒐ = default;
        try {
            var ready = new channel<bool>(0);
            Ꮡwg.Add(1);
            var recvʗ1 = ~h.Value.attrs;
            goǃ((ᴛ1, ᴛ2) => goUse("go literal", ᴛ1, ᴛ2), () => recvʗ1.Val(), ready);
            var recvʗ2 = ~h.Value.attrs;
            defer(ᴛ1 => use("defer literal", ᴛ1), () => recvʗ2.Val(), ref ᒐ);
            h.Value.attrs.kind = 81;
            ready.ᐸꟷ(true);
            Ꮡwg.Wait();
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    };
}

internal static void run(Func<nint> f) { fmt.Println("defer literal argument", f()); }

internal static void literalArgument(ж<node> Ꮡn) {
    GoFrame ᒐ = default;
    try {
        ref var n = ref Ꮡn.DerefOrNull();

        defer(run, [GoFunc("literalArgument.func1")] () => {
            var recvʗ1 = Ꮡn.Value;
            return call(() => recvʗ1.Val());
        }, ref ᒐ);
        n.kind = 82;
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static nint call(Func<nint> f) { return f(); }

internal static void main() {
    viaParam(Ꮡ(new node(kind: 6)));
    var ᴛ1 = new holder(attrs: Ꮡ(new node(kind: 7)), inner: new node(kind: 8));
    viaField(ref ᴛ1);
    valueLocal();
    callee();
    pointerNearMiss(Ꮡ(new node(kind: 9)));
    inLiteral(Ꮡ(new holder(attrs: Ꮡ(new node(kind: 10)))))();
    literalArgument(Ꮡ(new node(kind: 11)));
}

} // end main_package
