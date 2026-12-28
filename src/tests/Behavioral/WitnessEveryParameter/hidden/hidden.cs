namespace go.WitnessEveryParameter;

using fmt = fmt_package;
using lib = go.WitnessEveryParameter.hidden.lib_package;
using go.WitnessEveryParameter.hidden;

partial class hidden_package {

internal partial interface own_PT<T> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

internal static partial T own<T, PTΔown_PT>(T vʗp)
    /* where PT : own_PT<T> (erased: PT renders as ж<T>) */
    where PTΔown_PT : struct, own_PTΔshape<ж<T>, T>
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    PTΔown_PT.Set(Ꮡv, "own");
    return v.ΔCopy();
}

public static void Run() {
    var v = lib.Fill<lib.hidden, lib.SetterΔshapeDyn<ж<lib.hidden>, lib.hidden>>(lib.Make(), "abc");
    fmt.Println(v.N());
    fmt.Println(lib.Of<lib.hidden, lib.SetterΔshapeDyn<ж<lib.hidden>, lib.hidden>>(lib.Ptr(), "abcd").N());
    fmt.Println(own<lib.hidden, libꓸhiddenжown_PTΔshape>(lib.Make()).N());
}

} // end hidden_package
