namespace go.go;

partial class dteflib_package {

partial struct Pair {
    public nint A, B;
}

internal static nint Sum⁔(/*this*/ Pair p) { return p.A + p.B; }

partial struct Swapped /*Pair*/;

internal static void Swap⁔(/*this*/ ref Swapped s) { (s.A, s.B) = (s.B, s.A); }

} // end dteflib_package
