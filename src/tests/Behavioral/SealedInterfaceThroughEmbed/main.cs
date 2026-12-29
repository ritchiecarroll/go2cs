global using alias = go.main_package.byValue;

namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using lib = SealedInterfaceThroughEmbed.lib_package;
using mid = SealedInterfaceThroughEmbed.mid_package;
using SealedInterfaceThroughEmbed;

partial class main_package {

partial struct byValue {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
}
partial struct byPointer {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.V> V;
}
partial struct counting {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Counter Counter;
}
partial struct sharing {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.Counter> Counter;
}
partial struct deep {
    /*embed*/ internal byValue byValue;
}
partial struct throughMid {
    /*embed*/ public SealedInterfaceThroughEmbed.mid_package.Mid Mid;
}
partial struct throughHidden {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Holder Holder;
}
partial struct renamed /*byValue*/;

// Go method set entry for 'renamed.Decode()', which byValue promotes from an embedded field; renamed is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Decode(this renamed recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<renamed, byValue>(ref recvᴛ).V.Decode();

partial struct Exported {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
}

public static @string Decode(this Exported _) { return "own decode"; }
internal static @string seal(this Exported _) { return "own seal"; }

partial struct wrongDecode {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
}

internal static nint Decode(this wrongDecode _) { return 1; }

partial struct server {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.M M;
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
    /*embed*/ internal error error;
}

partial struct marked {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.M M;
}
partial struct markedAgain /*marked*/;

partial struct box<T> {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
    internal T value;
}

partial interface Mine :
    lib.Sealed
{
    nint Extra();
}

partial struct extra {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
}

internal static nint Extra(this ref extra _) { return 7; }

partial struct twice {
    /*embed*/ internal byValue byValue;
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
}
partial struct twiceDeep {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.V> V;
    /*embed*/ internal deep deep;
}
partial struct counterFirst {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Counter Counter;
    /*embed*/ internal throughHidden throughHidden;
}

partial struct text {
}

internal static @string Decode(this text _) { return "text decode"; }

partial struct mixed {
    /*embed*/ internal text text;
    /*embed*/ internal byValue byValue;
}

partial struct textBelow {
    /*embed*/ internal text text;
}
partial struct overText {
    /*embed*/ internal textBelow textBelow;
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
}

partial struct noText {
    /*embed*/ internal text text;
    /*embed*/ internal otherText otherText;
}
partial struct otherText {
}

internal static @string Decode(this otherText _) { return "other text"; }

partial struct twoPointers {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.Holder> Holder;
    /*embed*/ internal noText noText;
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.V> V;
}
partial struct counterPointer {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.Counter> Counter;
    /*embed*/ internal noText noText;
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.Holder> Holder;
}

partial struct besideInterface {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.DecodesBelow DecodesBelow;
    /*embed*/ internal byValue byValue;
}

// Go method set entry for the promoted 'byValue.Decode()'
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this besideInterface recvᴛ) => recvᴛ.byValue.Decode();
partial struct twiceAgain /*twice*/;

// Go method set entry for 'twiceAgain.Decode()', which twice promotes from an embedded field; twiceAgain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Decode(this twiceAgain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<twiceAgain, twice>(ref recvᴛ).V.Decode();
partial struct mixedAgain /*mixed*/;

// Go method set entry for 'mixedAgain.Decode()', which mixed promotes from an embedded field; mixedAgain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Decode(this mixedAgain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<mixedAgain, mixed>(ref recvᴛ).text.Decode();
partial struct twiceMid {
    /*embed*/ public SealedInterfaceThroughEmbed.mid_package.Twice Twice;
}

partial struct sibling {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
}
partial struct tied {
    /*embed*/ internal byValue byValue;
    /*embed*/ internal sibling sibling;
}
partial struct twiceBox<T> {
    /*embed*/ internal byValue byValue;
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
    internal T value;
}
partial struct counterBox<T> {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Counter Counter;
    internal T value;
}

partial struct plain {
    public @string Name;
}

internal static void show(@string name, any value) {
    var (_, here) = value._<lib.Sealed>(ᐧ);
    var (_, mine) = value._<Mine>(ᐧ);
    fmt.Printf("%s: %s | %s | %t %t %t\n"u8, name, lib.IsSealed(value), lib.Kind(value), mid.IsSealed(value), here, mine);
}

internal partial struct main_local /*dyn*/ {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.V V;
}

internal static partial void main() {
    ref var v = ref heap<lib.V>(new lib.V(Name: "v"), out var Ꮡv);

    show("V", v);
    show("byValue", new byValue(v));
    show("*byValue", Ꮡ(new byValue(v)));
    show("byPointer", new byPointer(Ꮡv));
    show("*byPointer", Ꮡ(new byPointer(Ꮡv)));
    show("counting", new counting());

    var counted = Ꮡ(new counting());
    show("*counting", counted.OrTypedNil());
    fmt.Println(counted.Count);

    var shared = Ꮡ(new lib.Counter());
    show("sharing", new sharing(shared));
    show("*sharing", Ꮡ(new sharing(shared)));
    fmt.Println(shared.Count);

    show("deep", new deep(new byValue(v)));
    show("throughMid", new throughMid(new mid.Mid(V: v)));
    show("*throughMid", Ꮡ(new throughMid(new mid.Mid(V: v))));
    show("throughHidden", new throughHidden(lib.NewHolder("hidden")));
    show("renamed", new renamed(new byValue(v)));
    show("alias", new alias(v));

    ref var own = ref heap<Exported>(new Exported(v), out var Ꮡown);
    show("Exported", own);
    show("*Exported", Ꮡown);
    fmt.Println(own.seal());

    show("wrongDecode", new wrongDecode(v));
    var evalᴛ1 = errors.New("e");
    show("server", new server(V: v, error: evalᴛ1));
    show("*server", Ꮡ(new server(V: v)));
    show("marked", new marked());
    show("*marked", Ꮡ(new marked()));
    show("markedAgain", new markedAgain(new marked()));
    show("box", new box<nint>(V: v, value: 1));
    show("*box", Ꮡ(new box<@string>(V: v, value: "s")));

    var low = new lib.V(Name: "low");
    show("twice", new twice(new byValue(low), v));
    show("*twice", Ꮡ(new twice(new byValue(low), v)));
    show("twiceDeep", new twiceDeep(Ꮡv, new deep(new byValue(low))));
    show("*twiceDeep", Ꮡ(new twiceDeep(Ꮡv, new deep(new byValue(low)))));
    show("counterFirst", new counterFirst());
    var first = Ꮡ(new counterFirst(throughHidden: new throughHidden(lib.NewHolder("low"))));
    show("*counterFirst", first.OrTypedNil());
    fmt.Println(first.Count);
    show("mixed", new mixed(byValue: new byValue(v)));
    show("*mixed", Ꮡ(new mixed(byValue: new byValue(v))));
    show("overText", new overText(V: v));
    show("*overText", Ꮡ(new overText(V: v)));
    var beside = new besideInterface(byValue: new byValue(v));
    fmt.Println(beside.Name, beside.byValue.V.Decode());

    ref var holder = ref heap<lib.Holder>(lib.NewHolder("holder"), out var Ꮡholder);
    show("twoPointers", new twoPointers(Holder: Ꮡholder, V: Ꮡv));
    show("*twoPointers", Ꮡ(new twoPointers(Holder: Ꮡholder, V: Ꮡv)));
    show("counterPointer", new counterPointer(Counter: Ꮡ(new lib.Counter()), Holder: Ꮡholder));
    show("*counterPointer", Ꮡ(new counterPointer(Counter: Ꮡ(new lib.Counter()), Holder: Ꮡholder)));
    show("twiceAgain", new twiceAgain(new twice(new byValue(low), v)));
    show("*twiceAgain", Ꮡ(new twiceAgain(new twice(new byValue(low), v))));
    show("mixedAgain", new mixedAgain(new mixed(byValue: new byValue(v))));
    show("mid.Twice", new mid.Twice(V: v));
    show("*mid.Twice", Ꮡ(new mid.Twice(V: v)));
    show("twiceMid", new twiceMid(new mid.Twice(V: v)));
    show("tied", new tied(new byValue(v), new sibling(v)));
    show("*tied", Ꮡ(new tied(new byValue(v), new sibling(v))));
    show("twiceBox", new twiceBox<nint>(byValue: new byValue(low), V: v));
    show("*twiceBox", Ꮡ(new twiceBox<nint>(byValue: new byValue(low), V: v)));
    show("counterBox", new counterBox<nint>());
    show("*counterBox", Ꮡ(new counterBox<nint>()));
    show("*counterBox again", Ꮡ(new counterBox<@string>()));

    show("extra", new extra(v));
    show("*extra", Ꮡ(new extra(v)));
    show("plain", new plain("p"));
    show("nil", default);
    show("local", new main_local(v));
    show("*local", Ꮡ(new main_local(v)));

    var @sealed = reflect.TypeFor<lib.Sealed>();
    fmt.Println(reflect.TypeFor<byValue>().Implements(@sealed), reflect.TypeFor<counting>().Implements(@sealed), reflect.TypeFor<ж<counting>>().Implements(@sealed), reflect.TypeFor<plain>().Implements(@sealed));

    var (_, isSealed) = reflect.TypeAssert<lib.Sealed>(reflect.ValueOf(Ꮡ(new counting())));
    var (_, isOther) = reflect.TypeAssert<lib.Other>(reflect.ValueOf(Ꮡ(new counting())));
    fmt.Println(isSealed, isOther);

    behindField(v);
    keywordMethods();
    unnamed(v);
}

partial struct gated<T> {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Gate Gate;
    internal T value;
}
partial struct inHall {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.Hall> Hall;
}
partial struct belowHall {
    /*embed*/ internal inHall inHall;
}

internal static void keywordMethods() {
    ref var door = ref heap<lib.Door>(new lib.Door(Label: "door"), out var Ꮡdoor);
    ref var first = ref heap<gated<nint>>(new gated<nint>(door, 1), out var Ꮡfirst);
    ref var second = ref heap<inHall>(new inHall(Ꮡ(new lib.Hall(Gate: door))), out var Ꮡsecond);
    ref var third = ref heap<belowHall>(new belowHall(second), out var Ꮡthird);
    fmt.Println(lib.Lock(first), lib.Lock(new gatedжGate<nint>(Ꮡfirst)), lib.Lock(second), lib.Lock(new inHallжGate(Ꮡsecond)), lib.Lock(third), lib.Lock(new belowHallжGate(Ꮡthird)));
}

} // end main_package
