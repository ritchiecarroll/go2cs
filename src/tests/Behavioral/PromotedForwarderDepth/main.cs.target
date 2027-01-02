namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = PromotedForwarderDepth.lib_package;
using PromotedForwarderDepth;

partial class main_package {

partial interface Plain {
    @string Decode();
    nint Take();
}

partial struct V {
    public @string Name;
}

public static @string Decode(this V v) { return "V.Decode "u8 + v.Name; }
public static nint Take(this V v) { return len(v.Name); }

partial struct wrap {
    /*embed*/ public Plain Plain;
}

internal static nint Take(this wrap _) { return 90; }

partial struct ptrWrap {
    /*embed*/ public Plain Plain;
}

// Go method set entry for the promoted 'Plain.Decode()' - provided ONLY by the embedded
// interface field in *ptrWrap's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static @string Decode(this ptrWrap recvᴛ) => recvᴛ.Plain.Decode();

internal static nint Take(this ref ptrWrap _) { return 91; }

partial struct middle {
    /*embed*/ internal wrap wrap;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of middle; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this middle recvᴛ) => recvᴛ.Plain.Decode();
partial struct third {
    /*embed*/ internal middle middle;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of third; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this third recvᴛ) => recvᴛ.Plain.Decode();
partial struct fourth {
    /*embed*/ internal third third;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of fourth; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 4)] internal static @string Decode(this fourth recvᴛ) => recvᴛ.Plain.Decode();

partial struct v1 {
    /*embed*/ public V V;
}
partial struct v2 {
    /*embed*/ internal v1 v1;
}
partial struct v3 {
    /*embed*/ internal v2 v2;
}
partial struct v4 {
    /*embed*/ internal v3 v3;
}

partial struct above {
    /*embed*/ internal middle middle;
    /*embed*/ public V V;
}
partial struct aboveByOne {
    /*embed*/ internal middle middle;
    /*embed*/ internal v1 v1;
}
partial struct otherOrder {
    /*embed*/ internal v1 v1;
    /*embed*/ internal middle middle;
}
partial struct aboveThird {
    /*embed*/ internal third third;
    /*embed*/ internal v2 v2;
}
partial struct aboveFourth {
    /*embed*/ internal fourth fourth;
    /*embed*/ internal v3 v3;
}
partial struct aboveOne {
    /*embed*/ internal ptrWrap ptrWrap;
    /*embed*/ public V V;
}

partial struct tied {
    /*embed*/ internal middle middle;
    /*embed*/ internal v2 v2;
}
partial struct tiedThird {
    /*embed*/ internal third third;
    /*embed*/ internal v3 v3;
}
partial struct tiedOne {
    /*embed*/ internal ptrWrap ptrWrap;
    /*embed*/ internal v1 v1;
}

partial struct below {
    /*embed*/ internal middle middle;
    /*embed*/ internal v3 v3;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of below; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this below recvᴛ) => recvᴛ.Plain.Decode();
partial struct belowThird {
    /*embed*/ internal third third;
    /*embed*/ internal v4 v4;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of belowThird; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 4)] internal static @string Decode(this belowThird recvᴛ) => recvᴛ.Plain.Decode();
partial struct belowOne {
    /*embed*/ internal ptrWrap ptrWrap;
    /*embed*/ internal v2 v2;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of belowOne; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this belowOne recvᴛ) => recvᴛ.Plain.Decode();

partial struct abovePointer {
    /*embed*/ internal ж<middle> middle;
    /*embed*/ public V V;
}
partial struct aboveBothPointers {
    /*embed*/ internal ж<middle> middle;
    /*embed*/ internal ж<v1> v1;
}
partial struct tiedPointer {
    /*embed*/ internal ж<middle> middle;
    /*embed*/ internal v2 v2;
}
partial struct belowPointer {
    /*embed*/ internal ж<middle> middle;
    /*embed*/ internal v3 v3;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of belowPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this belowPointer recvᴛ) => recvᴛ.Plain.Decode();
partial struct viaPointer {
    /*embed*/ internal ж<wrap> wrap;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of viaPointer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this viaPointer recvᴛ) => recvᴛ.Plain.Decode();
partial struct aboveViaPointer {
    /*embed*/ internal viaPointer viaPointer;
    /*embed*/ public V V;
}

partial struct outside {
    /*embed*/ internal above above;
}
partial struct defined /*above*/;

// Go method set entry for 'defined.Decode()', which above promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Decode(this defined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<defined, above>(ref recvᴛ).V.Decode();

// Go method set entry for 'defined.Take()', which above promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Take(this defined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<defined, above>(ref recvᴛ).V.Take();
partial struct generic<T> {
    /*embed*/ internal middle middle;
    /*embed*/ public V V;
    internal T held;
}
partial struct genericMiddle<T> {
    /*embed*/ internal wrap wrap;
    internal T held;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of genericMiddle; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode<T>(this genericMiddle<T> recvᴛ) => recvᴛ.Plain.Decode();
partial struct overGeneric {
    /*embed*/ internal genericMiddle<nint> genericMiddle;
    /*embed*/ public V V;
}

partial struct libAbove {
    /*embed*/ public PromotedForwarderDepth.lib_package.Middle Middle;
    /*embed*/ public V V;
}
partial struct libBoth {
    /*embed*/ public PromotedForwarderDepth.lib_package.Middle Middle;
    /*embed*/ public PromotedForwarderDepth.lib_package.V V;
}
partial struct libTied {
    /*embed*/ public PromotedForwarderDepth.lib_package.Middle Middle;
    /*embed*/ internal v2 v2;
}
partial struct libBelow {
    /*embed*/ public PromotedForwarderDepth.lib_package.Middle Middle;
    /*embed*/ internal v3 v3;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of libBelow; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this libBelow recvᴛ) => recvᴛ.Plain.Decode();
partial struct libPointer {
    /*embed*/ public ж<PromotedForwarderDepth.lib_package.Middle> Middle;
    /*embed*/ public V V;
}
partial struct libHidden {
    /*embed*/ public PromotedForwarderDepth.lib_package.Hidden Hidden;
    /*embed*/ internal v2 v2;
}

// Go method set entry for the promoted 'v2.Decode()'
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this libHidden recvᴛ) => recvᴛ.v2.Decode();
partial struct libAboveHidden {
    /*embed*/ public PromotedForwarderDepth.lib_package.Hidden Hidden;
    /*embed*/ internal v1 v1;
}

// Go method set entry for the promoted 'v1.Decode()'
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this libAboveHidden recvᴛ) => recvᴛ.v1.Decode();
partial struct libHiddenBelow {
    /*embed*/ public PromotedForwarderDepth.lib_package.Hidden Hidden;
    /*embed*/ internal v4 v4;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of libHiddenBelow; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 4)] internal static @string Decode(this libHiddenBelow recvᴛ) => recvᴛ.Plain.Decode();
partial struct hereOverLib {
    /*embed*/ public PromotedForwarderDepth.lib_package.Wrap Wrap;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of hereOverLib; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this hereOverLib recvᴛ) => recvᴛ.Plain.Decode();
partial struct hereAbove {
    /*embed*/ internal hereOverLib hereOverLib;
    /*embed*/ public V V;
}

internal static partial void show(@string name, any value) {
    @string line = name + ":"u8;

    var (p, ok) = value._<Plain>(ᐧ); if (ok) {
        line += fmt.Sprintf(" %s, %d;"u8, p.Decode(), p.Take());
    } else {
        line += " no Plain;"u8;
    }

    foreach (var (_, method) in range(slice<@string>(["Decode", "Take"]))) {
        var m = reflect.ValueOf(value).MethodByName(method); if (m.IsValid()) {
            line += fmt.Sprint(" ", method, " ", m.Call(default)[0]);
        } else {
            line += " no "u8 + method;
        }
    }

    fmt.Println(line, reflect.TypeOf(value).NumMethod());
}

internal static partial void main() {
    var p = new V("deep");
    ref var v = ref heap<V>(new V("v"), out var Ꮡv);
    ref var m = ref heap<middle>(new middle(new wrap(p)), out var Ꮡm);
    var t = new third(m);
    ref var one = ref heap<ptrWrap>(new ptrWrap(p), out var Ꮡone);

    ref var a = ref heap<above>(new above(m, v), out var Ꮡa);
    fmt.Println(a.Decode(), a.Take());
    
    var aʗ1 = a;
    var decode = [GoWrapper("V.Decode-fm")] () => aʗ1.Decode();
    fmt.Println(decode(), ((Func<above, @string>)(mainᴛaboveᴛpkg.Decode))(a), ((Func<ж<above>, @string>)([GoWrapper("(*above).Decode")] (p0) => builtin.wrapperRecv(p0).Decode()))(Ꮡa));
    Plain plain = a;
    fmt.Println(plain.Decode(), plain.Take());
    plain = new aboveжPlain(Ꮡa);
    fmt.Println(plain.Decode(), plain.Take());
    ref var b = ref heap<below>(new below(m, new v3(new v2(new v1(v)))), out var Ꮡb);
    fmt.Println(b.Decode(), b.Take(), new tied(m, new v2(new v1(v))).Take());

    show("above", a);
    show("*above", Ꮡa);
    show("aboveByOne", new aboveByOne(m, new v1(v)));
    show("otherOrder", new otherOrder(new v1(v), m));
    show("aboveThird", new aboveThird(t, new v2(new v1(v))));
    show("aboveFourth", new aboveFourth(new fourth(t), new v3(new v2(new v1(v)))));
    show("aboveOne", new aboveOne(one, v));
    show("*aboveOne", Ꮡ(new aboveOne(one, v)));
    show("tied", new tied(m, new v2(new v1(v))));
    show("*tied", Ꮡ(new tied(m, new v2(new v1(v)))));
    show("tiedThird", new tiedThird(t, new v3(new v2(new v1(v)))));
    show("tiedOne", new tiedOne(one, new v1(v)));
    show("*tiedOne", Ꮡ(new tiedOne(one, new v1(v))));
    show("below", b);
    show("*below", Ꮡb);
    show("belowThird", new belowThird(t, new v4(new v3(new v2(new v1(v))))));
    show("belowOne", new belowOne(one, new v2(new v1(v))));
    show("*belowOne", Ꮡ(new belowOne(one, new v2(new v1(v)))));
    show("abovePointer", new abovePointer(Ꮡm, v));
    show("aboveBothPointers", new aboveBothPointers(Ꮡm, Ꮡ(new v1(v))));
    show("tiedPointer", new tiedPointer(Ꮡm, new v2(new v1(v))));
    show("belowPointer", new belowPointer(Ꮡm, b.v3));
    show("aboveViaPointer", new aboveViaPointer(new viaPointer(Ꮡm.Ꮡwrap), v));
    show("outside", new outside(a));
    show("*outside", Ꮡ(new outside(a)));
    show("defined", (defined)a);
    show("generic", new generic<nint>(middle: m, V: v));
    show("*generic", Ꮡ(new generic<@string>(middle: m, V: v)));
    show("overGeneric", new overGeneric(new genericMiddle<nint>(wrap: m.wrap), v));

    ref var far = ref heap<lib.Middle>(new lib.Middle(Wrap: new lib.Wrap(Plain: p)), out var Ꮡfar);
    show("libAbove", new libAbove(far, v));
    show("libBoth", new libBoth(far, new lib.V(Name: "lib")));
    show("libTied", new libTied(far, new v2(new v1(v))));
    show("libBelow", new libBelow(far, b.v3));
    show("libPointer", new libPointer(Ꮡfar, v));
    show("libHidden", new libHidden(lib.NewHidden(p), new v2(new v1(v))));
    var hidden = new libAboveHidden(lib.NewHidden(p), new v1(v));
    show("libAboveHidden", hidden);
    show("libHiddenBelow", new libHiddenBelow(lib.NewHidden(p), new v4(b.v3)));
    show("hereAbove", new hereAbove(new hereOverLib(far.Wrap), v));
    fmt.Println(hidden.Decode(), hidden.Take(), new libAbove(far, v).Decode(), new hereAbove(new hereOverLib(far.Wrap), v).Decode());
}

} // end main_package
