namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Writer {
    @string Write();
}
partial interface Converter {
    @string Convert();
}

partial interface Both :
    Writer,
    Converter
{
}

partial struct convertFailer {
}

internal static @string Convert(this convertFailer _) { return "convert unsupported"; }

partial struct writeFailer {
}

internal static @string Write(this writeFailer _) { return "write unsupported"; }

partial struct writeWrapper {
    /*embed*/ internal convertFailer convertFailer;
    /*embed*/ public Writer Writer;
}

partial struct convertWrapper {
    /*embed*/ internal writeFailer writeFailer;
    /*embed*/ public Converter Converter;
}

partial struct w {
    internal @string s;
}

internal static @string Write(this w x) { return "written "u8 + x.s; }

partial struct c {
}

internal static @string Convert(this c _) { return "converted"; }

internal static partial @string use(Both b) { return b.Write() + " / "u8 + b.Convert(); }

internal static partial void main() {
    Both b = new writeWrapper(Writer: new w("value"));
    fmt.Println("value:", use(b));

    b = new writeWrapperжBoth(Ꮡ(new writeWrapper(Writer: new w("pointer"))));
    fmt.Println("pointer:", use(b));

    fmt.Println("other side:", use(new convertWrapper(Converter: new c())), "|", use(new convertWrapperжBoth(Ꮡ(new convertWrapper(Converter: new c())))));

    var ww = Ꮡ(new writeWrapper(Writer: new w("before")));
    Both bv = ww.Value;
    Both bp = new writeWrapperжBoth(ww);
    ww.Writer = new w("after");
    fmt.Println("after a store:", bv.Write(), "|", bp.Write());
}

} // end main_package
