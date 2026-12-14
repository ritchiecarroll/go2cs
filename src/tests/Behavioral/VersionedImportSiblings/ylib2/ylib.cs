namespace go.ylib.v2;

partial class ylib_package {

partial struct Node {
    public @string Tag;
}

public static Node Parse(@string tag) { return new Node(Tag: tag + "@v2"u8); }

} // end ylib_package
