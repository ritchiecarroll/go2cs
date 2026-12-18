namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Vector {
    public float64 X, Y;
}

public static @string String(this Vector v) { return fmt.Sprintf("(%g, %g)"u8, v.X, v.Y); }

partial struct Complex /*num:nint*/;

public static @string String(this Complex c) { return fmt.Sprintf("c%d"u8, (nint)c); }

partial struct Quaternion {
    public float64 W, X, Y, Z;
}

public static @string String(this ref Quaternion q) { return fmt.Sprintf("q(%g)"u8, q.W); }

internal static void main() {
    fmt.Stringer s = new Vector(1D, 2D);
    fmt.Println(s);

    s = ((Complex)7);
    fmt.Println(s);

    s = new QuaternionжStringer(Ꮡ(new Quaternion(W: 3D)));
    fmt.Println(s);
}

} // end main_package
