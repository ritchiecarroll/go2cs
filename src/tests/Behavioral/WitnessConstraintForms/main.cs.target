namespace go;

using fmt = fmt_package;
using lib = WitnessConstraintForms.lib_package;
using WitnessConstraintForms;

partial class main_package {

partial struct sized {
    internal nint n;
}

internal static nint Len(this ref sized s) { return s.n; }

partial struct word /*@string*/;

internal static nint Len(this word w) { return len(w); }

partial interface row_T /*dyn*/ {
    nint Len();
}

partial struct row<T, TΔrow_T>
    where TΔrow_T : struct, row_TΔshape<T>
{
    internal slice<T> items;
}

internal static nint /*n*/ total<T, TΔrow_T>(this ref row<T, TΔrow_T> r)
    where TΔrow_T : struct, row_TΔshape<T>
{
    nint n = default;

    foreach (var (_, item) in range(r.items)) {
        n += TΔrow_T.Len(item);
    }
    return n;
}

partial interface again_T /*dyn*/ {
    nint Len();
}

partial struct again<T, TΔagain_T>
    where TΔagain_T : struct, again_TΔshape<T>
{
    internal T one;
}

internal static partial nint Len<T, TΔagain_T>(this again<T, TΔagain_T> a)
    where TΔagain_T : struct, again_TΔshape<T>
{ return TΔagain_T.Len(a.one); }

partial interface steps_M<T> /*dyn*/ {
    T Move(T _);
}

partial struct steps<T, M, MΔsteps_M>
    where MΔsteps_M : struct, steps_MΔshape<M, T>
{
    internal M m;
    internal T v;
}

internal static partial T step<T, M, MΔsteps_M>(this ref steps<T, M, MΔsteps_M> s)
    where MΔsteps_M : struct, steps_MΔshape<M, T>
{
    global::go.golib.GoValueAssign.CopyInto(ref s.v, MΔsteps_M.Move(s.m, s.v));
    return s.v.ΔCopy();
}

partial struct up {
    internal nint by;
}

internal static nint Move(this ref up u, nint n) {
    u.by++;
    return n + u.by;
}

internal partial interface grow_T /*dyn*/ {
    nint Len();
}

internal static slice<T> grow<T>(slice<T> xs, T x) {
    x = x.ΔCopy();

    global::go.golib.GoValueAssign.CopyInto(ref xs[0], x);
    return append(xs, x.ΔCopy());
}

internal static void main() {
    fmt.Println((Ꮡ(new row<ж<sized>, sizedжrow_TΔshape>([Ꮡ(new sized(1)), Ꮡ(new sized(2))]))).total(), (Ꮡ(new row<word, row_TΔshapeOf<word>>([(@string)"a", (@string)"bcd"]))).total());
    fmt.Println(new again<ж<sized>, sizedжagain_TΔshape>(Ꮡ(new sized(7))).Len(), new again<word, again_TΔshapeOf<word>>((@string)"xy").Len());
    fmt.Println((Ꮡ(new lib.Row<ж<sized>, lib.Row_TΔshapeDyn<ж<sized>>>(Items: [Ꮡ(new sized(1)), Ꮡ(new sized(2))]))).Total(), (Ꮡ(new lib.Row<word, lib.Row_TΔshapeDyn<word>>(Items: [(@string)"a", (@string)"bcd"]))).Total());
    fmt.Println(new lib.Again<ж<sized>, lib.Again_TΔshapeDyn<ж<sized>>>(One: Ꮡ(new sized(7))).Len(), new lib.Again<word, lib.Again_TΔshapeDyn<word>>(One: (@string)"xy").Len());
    var s = Ꮡ(new steps<nint, ж<up>, upжsteps_MΔshape>(Ꮡ(new up(1)), 10));
    fmt.Println(s.step(), s.step(), s.m.by);
    var xs = slice<ж<sized>>([Ꮡ(new sized(1)), Ꮡ(new sized(2))]);
    var ys = grow(xs, Ꮡ(new sized(5)));
    fmt.Println(xs[0].n, len(ys));
    ys = lib.Grow(xs, Ꮡ(new sized(6)));
    fmt.Println(xs[0].n, len(ys));
    genericElements();
    foreignConstraint();
}

} // end main_package
