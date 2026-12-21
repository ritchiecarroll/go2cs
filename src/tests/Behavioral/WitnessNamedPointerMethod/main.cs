namespace go;

using fmt = fmt_package;
using lib = WitnessNamedPointerMethod.lib_package;
using WitnessNamedPointerMethod;

partial class main_package {

partial struct item {
    internal @string n;
}

internal static @string Mark(this ref item i) {
    i.n += "!"u8;
    return i.n;
}

partial struct count {
    internal nint c;
}

internal static @string Mark(this ref count c) {
    c.c++;
    return fmt.Sprint(c.c);
}

internal static void main() {
    var xs = slice<item>([new("a"), new("b")]);
    fmt.Println(lib.Values<item, lib.MarkerPtrΔshapeDyn<ж<item>, item>>(xs));
    fmt.Println(lib.Marks<item, lib.MarkerPtrΔshapeDyn<ж<item>, item>>(xs));
    fmt.Println(lib.First<item>(xs));
    fmt.Println(xs);

    var cs = slice<count>([new(1), new(5)]);
    fmt.Println(lib.Values<count, lib.MarkerPtrΔshapeDyn<ж<count>, count>>(cs), lib.Marks<count, lib.MarkerPtrΔshapeDyn<ж<count>, count>>(cs), cs);
}

} // end main_package
