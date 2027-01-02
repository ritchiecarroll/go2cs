namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface Getter {
    nint Get();
}

partial struct Box<T> {
    internal T v;
}

public static nint Get<T>(this Box<T> b) { return 1; }

partial struct PBox<T> {
    internal T v;
}

public static nint Get<T>(this ref PBox<T> p) { return 2; }

partial struct Int32 /*num:int32*/;

internal static partial void main() {
    Getter a = new Box<Action>();
    Getter b = new Box<Func<nint>>();
    Getter c = new Box<Func<nint, @string>>();
    Getter d = new PBoxжGetter<Action<@string>>(Ꮡ(new PBox<Action<@string>>()));
    Getter e = new Box<slice<Func<bool>>>();
    Getter f = new Box<map<@string, Func<nint, nint>>>();
    Getter g = new Box<Int32>();
    Getter h = new Box<Func<Int32, Int32>>();
    fmt.Println(a.Get(), b.Get(), c.Get(), d.Get(), e.Get(), f.Get(), g.Get(), h.Get());

    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] nint run(Getter x) => x.Get() * 10;
    fmt.Println(run(new Box<Action>()), run(new PBoxжGetter<Func<nint>>(Ꮡ(new PBox<Func<nint>>()))));
}

} // end main_package
