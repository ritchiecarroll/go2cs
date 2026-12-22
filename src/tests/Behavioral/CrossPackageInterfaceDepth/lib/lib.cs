namespace go.CrossPackageInterfaceDepth;

partial class lib_package {

partial interface Namer {
    @string Name();
}

partial struct Fixed /*@string*/;

internal static @string Name⁔(/*this*/ Fixed f) { return (@string)f; }

partial struct One {
    /*embed*/ public Namer Namer;
}
partial struct Two {
    /*embed*/ public One One;
}

partial struct hidden {
    /*embed*/ public Namer Namer;
}

partial struct Hidden {
    /*embed*/ internal hidden hidden;
}

public static Hidden NewHidden(@string name) { return new Hidden(new hidden((Fixed)name)); }

public static partial @string Call(Namer n) { return n.Name(); }

public static partial @string Ask(any value) {
    var (n, ok) = value._<Namer>(ᐧ); if (ok) {
        return n.Name();
    }
    return "no";
}

} // end lib_package
