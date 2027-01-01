namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface grabber {
    @string tag();
}

partial struct connGrab {
    internal @string name;
}

internal static @string tag(this ref connGrab c) { return c.name; }

partial struct dep {
    internal @string label;
}

internal static void note(this ref dep d, any x) { fmt.Println("note:", d.label, x != nil); }

partial struct stmt {
    internal ж<dep> d;
    internal grabber cg;
    internal nint id;
}

internal static partial void runWith(this ref stmt s, Action fn) { fn(); }

internal static partial void exec(this ж<stmt> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    s.runWith([MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*stmt).exec.func1")] () => {
        Ꮡs.Value.d.note(Ꮡs.OrTypedNil());
        Ꮡs.runWith([GoFunc("(*stmt).exec.func1.1")] () => {
            Ꮡs.Value.d.note(Ꮡs.OrTypedNil());
        });
        if (Ꮡs.Value.cg != nil) {
            fmt.Println("cg:", Ꮡs.Value.cg.tag(), Ꮡs.Value.id);
        }
    });
}

internal static void main() {
    var s = Ꮡ(new stmt(d: Ꮡ(new dep(label: "d1")), cg: new connGrabжgrabber(Ꮡ(new connGrab(name: "g1"))), id: 7));
    s.exec();
    fmt.Println("done");
}

} // end main_package
