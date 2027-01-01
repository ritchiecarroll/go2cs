namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct node {
    internal nint kind;
}

internal static nint Kind(this ref node n) { return n.kind; }

internal static nint Val(this node n) { return n.kind; }

partial struct holder {
    internal ж<node> attrs;
    internal node inner;
}

internal static nint First(this ref holder h) { return h.attrs.kind; }

internal static Func<nint> viaParam(ж<holder> h) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("viaParam.func1")] () => {
        var recvʗ1 = h.Value.attrs;
        var f = [GoWrapper("(*node).Kind-fm")] () => recvʗ1.Kind();
        return f();
    };
}

internal static Func<nint> valueThroughField(ж<holder> h) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("valueThroughField.func1")] () => {
        var recvʗ1 = ~h.Value.attrs;
        var f = [GoWrapper("node.Val-fm")] () => recvʗ1.Val();
        return f();
    };
}

internal static Func<nint> valueOnParam(ж<node> n) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("valueOnParam.func1")] () => {
        var recvʗ1 = n.Value;
        var f = [GoWrapper("node.Val-fm")] () => recvʗ1.Val();
        return f();
    };
}

internal static Func<nint> viaReceiver(this ж<holder> Ꮡh) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*holder).viaReceiver.func1")] () => {
        var recvʗ1 = Ꮡh.Value.attrs;
        var f = [GoWrapper("(*node).Kind-fm")] () => recvʗ1.Kind();
        return f();
    };
}

internal static Func<nint> nested(ж<holder> h) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nested.func1")] () => {
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nested.func1.1")] nint g() {
            var recvʗ1 = ~h.Value.attrs;
            var f = [GoWrapper("node.Val-fm")] () => recvʗ1.Val();
            return f();
        }
        return g();
    };
}

internal static Func<nint> writeAfter(ж<holder> h) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("writeAfter.func1")] () => {
        var recvʗ1 = ~h.Value.attrs;
        var f = [GoWrapper("node.Val-fm")] () => recvʗ1.Val();
        h.Value.attrs.kind = 99;
        return f();
    };
}

internal static Func<nint> boxedLocal() {
    ref var n = ref heap<node>(new node(kind: 5), out var Ꮡn);
    var p = Ꮡn;
    var pʗ1 = p;
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("boxedLocal.func1")] () => {
        var nʗ1 = Ꮡn.Value;
        var recvʗ1 = Ꮡn.Value;
        
        var f = [GoWrapper("node.Val-fm")] () => recvʗ1.Val();
        Ꮡn.Value.kind = 6;
        return f() + pʗ1.kind * 0;
    };
}

internal static Func<nint> fieldAddress(ж<holder> h) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("fieldAddress.func1")] () => {
        var f = h.Ꮡinner.Kind;
        return f();
    };
}

internal static Func<nint> paramMethod(ж<holder> h) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("paramMethod.func1")] () => {
        var f = [GoWrapper("(*holder).First-fm")] () => h.First();
        return f();
    };
}

internal static Func<Func<nint>> returned(ж<holder> h) {
    return [GoFunc("returned.func1")] () => h.Value.attrs.Kind;
}

internal static partial nint call(Func<nint> f) { return f(); }

internal static Func<nint> argument(ж<holder> h) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("argument.func1")] () => call(h.Value.attrs.Kind);
}

internal static partial void main() {
    var h = Ꮡ(new holder(attrs: Ꮡ(new node(kind: 7)), inner: new node(kind: 3)));
    fmt.Println(viaParam(h)(), valueThroughField(h)(), valueOnParam(Ꮡ(new node(kind: 4)))(), h.viaReceiver()(), nested(h)());

    var w = Ꮡ(new holder(attrs: Ꮡ(new node(kind: 8))));
    var evalᴛ1 = writeAfter(w);
    var evalᴛ2 = evalᴛ1();
    var evalᴛ3 = boxedLocal();
    var evalᴛ4 = evalᴛ3();
    fmt.Println(evalᴛ2, w.attrs.kind, evalᴛ4);

    fmt.Println(fieldAddress(h)(), paramMethod(h)(), returned(h)()(), argument(h)());
}

} // end main_package
