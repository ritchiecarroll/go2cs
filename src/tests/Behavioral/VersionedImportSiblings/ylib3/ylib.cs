namespace go.ylib.v3;

partial class ylib_package {

partial struct Node {
    public @string Tag;
}

public static Node Parse(@string tag) { return new Node(Tag: tag + "@v3"u8); }

} // end ylib_package
