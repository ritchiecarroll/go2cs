namespace go;

using fmt = fmt_package;
using lib = ExplicitConstraintInstantiation.lib_package;
using ExplicitConstraintInstantiation;

partial class main_package {

partial struct steps {
    internal nint by;
}

internal static item Move(this ref steps s, item i) {
    i.s += fmt.Sprint(s.by);
    return i;
}

internal static nint Len(this ref steps s) { return s.by; }

partial interface mover<T> {
    T Move(T _);
}

internal static partial T walkAll<T, M, MΔmover>(slice<M> ms, T v)
    where MΔmover : struct, moverΔshape<M, T>
{
    v = v.ΔCopy();

    foreach (var (_, m) in range(ms)) {
        v = MΔmover.Move(m, v);
    }
    return v;
}

internal partial interface count_T /*dyn*/ {
    nint Len();
}

internal static partial nint /*n*/ count<T, TΔcount_T>(slice<T> xs)
    where TΔcount_T : struct, count_TΔshape<T>
{
    nint n = default;

    foreach (var (_, x) in range(xs)) {
        n += TΔcount_T.Len(x);
    }
    return n;
}

internal static void widened() {
    var ms = slice<ж<steps>>([Ꮡ(new steps(1)), Ꮡ(new steps(2))]);
    fmt.Println(walkAll<item, ж<steps>, stepsжmoverΔshape>(ms, new item("a")), lib.WalkAll<item, ж<steps>, lib.MoverΔshapeDyn<ж<steps>, item>>(ms, new item("b")), count<ж<steps>, stepsжcount_TΔshape>(ms), lib.Count<ж<steps>, lib.Count_TΔshapeDyn<ж<steps>>>(ms));
    fmt.Println(walkAll<item, ж<steps>, stepsжmoverΔshape>(ms, new item("c")), lib.WalkAll<item, ж<steps>, lib.MoverΔshapeDyn<ж<steps>, item>>(ms, new item("d")), count<ж<steps>, stepsжcount_TΔshape>(ms), lib.Count<ж<steps>, lib.Count_TΔshapeDyn<ж<steps>>>(ms));
    fmt.Println(walkAll<item, ж<steps>, stepsжmoverΔshape>(default, new item("e")), lib.WalkAll<item, ж<steps>, lib.MoverΔshapeDyn<ж<steps>, item>>(default, new item("f")), count<ж<steps>, stepsжcount_TΔshape>(default), lib.Count<ж<steps>, lib.Count_TΔshapeDyn<ж<steps>>>(default));
}

} // end main_package
