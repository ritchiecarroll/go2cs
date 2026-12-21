namespace go;

using fmt = fmt_package;
using strings = strings_package;
using time = time_package;

partial class main_package {

partial struct deep {
    internal nint n;
}

internal static nint Year(this deep d) { return 100; }
internal static nint Len(this deep d) { return 200; }

partial struct mid {
    /*embed*/ internal deep deep;
}

partial struct outerA {
    /*embed*/ public time_package.Time Time;
    /*embed*/ internal mid mid;
}

partial struct outerB {
    /*embed*/ public strings_package.Builder Builder;
    /*embed*/ internal mid mid;
}

partial interface yearer {
    nint Year();
}
partial interface lener {
    nint Len();
}

internal static partial void main() {
    ref var a = ref heap<outerA>(new outerA(Time: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)), out var Ꮡa);
    yearer y = a;
    yearer yp = new outerAжyearer(Ꮡa);
    fmt.Println("A direct:", a.Time.Year(), "value:", y.Year(), "pointer:", yp.Year());

    ref var b = ref heap<outerB>(new outerB(), out var Ꮡb);
    Ꮡb.of(outerB.ᏑBuilder).WriteString("abc");
    lener l = new outerBжlener(Ꮡb);
    fmt.Println("B direct:", Ꮡb.of(outerB.ᏑBuilder).Len(), "pointer:", l.Len());
}

} // end main_package
