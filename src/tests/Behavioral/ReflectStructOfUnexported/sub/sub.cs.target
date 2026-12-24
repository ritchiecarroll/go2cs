namespace go.ReflectStructOfUnexported;

using reflect = reflect_package;

partial class sub_package {

partial struct hidden {
    public nint N;
}

internal static @string Name⁔(/*this*/ hidden h) { return "hidden"; }

public static reflect.Type Type() { return reflect.TypeOf(new hidden()); }
public static any New(nint n) { return new hidden(n); }

} // end sub_package
