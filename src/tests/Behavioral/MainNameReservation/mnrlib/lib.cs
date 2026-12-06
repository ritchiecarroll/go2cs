namespace go.go;

partial class mnrlib_package {

partial struct Atom /*num:uint32*/;

public static Atom Main => 1;
public static Atom Body => 2;

public static readonly ж<map<@string, Atom>> ᏑLookup = new StaticBox<map<@string, Atom>>(new map<@string, Atom>{["main"] = Main, ["body"] = Body});
public static ref map<@string, Atom> Lookup => ref ((StaticBox<map<@string, Atom>>)ᏑLookup).ValueSlot;

partial struct T {
    public nint Main;
}

partial struct U {
}

internal static nint ΔMain⁔(/*this*/ U _) { return 11; }

} // end mnrlib_package
