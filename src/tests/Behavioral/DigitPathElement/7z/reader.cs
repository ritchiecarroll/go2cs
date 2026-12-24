namespace go.DigitPathElement._7z;

partial class sevenz_package {

partial struct Reader {
    public slice<@string> Entries;
}

internal static nint Len⁔(/*this*/ Reader r) { return len(r.Entries); }

public static readonly ж<nint> ᏑOpened = new StaticBox<nint>(0);
public static ref nint Opened => ref ((StaticBox<nint>)ᏑOpened).ValueSlot;

internal static void init() { Opened++; }

} // end sevenz_package
