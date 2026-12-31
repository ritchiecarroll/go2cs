namespace go.PromotedInterfaceDepth;

partial class lib_package {

partial interface Speaker {
    @string Speak();
}

partial struct Say {
    public @string S;
}

internal static @string Speak⁔(/*this*/ Say s) { return s.S; }

partial struct Wrap {
    /*embed*/ public Speaker Speaker;
}
partial struct Over {
    /*embed*/ public Wrap Wrap;
}
partial struct hidden {
    /*embed*/ public Speaker Speaker;
}
partial struct Hid {
    /*embed*/ internal hidden hidden;
}

public static Hid NewHid(@string s) { return new Hid(new hidden(new Say(s))); }

partial struct Def /*Wrap*/;

// Go method set entry for 'Def.Speak()', which Wrap promotes from an embedded field; Def is defined over it.
internal static @string Speak⁔(/*this*/ Def recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Def, Wrap>(ref recvᴛ).Speaker.Speak();
partial struct OverDef {
    /*embed*/ public Def Def;
}
partial interface Two :
    Speaker
{
    nint More();
}
partial struct HasTwo {
    /*embed*/ public Two Two;
}
partial struct DefTwo /*HasTwo*/;

// Go method set entry for 'DefTwo.More()', which HasTwo promotes from an embedded field; DefTwo is defined over it.
internal static nint More⁔(/*this*/ DefTwo recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DefTwo, HasTwo>(ref recvᴛ).Two.More();

// Go method set entry for 'DefTwo.Speak()', which HasTwo promotes from an embedded field; DefTwo is defined over it.
internal static @string Speak⁔(/*this*/ DefTwo recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DefTwo, HasTwo>(ref recvᴛ).Two.Speak();

internal static nint More⁔(/*this*/ Say _) { return 4; }

} // end lib_package
