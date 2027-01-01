namespace go;

using fmt = fmt_package;
using lib = PromotedInterfaceDepth.lib_package;
using mid = PromotedInterfaceDepth.mid_package;
using PromotedInterfaceDepth;

partial class main_package {

partial struct deep0 {
}

internal static @string Speak(this deep0 _) { return "own"; }

partial struct deep1 {
    /*embed*/ internal deep0 deep0;
}
partial struct deep2 {
    /*embed*/ internal deep1 deep1;
}
partial struct deep3 {
    /*embed*/ internal deep2 deep2;
}

partial struct GA<T> {
    /*embed*/ public PromotedInterfaceDepth.lib_package.Wrap Wrap;
    /*embed*/ internal deep3 deep3;
    internal T t;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of GA; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Speak<T>(this GA<T> recvᴛ) => recvᴛ.Speaker.Speak();
partial struct GP<T> {
    /*embed*/ public ж<PromotedInterfaceDepth.lib_package.Wrap> Wrap;
    /*embed*/ internal deep3 deep3;
    internal slice<T> t;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of GP; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Speak<T>(this GP<T> recvᴛ) => recvᴛ.Speaker.Speak();
partial struct A {
    /*embed*/ public PromotedInterfaceDepth.lib_package.Wrap Wrap;
    /*embed*/ internal deep3 deep3;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of A; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Speak(this A recvᴛ) => recvᴛ.Speaker.Speak();
partial struct DA /*A*/;

// Go method set entry for 'DA.Speak()', which A promotes from an embedded field; DA is defined over it.
[global::go.GoPromoted(Depth = 2)] public static @string Speak(this DA recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DA, A>(ref recvᴛ).Wrap.Speaker.Speak();
partial struct DM /*global::go.PromotedInterfaceDepth.mid_package.A*/;

// Go method set entry for 'DM.Speak()', which A promotes from an embedded field; DM is defined over it.
[global::go.GoPromoted(Depth = 2)] public static @string Speak(this DM recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DM, mid.A>(ref recvᴛ).Wrap.Speaker.Speak();
partial struct In {
    /*embed*/ public A A;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of In; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Speak(this In recvᴛ) => recvᴛ.Speaker.Speak();
partial struct InP {
    /*embed*/ public ж<A> A;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of InP; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Speak(this InP recvᴛ) => recvᴛ.Speaker.Speak();
partial struct InG {
    /*embed*/ public GA<nint> GA;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of InG; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Speak(this InG recvᴛ) => recvᴛ.Speaker.Speak();
partial struct InM {
    /*embed*/ public PromotedInterfaceDepth.mid_package.A A;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of InM; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Speak(this InM recvᴛ) => recvᴛ.Speaker.Speak();
partial struct Two_Out /*dyn*/ {
    /*embed*/ public PromotedInterfaceDepth.lib_package.Wrap Wrap;
    /*embed*/ internal deep3 deep3;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of Two_Out; the struct or a shallower embed supplies its other methods.
public static @string Speak(this Two_Out recvᴛ) => recvᴛ.Speaker.Speak();

partial struct Two {
    /*embed*/ public PromotedInterfaceDepth.lib_package.Hid Hid;
    /*embed*/ internal deep3 deep3;
    public Two_Out Out;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of Two; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Speak(this Two recvᴛ) => recvᴛ.Speaker.Speak();
partial struct Beside {
    /*embed*/ public In In;
    /*embed*/ internal deep0 deep0;
}
partial struct TwoForeign {
    /*embed*/ public PromotedInterfaceDepth.lib_package.Wrap Wrap;
    /*embed*/ public PromotedInterfaceDepth.mid_package.B B;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of TwoForeign; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Speak(this TwoForeign recvᴛ) => recvᴛ.Speaker.Speak();

internal static partial @string show<T, TΔSpeaker>(T x)
    where TΔSpeaker : struct, libꓸSpeakerΔshape<T>
{ return TΔSpeaker.Speak(x); }

internal partial interface all_P<T> /*dyn*/ :
    lib.Speaker
{
    //  Type constraints: *T
    // Derived operators: none
}

internal static partial @string all<T, PΔall_P>(T vʗp)
    /* where P : all_P<T> (erased: P renders as ж<T>) */
    where PΔall_P : struct, all_PΔshape<ж<T>, T>
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    var p = Ꮡv;
    lib.Speaker s = ((any)(p).OrTypedNilOf())?._<lib.Speaker>();
    var (a, ok) = ((any)(v.ΔCopy()).OrTypedNilOf())._<lib.Speaker>(ᐧ);
    var evalᴛ1 = s.Speak();
    var evalᴛ2 = PΔall_P.Speak(p);
    var evalᴛ3 = a.Speak();
    return fmt.Sprintf("%T %s %s %v %s;"u8, (v.ΔCopy()).OrTypedNilOf(), evalᴛ1, evalᴛ2, ok, evalᴛ3);
}

internal partial struct main_local /*dyn*/ {
    /*embed*/ public PromotedInterfaceDepth.lib_package.Wrap Wrap;
    /*embed*/ internal deep3 deep3;
}

// Go method set entry for the promoted 'Speaker.Speak()' - selected through an interface embedded
// below a struct embed of main_local; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Speak(this main_local recvᴛ) => recvᴛ.Speaker.Speak();

internal static partial void main() {
    ref var w = ref heap<lib.Wrap>(new lib.Wrap(Speaker: new lib_SayᴠSpeaker(new lib.Say(S: "w"))), out var Ꮡw);
    ref var h = ref heap<lib.Hid>(lib.NewHid("h"), out var Ꮡh);
    ref var a = ref heap<A>(new A(Wrap: w), out var Ꮡa);
    ref var ga = ref heap<GA<@string>>(out var Ꮡga);
    ga = new GA<@string>(Wrap: w);
    ref var gp = ref heap<GP<nint>>(out var Ꮡgp);
    gp = new GP<nint>(Wrap: Ꮡw);
    ref var da = ref heap<DA>(out var Ꮡda);
    da = (DA)a;
    ref var dm = ref heap<DM>(out var Ꮡdm);
    dm = new DM(new mid.A(Wrap: w));
    ref var @in = ref heap<In>(out var Ꮡin);
    @in = new In(a);
    ref var inp = ref heap<InP>(out var Ꮡinp);
    inp = new InP(Ꮡa);
    ref var ing = ref heap<InG>(out var Ꮡing);
    ing = new InG(new GA<nint>(Wrap: w));
    ref var inm = ref heap<InM>(out var Ꮡinm);
    inm = new InM(new mid.A(Wrap: w));
    ref var two = ref heap<Two>(out var Ꮡtwo);
    two = new Two(Hid: h);
    ref var bes = ref heap<Beside>(out var Ꮡbes);
    bes = new Beside(In: @in);
    ref var tf = ref heap<TwoForeign>(out var Ꮡtf);
    tf = new TwoForeign(Wrap: w);
    two.Out.Wrap = w;
    ref var ma = ref heap<mid.A>(out var Ꮡma);
    ma = new mid.A(Wrap: w);
    ref var mb = ref heap<mid.B>(out var Ꮡmb);
    mb = new mid.B(Hid: Ꮡh);
    foreach (var (_, sΔ1) in range(slice<lib.Speaker>([ga, new GAжSpeaker<@string>(Ꮡga), gp, new GPжSpeaker<nint>(Ꮡgp), da, new DAжSpeaker(Ꮡda), dm, new DMжSpeaker(Ꮡdm), @in, new InжSpeaker(Ꮡin), inp, new InPжSpeaker(Ꮡinp), ing, new InGжSpeaker(Ꮡing), inm, new InMжSpeaker(Ꮡinm), two, new TwoжSpeaker(Ꮡtwo), bes, new BesideжSpeaker(Ꮡbes), tf, new TwoForeignжSpeaker(Ꮡtf), new mid_AᴠSpeaker(ma), new mid_AжSpeaker(Ꮡma), new mid_BᴠSpeaker(mb), new mid_BжSpeaker(Ꮡmb), two.Out, new Two_OutжSpeaker(Ꮡtwo.ᏑOut)]))) {
        fmt.Printf("%T %s;"u8, sΔ1, sΔ1.Speak());
    }
    fmt.Println();
    fmt.Println(show<GA<@string>, libꓸSpeakerΔshapeOf<GA<@string>>>(ga), show<ж<GA<@string>>, GAжlibꓸSpeakerΔshape<@string>>(Ꮡga), show<GP<nint>, libꓸSpeakerΔshapeOf<GP<nint>>>(gp), show<DA, libꓸSpeakerΔshapeOf<DA>>(da), show<ж<DM>, DMжlibꓸSpeakerΔshape>(Ꮡdm), show<In, libꓸSpeakerΔshapeOf<In>>(@in), show<ж<InP>, InPжlibꓸSpeakerΔshape>(Ꮡinp), show<InG, libꓸSpeakerΔshapeOf<InG>>(ing), show<ж<InM>, InMжlibꓸSpeakerΔshape>(Ꮡinm), show<Two, libꓸSpeakerΔshapeOf<Two>>(two), show<Beside, libꓸSpeakerΔshapeOf<Beside>>(bes), show<ж<TwoForeign>, TwoForeignжlibꓸSpeakerΔshape>(Ꮡtf), show<mid.A, midꓸAᴠlibꓸSpeakerΔshape>(ma), show<ж<mid.B>, midꓸBжlibꓸSpeakerΔshape>(Ꮡmb));
    fmt.Println(all<GA<@string>, GAжall_PΔshape<@string>>(ga), all<GP<nint>, GPжall_PΔshape<nint>>(gp), all<DA, DAжall_PΔshape>(da), all<DM, DMжall_PΔshape>(dm), all<In, Inжall_PΔshape>(@in), all<InP, InPжall_PΔshape>(inp), all<InG, InGжall_PΔshape>(ing), all<InM, InMжall_PΔshape>(inm), all<Two, Twoжall_PΔshape>(two), all<Beside, Besideжall_PΔshape>(bes), all<TwoForeign, TwoForeignжall_PΔshape>(tf), all<mid.A, midꓸAжall_PΔshape>(ma), all<mid.B, midꓸBжall_PΔshape>(mb));
    ref var l = ref heap<main_local>(new main_local(Wrap: w), out var Ꮡl);
    lib.Speaker s = new main_localжSpeaker(Ꮡl);
    fmt.Println(s.Speak(), show<main_local, libꓸSpeakerΔshapeOf<main_local>>(l), show<ж<main_local>, localжlibꓸSpeakerΔshape>(Ꮡl), l.Speak(), ga.Speak(), tf.Speak(), bes.Speak());
    definedOver();
    declared();
}

partial struct said {
    /*embed*/ public PromotedInterfaceDepth.lib_package.Hid Hid;
    /*embed*/ internal deep3 deep3;
}

internal static partial @string Speak(this said s) { return "said "u8 + s.Hid.Speak(); }

partial struct saidByPointer {
    /*embed*/ public ж<PromotedInterfaceDepth.lib_package.Wrap> Wrap;
    /*embed*/ internal deep3 deep3;
}

internal static partial @string Speak(this ref saidByPointer s) { return "said by pointer "u8 + (~s.Wrap).Speaker.Speak(); }

internal static partial void declared() {
    ref var a = ref heap<said>(out var Ꮡa);
    a = new said(Hid: lib.NewHid("h"));
    ref var b = ref heap<saidByPointer>(out var Ꮡb);
    b = new saidByPointer(Wrap: Ꮡ(new lib.Wrap(Speaker: new lib_SayᴠSpeaker(new lib.Say(S: "w")))));
    lib.Speaker s = a, t = new saidByPointerжSpeaker(Ꮡb);
    var (_, ok) = ((any)b)._<lib.Speaker>(ᐧ);
    fmt.Println(s.Speak(), t.Speak(), show<said, libꓸSpeakerΔshapeOf<said>>(a), show<ж<said>, saidжlibꓸSpeakerΔshape>(Ꮡa), show<ж<saidByPointer>, saidByPointerжlibꓸSpeakerΔshape>(Ꮡb), ok);
}

} // end main_package
