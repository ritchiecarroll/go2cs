namespace go;

using fmt = fmt_package;
using @base = UnnamedConstraintParameter.base_package;
using lib = UnnamedConstraintParameter.lib_package;
using mid = UnnamedConstraintParameter.mid_package;
using System.Runtime.CompilerServices;
using UnnamedConstraintParameter;

partial class main_package {

partial struct EmbA<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.Tag Tag;
    public E ΔE;
}
partial struct EmbB<E> {
    /*embed*/ public ж<UnnamedConstraintParameter.base_package.PTag> PTag;
    public E ΔE;
}
partial struct EmbC<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.G<E> G;
}
partial struct EmbD<E> {
    /*embed*/ public ж<UnnamedConstraintParameter.base_package.PG<E>> PG;
}
partial struct EmbF<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.Namer Namer;
    public E ΔE;
}
partial struct EmbG<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.Deep Deep;
    public E ΔE;
}
partial struct EmbH<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.PTag PTag;
    public E ΔE;
}
partial struct EmbI<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.Num Num;
    public E ΔE;
}
partial struct EmbJ<E> {
    /*embed*/ public EmbA<E> EmbA;
}

internal static partial void @try(Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println("panic", e);
        }
    }, ref ᒐ);
    fmt.Println(f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void embeds() {
    ref var t = ref heap<@base.Tag>(new @base.Tag(S: "t"), out var Ꮡt);
    var pt = Ꮡ(new @base.PTag(S: "pt"));
    var tʗ1 = t;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func1")] () => lib.NameOf<EmbA<nint>, @string, lib.MarkerΔshapeDyn<EmbA<nint>, @string>>(new EmbA<nint>(tʗ1, 1), (@string)"s"));
    var ptʗ1 = pt;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func2")] () => lib.NameOf<EmbB<nint>, @string, lib.MarkerΔshapeDyn<EmbB<nint>, @string>>(new EmbB<nint>(ptʗ1, 1), (@string)"s"));
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func3")] () => lib.NameOf<EmbC<nint>, @string, lib.MarkerΔshapeDyn<EmbC<nint>, @string>>(new EmbC<nint>(new @base.G<nint>(1)), (@string)"s"));
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func4")] () => lib.NameOf<EmbD<nint>, @string, lib.MarkerΔshapeDyn<EmbD<nint>, @string>>(new EmbD<nint>(Ꮡ(new @base.PG<nint>(1))), (@string)"s"));
    var tʗ2 = t;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func5")] () => lib.NameOf<EmbF<nint>, @string, lib.MarkerΔshapeDyn<EmbF<nint>, @string>>(new EmbF<nint>(new base_TagᴠNamer(tʗ2), 1), (@string)"s"));
    var tʗ3 = t;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func6")] () => lib.NameOf<EmbG<nint>, @string, lib.MarkerΔshapeDyn<EmbG<nint>, @string>>(new EmbG<nint>(new @base.Deep(tʗ3), 1), (@string)"s"));
    var ptʗ2 = pt;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func7")] () => lib.NameOf<ж<EmbH<nint>>, @string, lib.MarkerΔshapeDyn<ж<EmbH<nint>>, @string>>(Ꮡ(new EmbH<nint>(ptʗ2.Value, 1)), (@string)"s"));
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func8")] () => lib.NameOf<EmbI<nint>, @string, lib.MarkerΔshapeDyn<EmbI<nint>, @string>>(new EmbI<nint>(4, 1), (@string)"s"));
    var tʗ4 = t;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func9")] () => lib.NameOf<EmbJ<nint>, @string, lib.MarkerΔshapeDyn<EmbJ<nint>, @string>>(new EmbJ<nint>(new EmbA<nint>(tʗ4, 1)), (@string)"s"));
    var tʗ5 = t;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func10")] () => lib.NameOf<mid.Far<nint>, @string, lib.MarkerΔshapeDyn<mid.Far<nint>, @string>>(new mid.Far<nint>(tʗ5, 1), (@string)"s"));
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func11")] () => lib.NameOf<mid.FarG<nint>, @string, lib.MarkerΔshapeDyn<mid.FarG<nint>, @string>>(new mid.FarG<nint>(new @base.G<nint>(1)), (@string)"s"));
    var tʗ6 = t;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func12")] () => lib.NameOf<mid.FarN<nint>, @string, lib.MarkerΔshapeDyn<mid.FarN<nint>, @string>>(new mid.FarN<nint>(new base_TagᴠNamer(tʗ6), 1), (@string)"s"));
    var tʗ7 = t;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func13")] () => lib.NameOf<ж<EmbA<nint>>, @string, lib.MarkerΔshapeDyn<ж<EmbA<nint>>, @string>>(Ꮡ(new EmbA<nint>(tʗ7, 1)), (@string)"s"));
    var ptʗ3 = pt;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func14")] () => lib.NameOf<ж<EmbB<nint>>, @string, lib.MarkerΔshapeDyn<ж<EmbB<nint>>, @string>>(Ꮡ(new EmbB<nint>(ptʗ3, 1)), (@string)"s"));
    var tʗ8 = t;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func15")] () => lib.NameOf<ж<EmbF<nint>>, @string, lib.MarkerΔshapeDyn<ж<EmbF<nint>>, @string>>(Ꮡ(new EmbF<nint>(new base_TagᴠNamer(tʗ8), 1)), (@string)"s"));
    var tʗ9 = t;
    @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("embeds.func16")] () => lib.NameOf<ж<mid.Far<nint>>, @string, lib.MarkerΔshapeDyn<ж<mid.Far<nint>>, @string>>(Ꮡ(new mid.Far<nint>(tʗ9, 1)), (@string)"s"));

    ref var f = ref heap<HidF<nint>>(new HidF<nint>(@base.NewHid("f"), 1), out var Ꮡf);
    ref var l = ref heap<HidL<nint>>(new HidL<nint>(@base.NewLow("l"), 1), out var Ꮡl);
    ref var p = ref heap<HidP<nint>>(new HidP<nint>(@base.NewPLow("p"), 1), out var Ꮡp);
    ref var m = ref heap<HidM>(new HidM(@base.NewHid("m")), out var Ꮡm);
    fmt.Println(NameOf<HidF<nint>, @string, MarkerΔshapeDyn<HidF<nint>, @string>>(f, (@string)"s"), NameOf<HidL<nint>, @string, MarkerΔshapeDyn<HidL<nint>, @string>>(l, (@string)"s"), NameOf<HidP<nint>, @string, MarkerΔshapeDyn<HidP<nint>, @string>>(p, (@string)"s"), NameOf<HidM, @string, MarkerΔshapeOf<HidM, @string>>(m, (@string)"s"));
    fmt.Println(lib.NameOf<HidF<nint>, nint, lib.MarkerΔshapeDyn<HidF<nint>, nint>>(f, 1), lib.NameOf<ж<HidF<nint>>, nint, lib.MarkerΔshapeDyn<ж<HidF<nint>>, nint>>(Ꮡf, 1), NameOf<ж<HidF<nint>>, nint, MarkerΔshapeDyn<ж<HidF<nint>>, nint>>(Ꮡf, 1), lib.NameOf<HidL<nint>, nint, lib.MarkerΔshapeDyn<HidL<nint>, nint>>(l, 1), lib.NameOf<HidP<nint>, nint, lib.MarkerΔshapeDyn<HidP<nint>, nint>>(p, 1), lib.NameOf<HidM, nint, lib.MarkerΔshapeDyn<HidM, nint>>(m, 1));
    fmt.Println(lib.NameOf<HidL<nint>, @string, lib.MarkerΔshapeDyn<HidL<nint>, @string>>(l, (@string)"s"), lib.NameOf<HidP<nint>, @string, lib.MarkerΔshapeDyn<HidP<nint>, @string>>(p, (@string)"s"), lib.NameOf<HidM, @string, lib.MarkerΔshapeDyn<HidM, @string>>(m, (@string)"s"), lib.NameOf<ж<HidL<nint>>, nint, lib.MarkerΔshapeDyn<ж<HidL<nint>>, nint>>(Ꮡl, 1), lib.NameOf<ж<HidP<nint>>, @string, lib.MarkerΔshapeDyn<ж<HidP<nint>>, @string>>(Ꮡp, (@string)"s"), lib.NameOf<ж<HidM>, nint, lib.MarkerΔshapeDyn<ж<HidM>, nint>>(Ꮡm, 1));
    ref var mf = ref heap<mid.FarHid<nint>>(new mid.FarHid<nint>(@base.NewHid("mf"), 1), out var Ꮡmf);
    ref var ml = ref heap<mid.FarLow<nint>>(new mid.FarLow<nint>(@base.NewLow("ml"), 1), out var Ꮡml);
    ref var ff = ref heap<mid.FarFar<nint>>(new mid.FarFar<nint>(mf), out var Ꮡff);
    fmt.Println(lib.NameOf<mid.FarHid<nint>, nint, lib.MarkerΔshapeDyn<mid.FarHid<nint>, nint>>(mf, 1), lib.NameOf<mid.FarHid<nint>, @string, lib.MarkerΔshapeDyn<mid.FarHid<nint>, @string>>(mf, (@string)"s"), lib.NameOf<ж<mid.FarHid<nint>>, @string, lib.MarkerΔshapeDyn<ж<mid.FarHid<nint>>, @string>>(Ꮡmf, (@string)"s"), NameOf<mid.FarHid<nint>, nint, midꓸFarHidᴠMarkerΔshape<nint, nint>>(mf, 1), NameOf<ж<mid.FarHid<nint>>, @string, MarkerΔshapeDyn<ж<mid.FarHid<nint>>, @string>>(Ꮡmf, (@string)"s"));
    fmt.Println(lib.NameOf<mid.FarLow<nint>, nint, lib.MarkerΔshapeDyn<mid.FarLow<nint>, nint>>(ml, 1), lib.NameOf<mid.FarLow<nint>, @string, lib.MarkerΔshapeDyn<mid.FarLow<nint>, @string>>(ml, (@string)"s"), lib.NameOf<ж<mid.FarLow<nint>>, @string, lib.MarkerΔshapeDyn<ж<mid.FarLow<nint>>, @string>>(Ꮡml, (@string)"s"), NameOf<mid.FarLow<nint>, nint, midꓸFarLowᴠMarkerΔshape<nint, nint>>(ml, 1), NameOf<ж<mid.FarLow<nint>>, @string, MarkerΔshapeDyn<ж<mid.FarLow<nint>>, @string>>(Ꮡml, (@string)"s"));
    fmt.Println(lib.NameOf<mid.FarFar<nint>, nint, lib.MarkerΔshapeDyn<mid.FarFar<nint>, nint>>(ff, 1), lib.NameOf<ж<mid.FarFar<nint>>, @string, lib.MarkerΔshapeDyn<ж<mid.FarFar<nint>>, @string>>(Ꮡff, (@string)"s"), lib.New<mid.FarFar<nint>, nint, lib.MarkerΔshapeDyn<mid.FarFar<nint>, nint>>(ff, (nint)1).Say(), lib.New<ж<mid.FarFar<nint>>, nint, lib.MarkerΔshapeDyn<ж<mid.FarFar<nint>>, nint>>(Ꮡff, (nint)1).Say());
}

partial struct HidF<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.Hid Hid;
    public E ΔE;
}

// Go method set entry for the promoted 'Hid.Name()'
[global::go.GoPromoted(Depth = 2)] public static @string Name<E>(this HidF<E> recvᴛ) => recvᴛ.Hid.Name();
partial struct HidL<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.Low Low;
    public E ΔE;
}
partial struct HidP<E> {
    /*embed*/ public UnnamedConstraintParameter.base_package.PLow PLow;
    public E ΔE;
}
partial struct HidM {
    /*embed*/ public UnnamedConstraintParameter.base_package.Hid Hid;
}

// Go method set entry for the promoted 'Hid.Name()'
[global::go.GoPromoted(Depth = 2)] public static @string Name(this HidM recvᴛ) => recvᴛ.Hid.Name();

} // end main_package
