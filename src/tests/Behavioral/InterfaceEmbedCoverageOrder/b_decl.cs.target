namespace go;

using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;

partial class main_package {

partial interface localRC :
    Δio.Reader,
    Δio.Closer
{
}

partial interface deepRC :
    localRC
{
    @string Name();
}

partial interface lookalike :
    Δio.Reader
{
    @string Name();
}

partial struct nopRWC {
    /*embed*/ public ж<strings_package.Reader> Reader;
    internal @string name;
}

internal static (nint, error) Write(this nopRWC _, slice<byte> p) { return (len(p), default); }
internal static error Close(this nopRWC _) { return default; }
internal static @string Name(this nopRWC n) { return n.name; }

internal static Δio.ReadWriteCloser asRWC(nopRWC c) { return c; }

internal static @string read(Δio.Reader r) {
    var (b, _) = Δio.ReadAll(r);
    return (@string)b;
}

internal static void main() {
    fmt.Println(read(foreignAsReader(asRWC(new nopRWC(strings.NewReader("foreign"), "f")))));
    fmt.Println(read(localAsReader(new nopRWC(strings.NewReader("local"), "l"))));
    var d = new nopRWC(strings.NewReader("deep"), "d");
    fmt.Println(read(deepAsReader(d)), deepAsCloser(d).Close() == nil);
    fmt.Println(read(lookalikeAsReader(new nopRWC(strings.NewReader("lookalike"), "k"))));

    Δio.Reader r = localAsReader(d);
    var (_, same) = r._<nopRWC>(ᐧ);
    fmt.Println("dynamic type kept:", same);
}

} // end main_package
