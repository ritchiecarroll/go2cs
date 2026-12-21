namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Closer {
    @string Close();
}

partial interface Reader {
    @string Read();
}

partial interface ReadCloser :
    Reader,
    Closer
{
}

partial struct myFile {
    /*embed*/ public Closer Closer;
    internal @string data;
}

internal static @string Read(this myFile f) { return "read:"u8 + f.data; }
internal static @string Close(this myFile f) { return "closed:"u8 + f.data; }

internal static partial @string useCloser(Closer c) { return c.Close(); }
internal static partial @string useReadCloser(ReadCloser rc) { return rc.Read() + ","u8 + rc.Close(); }

internal static void main() {
    var f = new myFile(data: "x");
    fmt.Println(useCloser(f));
    fmt.Println(useReadCloser(f));
}

} // end main_package
