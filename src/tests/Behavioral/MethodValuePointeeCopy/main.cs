namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct frame {
    public @string Name;
}

internal static @string label(this frame f) { return f.Name; }

internal static @string tag(this frame f, @string suffix) { return f.Name + suffix; }

internal static @string touch(this frame f) {
    f.Name = "touched";
    return f.Name;
}

partial struct holder {
    internal ж<frame> p;
}

internal static nint ptrCalls;

internal static ж<frame> makePtr() {
    ptrCalls++;
    return Ꮡ(new frame(Name: "made"));
}

internal static Func<@string> viaParam(ж<frame> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var recvʗ1 = p;
    return [GoWrapper("frame.label-fm")] () => recvʗ1.label();
}

internal static partial void main() {
    var h1 = new holder(p: Ꮡ(new frame(Name: "a")));
    var recvʗ1 = ~h1.p;
    var fieldV = [GoWrapper("frame.label-fm")] () => recvʗ1.label();
    h1.p.Name = "A";

    fmt.Println("field   ", fieldV(), h1.p.label());

    var h2 = new holder(p: Ꮡ(new frame(Name: "b")));
    var recvʗ2 = ~h2.p;
    var repoint = [GoWrapper("frame.label-fm")] () => recvʗ2.label();
    h2.p = Ꮡ(new frame(Name: "B"));

    fmt.Println("repoint ", repoint(), h2.p.label());

    var p3 = Ꮡ(new frame(Name: "c"));
    var recvʗ3 = ~p3;
    
    var p3ʗ1 = p3;
    var identV = [GoWrapper("frame.label-fm")] () => recvʗ3.label();
    p3.Name = "C";

    fmt.Println("ident   ", identV());

    var h4 = new holder(p: Ꮡ(new frame(Name: "d")));
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] @string call(Func<@string> f) => f();
    var recvʗ4 = ~h4.p;
    @string got = call([GoWrapper("frame.label-fm")] () => recvʗ4.label());
    h4.p.Name = "D";

    var recvʗ5 = ~h4.p;
    fmt.Println("argument", got, call([GoWrapper("frame.label-fm")] () => recvʗ5.label()));

    ptrCalls = 0;
    var recvʗ6 = ~makePtr();
    var callV = [GoWrapper("frame.label-fm")] () => recvʗ6.label();
    _ = callV();
    _ = callV();

    var evalᴛ1 = callV();
    fmt.Println("callOnce", ptrCalls, evalᴛ1);

    var h6 = new holder(p: Ꮡ(new frame(Name: "e")));
    var recvʗ7 = ~h6.p;
    var tag = [GoWrapper("frame.tag-fm")] (@string p1) => recvʗ7.tag(p1);
    h6.p.Name = "E";

    fmt.Println("params  ", tag("!"));

    var h7 = new holder(p: Ꮡ(new frame(Name: "f")));
    var recvʗ8 = ~h7.p;
    var touch = [GoWrapper("frame.touch-fm")] () => recvʗ8.touch();

    fmt.Println("copy    ", touch(), h7.p.Name);

    var p8 = Ꮡ(new frame(Name: "g"));
    var paramV = viaParam(p8);
    p8.Name = "G";

    fmt.Println("param   ", paramV());

    var s9 = slice<ж<frame>>([Ꮡ(new frame(Name: "h"))]);
    var recvʗ9 = ~s9[0];
    var elemV = [GoWrapper("frame.label-fm")] () => recvʗ9.label();
    s9[0].Name = "H";

    fmt.Println("elem    ", elemV());
}

} // end main_package
