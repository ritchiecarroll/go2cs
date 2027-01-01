namespace go;

using fmt = fmt_package;
using lib = SealedInterfaceThroughEmbed.lib_package;
using mid = SealedInterfaceThroughEmbed.mid_package;
using SealedInterfaceThroughEmbed;

partial class main_package {

partial struct ownHidden {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.HiddenBox HiddenBox;
}
partial struct ownHiddenPointer {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.HiddenBox> HiddenBox;
}
partial struct ownGeneric<T> {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.GenericBox<T> GenericBox;
}
partial struct ownField {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.FieldBox FieldBox;
}

// Go method set entry for the promoted 'FieldBox.Decode()' - selected through an interface embedded
// below a struct embed of ownField; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this ownField recvᴛ) => recvᴛ.FieldBox.Decode();
partial struct ownUnnamed {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.UnnamedBox UnnamedBox;
}

// Go method set entry for the promoted 'UnnamedBox.Decode()'
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this ownUnnamed recvᴛ) => recvᴛ.UnnamedBox.Decode();
partial struct ownBelow {
    /*embed*/ internal ownHidden ownHidden;
}

partial struct ownMid {
    /*embed*/ public SealedInterfaceThroughEmbed.mid_package.SealedBox SealedBox;
}

internal static @string seal(this ownHidden _) { return "own hidden"; }
internal static @string seal(this ref ownHiddenPointer _) { return "own hidden pointer"; }
internal static @string seal<T>(this ownGeneric<T> _) { return "own generic"; }
internal static @string seal(this ownField _) { return "own field"; }
internal static @string seal(this ownUnnamed _) { return "own unnamed"; }
internal static @string seal(this ownMid _) { return "own mid"; }

partial interface sealer {
    @string seal();
}

partial struct overMid {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.mid_package.OpenBox> OpenBox;
}
partial struct overMidValue {
    /*embed*/ public SealedInterfaceThroughEmbed.mid_package.OpenBox OpenBox;
}
partial struct overOverMid {
    /*embed*/ internal overMid overMid;
}
partial struct overOverMidPointer {
    /*embed*/ internal ж<overMid> overMid;
}
partial struct overMidBeside {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.mid_package.OpenBox> OpenBox;
    /*embed*/ internal text text;
}

// Go method set entry for the promoted 'Sealed.seal()' - selected through an interface embedded
// below a struct embed of overMidBeside; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this overMidBeside recvᴛ) => recvᴛ.Sealed.seal();
partial struct overMidBox<T> {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.mid_package.OpenBox> OpenBox;
    internal T value;
}

internal static partial void throughMidBox(lib.V v) {
    var box = Ꮡ(new mid.OpenBox(Sealed: v));
    ref var below = ref heap<overMid>(new overMid(box), out var Ꮡbelow);
    ref var value = ref heap<overMidValue>(new overMidValue(box.Value), out var Ꮡvalue);
    ref var third = ref heap<overOverMid>(new overOverMid(below), out var Ꮡthird);
    ref var pointer = ref heap<overOverMidPointer>(new overOverMidPointer(Ꮡbelow), out var Ꮡpointer);
    ref var generic = ref heap<overMidBox<nint>>(new overMidBox<nint>(box, 1), out var Ꮡgeneric);

    foreach (var (i, @sealed) in range(slice<lib.Sealed>([new mid_OpenBoxжSealed(box), box.Value, below, new overMidжSealed(Ꮡbelow), value, new overMidValueжSealed(Ꮡvalue), third, new overOverMidжSealed(Ꮡthird), pointer, new overOverMidPointerжSealed(Ꮡpointer), generic, new overMidBoxжSealed<nint>(Ꮡgeneric)]))) {
        fmt.Println(i, @sealed.Decode(), "|", lib.IsSealed(@sealed), "|", mid.IsSealed(@sealed));
    }

    var (_, ok) = ((any)new overMidBeside(box, new text()))._<lib.Sealed>(ᐧ);
    fmt.Println(ok, lib.IsSealed(new overMidBeside(box, new text())), lib.IsSealed(Ꮡ(new overMidBeside(box, new text()))));
}

internal static partial void besideHidden(lib.V v) {
    ref var box = ref heap<lib.HiddenBox>(lib.NewHiddenBox(v), out var Ꮡbox);
    ref var hidden = ref heap<ownHidden>(new ownHidden(box), out var Ꮡhidden);
    var pointer = Ꮡ(new ownHiddenPointer(Ꮡbox));
    ref var generic = ref heap<ownGeneric<nint>>(new ownGeneric<nint>(lib.NewGenericBox<nint>(v, 1)), out var Ꮡgeneric);
    ref var field = ref heap<ownField>(new ownField(lib.NewFieldBox(v)), out var Ꮡfield);
    ref var unnamed = ref heap<ownUnnamed>(new ownUnnamed(lib.NewUnnamedBox(v)), out var Ꮡunnamed);
    var below = new ownBelow(hidden);
    ref var third = ref heap<ownMid>(new ownMid(mid.NewSealedBox(v)), out var Ꮡthird);

    show("ownHidden", hidden);
    show("*ownHidden", Ꮡhidden);
    show("ownHiddenPointer", pointer.Value);
    show("*ownHiddenPointer", pointer.OrTypedNil());
    show("ownGeneric", generic);
    show("*ownGeneric", Ꮡgeneric);
    show("ownField", field);
    show("ownUnnamed", unnamed);
    show("*ownUnnamed", Ꮡunnamed);
    show("ownBelow", below);
    show("ownMid", third);
    show("*ownMid", Ꮡthird);

    foreach (var (_, @sealed) in range(slice<lib.Sealed>([hidden, new ownHiddenжSealed(Ꮡhidden), pointer.Value, new ownHiddenPointerжSealed(pointer), generic, new ownGenericжSealed<nint>(Ꮡgeneric), field, new ownFieldжSealed(Ꮡfield), unnamed, new ownUnnamedжSealed(Ꮡunnamed), below, third, new ownMidжSealed(Ꮡthird)]))) {
        var (own, ok) = @sealed._<sealer>(ᐧ);

        if (!ok) {
            fmt.Println(lib.IsSealed(@sealed), "| none");
            continue;
        }

        fmt.Println(lib.IsSealed(@sealed), "|", own.seal());
    }

    fmt.Println(use(hidden), use(Ꮡhidden), use(generic), use(field), use(unnamed));

    throughMidBox(v);
}

} // end main_package
