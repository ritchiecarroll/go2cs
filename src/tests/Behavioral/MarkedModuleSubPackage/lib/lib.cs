namespace go.MarkedModuleSubPackage;

partial class lib_package {

partial struct Counter {
    public @string Name;
    public nint Count;
}

internal static void Add⁔(/*this*/ ref Counter c, nint n) {
    c.Count += n;
}

public static ж<Counter> New(@string name) {
    return Ꮡ(new Counter(Name: name));
}

} // end lib_package
