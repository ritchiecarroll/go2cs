namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct ValueType {
    internal @string unit;
}

internal static @string describe(this ValueType v) { return v.unit; }

partial interface message {
    @string describe();
}

internal static partial void show(message m) { fmt.Println(m.describe()); }

partial struct Int32 {
    internal int32 v;
}

public static ж<int32> Add(this ж<Int32> Ꮡx, int32 d) {
    ref var x = ref Ꮡx.DerefOrNull();

    x.v += d;
    return Ꮡx.Ꮡv;
}

partial struct Vector /*[]float32*/;

internal static @string describe(this Vector v) { return fmt.Sprint("vector of ", len(v)); }

partial struct Complex {
    internal float64 re, im;
}

internal static @string describe(this ref Complex c) { return fmt.Sprint(c.re, "+", c.im, "i"); }

partial struct HashCode /*num:nint*/;

internal static @string describe(this HashCode h) { return fmt.Sprint("hash ", (nint)h); }

partial struct DayOfWeek /*num:nint*/;

internal static @string describe(this ref DayOfWeek d) { return fmt.Sprint("day ", (nint)(d)); }

internal static partial void main() {
    message m = new ValueType(unit: "cpu in nanoseconds");
    show(m);

    ref var v = ref heap<ValueType>(new ValueType(unit: "heap in bytes"), out var Ꮡv);
    message mp = new ValueTypeжmessage(Ꮡv);
    show(mp);
    fmt.Println(mp.describe());

    show(new ValueType(unit: "v1.4"));

    ref var counter = ref heap(new Int32(), out var Ꮡcounter);
    var p = Ꮡcounter.Add(5);
    p.Value += 1;
    fmt.Println(counter.v);
    fmt.Println(Ꮡcounter.Add(36).Value);

    show(new Vector(new float32[]{1F, 2F, 3F}.slice()));
    show(new Complexжmessage(Ꮡ(new Complex(re: 1.5D, im: -2D))));

    show((HashCode)42);
    ref var day = ref heap<DayOfWeek>((DayOfWeek)3, out var Ꮡday);
    show(new DayOfWeekжmessage(Ꮡday));
}

} // end main_package
