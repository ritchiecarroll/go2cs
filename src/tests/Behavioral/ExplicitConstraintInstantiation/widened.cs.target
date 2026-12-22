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

internal static T walkAll<T, M>(slice<M> ms, T v)
    where M : mover<T>
{
    v = v.ΔCopy();

    foreach (var (_, m) in range(ms)) {
        v = m.Move(v);
    }
    return v;
}

internal partial interface count_T /*dyn*/ {
    nint Len();
}

internal static nint /*n*/ count<T>(slice<T> xs)
    where T : count_T
{
    nint n = default;

    foreach (var (_, x) in range(xs)) {
        n += x.Len();
    }
    return n;
}

internal static void widened() {
    var ms = slice<ж<steps>>([Ꮡ(new steps(1)), Ꮡ(new steps(2))]);
    fmt.Println(walkAll(builtin.widen<ж<steps>, mover<item>>(ms, elemᴛ0 => new stepsжmover(elemᴛ0)), new item("a")), lib.WalkAll(builtin.widen<ж<steps>, lib.Mover<item>>(ms, elemᴛ0 => new stepsжMover(elemᴛ0)), new item("b")), count(builtin.widen<ж<steps>, count_T>(ms, elemᴛ0 => new stepsжcount_T(elemᴛ0))), lib.Count(builtin.widen<ж<steps>, lib.Count_T>(ms, elemᴛ0 => new stepsжCount_T(elemᴛ0))));
    fmt.Println(walkAll<item, mover<item>>(builtin.widen<ж<steps>, mover<item>>(ms, elemᴛ0 => new stepsжmover(elemᴛ0)), new item("c")), lib.WalkAll<item, lib.Mover<item>>(builtin.widen<ж<steps>, lib.Mover<item>>(ms, elemᴛ0 => new stepsжMover(elemᴛ0)), new item("d")), count<count_T>(builtin.widen<ж<steps>, count_T>(ms, elemᴛ0 => new stepsжcount_T(elemᴛ0))), lib.Count<lib.Count_T>(builtin.widen<ж<steps>, lib.Count_T>(ms, elemᴛ0 => new stepsжCount_T(elemᴛ0))));
    fmt.Println(walkAll<item, mover<item>>(default, new item("e")), lib.WalkAll<item, lib.Mover<item>>(default, new item("f")), count<count_T>(default), lib.Count<lib.Count_T>(default));
}

} // end main_package
