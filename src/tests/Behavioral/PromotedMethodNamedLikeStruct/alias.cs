global using alias = go.PromotedMethodNamedLikeStruct.noop_package.ReadWriter;

namespace go;

using bytes = bytes_package;
using fmt = fmt_package;
using Δio = io_package;
using noop = PromotedMethodNamedLikeStruct.noop_package;
using PromotedMethodNamedLikeStruct;

partial class main_package {

partial struct writes {
}

internal static (nint, error) Write(this writes _, slice<byte> p) { return (100 + len(p), default); }

partial struct deeper {
    /*embed*/ public PromotedMethodNamedLikeStruct.noop_package.Other Other;
}

// Go method set entry for the promoted 'ReadWriter.Read()' - selected through an interface embedded
// below a struct embed of deeper; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static (nint, error) Read(this deeper recvᴛ, slice<byte> p) => recvᴛ.ReadWriter.Read(p);

internal static (nint, error) Write(this deeper _, slice<byte> p) { return (200 + len(p), default); }

partial struct nearOnly {
    /*embed*/ internal alias alias;
    /*embed*/ internal writes writes;
}

// Go method set entry for the promoted 'ΔReadWriter.Read()' - selected through an interface embedded
// below a struct embed of nearOnly; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static (nint, error) Read(this nearOnly recvᴛ, slice<byte> p) => recvᴛ.ΔReadWriter.Read(p);
partial struct nearAndDeep {
    /*embed*/ internal alias alias;
    /*embed*/ internal deeper deeper;
}

// Go method set entry for the promoted 'ΔReadWriter.Read()' - selected through an interface embedded
// below a struct embed of nearAndDeep; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static (nint, error) Read(this nearAndDeep recvᴛ, slice<byte> p) => recvᴛ.ΔReadWriter.Read(p);
partial struct nearByPointer {
    /*embed*/ internal ж<alias> alias;
    /*embed*/ internal deeper deeper;
}

// Go method set entry for the promoted 'ΔReadWriter.Read()' - selected through an interface embedded
// below a struct embed of nearByPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static (nint, error) Read(this nearByPointer recvᴛ, slice<byte> p) => recvᴛ.ΔReadWriter.Read(p);
partial struct byName {
    /*embed*/ public PromotedMethodNamedLikeStruct.noop_package.ReadWriter ReadWriter;
    /*embed*/ internal deeper deeper;
}

// Go method set entry for the promoted 'ReadWriter.Read()' - selected through an interface embedded
// below a struct embed of byName; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static (nint, error) Read(this byName recvᴛ, slice<byte> p) => recvᴛ.ReadWriter.Read(p);
partial struct below {
    /*embed*/ internal nearAndDeep nearAndDeep;
}

// Go method set entry for the promoted 'ΔReadWriter.Read()' - selected through an interface embedded
// below a struct embed of below; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static (nint, error) Read(this below recvᴛ, slice<byte> p) => recvᴛ.ΔReadWriter.Read(p);

internal static partial void aliased() {
    [GoFunc("aliased.func1")] alias near() => new alias(ΔReadWriter: new bytes_BufferжReadWriter(bytes.NewBufferString("near near")));
    [GoFunc("aliased.func2")] deeper deep() => new deeper(new noop.Other(ReadWriter: new bytes_BufferжReadWriter(bytes.NewBufferString("deep deep"))));
    ref var n = ref heap<alias>(near(), out var Ꮡn);

    foreach (var (_, v) in range(slice<any>([new nearOnly(alias: near()), new nearAndDeep(near(), deep()), new nearByPointer(Ꮡn, deep()), new byName(near(), deep()), new below(new nearAndDeep(near(), deep()))]))) {
        var p = new slice<byte>(5);
        var (_, reads) = v._<Δio.Reader>(ᐧ);
        var (w, writes) = v._<Δio.Writer>(ᐧ);
        var (c, _) = w.Write(p);
        v._<Δio.Reader>().Read(p);
        fmt.Printf("%T %v %v %d %q"u8, v, reads, writes, c, p);

        switch (v.type()) {
        case nearOnly x: {
            x.Read(p);
            break;
        }
        case nearAndDeep x: {
            x.Read(p);
            break;
        }
        case nearByPointer x: {
            x.Read(p);
            break;
        }
        case byName x: {
            x.Read(p);
            break;
        }
        case below x: {
            x.Read(p);
            break;
        }}
        fmt.Printf(" %q\n"u8, p[..4]);
    }
}

} // end main_package
