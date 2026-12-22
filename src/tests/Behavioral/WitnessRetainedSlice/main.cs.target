namespace go;

using fmt = fmt_package;
using lib = WitnessRetainedSlice.lib_package;
using WitnessRetainedSlice;

partial class main_package {

partial struct item {
    internal @string n;
}

internal static @string Mark(this ref item i) { return i.n; }

partial struct val {
    internal @string n;
}

internal static @string Mark(this val v) { return v.n; }

partial interface local {
    @string Mark();
}

partial struct held<T> /*[]T*/;

internal static @string String<T>(this held<T> h) {
    @string s = "";

    foreach (var (_, vᴛ1) in range<T>(h)) {
        var x = vᴛ1.ΔCopy();

        s += say(((any)(x).OrTypedNilOf())?._<local>());
    }

    return s;
}

internal static partial @string say(local l) {
    return l.Mark();
}

internal static fmt.Stringer hold<T, TΔlocal>(slice<T> xs)
    where TΔlocal : struct, localΔshape<T>
{
    return ((held<T>)xs);
}

internal static partial void main() {
    var xs = slice<ж<item>>([Ꮡ(new item("a")), Ꮡ(new item("b")), Ꮡ(new item("c"))]);
    var f = lib.Marks<ж<item>, lib.coreꓸMarkerΔshapeDyn<ж<item>>>("k", xs);
    xs[1] = Ꮡ(new item("z"));
    fmt.Println(f.Key, f.Value.Render());

    var vs = slice<val>([new("x"), new("y")]);
    var g = lib.Marks<val, lib.coreꓸMarkerΔshapeDyn<val>>("v", vs);
    vs[0] = new val("w");
    fmt.Println(g.Key, g.Value.Render());

    var ys = slice<ж<item>>([Ꮡ(new item("p")), Ꮡ(new item("q"))]);
    var h = hold<ж<item>, itemжlocalΔshape>(ys);
    ys[0] = Ꮡ(new item("r"));
    fmt.Println(h.String());
}

} // end main_package
