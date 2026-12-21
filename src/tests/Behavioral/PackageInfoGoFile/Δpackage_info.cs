namespace go;

partial class main_package {

partial struct Info {
    public @string Name;
    public nint Version;
}

public static Info Current = new Info(Name: "pkg", Version: 3);

public static @string String(this Info i) {
    return i.Name;
}

} // end main_package
