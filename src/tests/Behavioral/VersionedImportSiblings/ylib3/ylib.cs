namespace go.ylib.v3;

partial class ylib_package {

partial struct Node {
    public @string Tag;
}

public static Node Parse(@string tag) { return new Node(Tag: tag + "@v3"u8); }

public static readonly ж<@string> ᏑLoaded = new StaticBox<@string>(default(@string));
public static ref @string Loaded => ref ((StaticBox<@string>)ᏑLoaded).ValueSlot;

internal static void init() { Loaded = "ylib.v3 loaded"; }

} // end ylib_package
