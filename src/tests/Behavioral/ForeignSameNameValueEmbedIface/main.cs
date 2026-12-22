namespace go;

using fmt = fmt_package;
using Δio = io_package;
using nflib = ForeignSameNameValueEmbedIface.nflib_package;
using snvlib = ForeignSameNameValueEmbedIface.snvlib_package;
using ForeignSameNameValueEmbedIface;

partial class main_package {

internal static void emit(Δio.Writer w, @string s) { fmt.Fprintf(w, "<%s>"u8, s); }

internal static partial void main() {
    var b = @new<snvlib.Buffer>();
    Δio.Writer w = new snvlib_BufferжWriter(b);
    emit(w, "one");
    emit(new snvlib_BufferжWriter(b), "two");
    b.Tmp[0] = (byte)'x';
    fmt.Println(b.of(snvlib.Buffer.ᏑΔBuffer).String(), b.of(snvlib.Buffer.ᏑΔBuffer).Len(), (@string)(b.Tmp[..1]));

    Δio.Reader r = new snvlib_BufferжReader(b);
    var p = new slice<byte>(5);
    var (n, err) = r.Read(p);
    var evalᴛ1 = p.slice(0, n);
    var evalᴛ2 = b.of(snvlib.Buffer.ᏑΔBuffer).Len();
    fmt.Println(n, err, (@string)(evalᴛ1), evalᴛ2);

    var c = @new<snvlib.Buf>();
    emit(new snvlib_BufжWriter(c), "control");
    fmt.Println(c.of(snvlib.Buf.ᏑBuffer).String());

    var nb = @new<nflib.Buffer>();
    Δio.Writer nw = new nflib_BufferжWriter(nb);
    nw.Write(slice<byte>("abc"u8));
    var (i, k) = nb.Counts();
    fmt.Println("inner", i, "named", k);

    var no = @new<nflib.Outer>();
    Δio.Writer ow = new nflib_OuterжWriter(no);
    ow.Write(slice<byte>("abcd"u8));
    (i, k) = no.Counts();
    fmt.Println("inner", i, "named", k);
}

} // end main_package
