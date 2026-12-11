namespace go.MainGoLibraryName;

partial class compiler_package {

partial struct Context {
    public @string Name;
    public ж<Context> Parent;
}

public static ж<Context> NewContext(@string name, ж<Context> parent) {
    return Ꮡ(new Context(Name: name, Parent: parent));
}

internal static @string Description⁔(/*this*/ ref Context c) {
    if (c.Parent == nil) {
        return c.Name;
    }
    return c.Parent.Description() + "."u8 + c.Name;
}

} // end compiler_package
