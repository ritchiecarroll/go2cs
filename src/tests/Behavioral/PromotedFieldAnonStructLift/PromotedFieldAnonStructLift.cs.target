namespace go;

using fmt = fmt_package;

partial class main_package {

public partial struct hidden_Alias /*dyn*/ {
    /*embed*/ public Common Common;
    public @string Source;
}

public partial struct hidden_Def /*dyn*/ {
    /*embed*/ public Common Common;
    public @string Choice;
}

public partial struct hidden_Pair /*dyn*/ {
    public nint A, B;
}

partial struct hidden {
    public @string CharData;
    public ж<hidden_Alias> Alias;
    public ж<hidden_Def> Def;
    public hidden_Pair Pair;
}

partial struct Common {
    public @string Type;
    /*embed*/ internal hidden hidden;
}

public static @string Default(this ref Common e) {
    if (e.Def == nil) {
        return "";
    }

    return (~e.Def).Choice;
}

partial struct Calendar {
    /*embed*/ public Common Common;
    public nint Months;
}

partial struct Era {
    /*embed*/ public ж<Common> Common;
    public nint Index;
}

partial struct Deep {
    /*embed*/ public Calendar Calendar;
}

internal static void main() {
    Calendar c = new(nil);
    c.Type = "gregorian";
    c.CharData = "text";
    c.Alias = Ꮡ(new hidden_Alias(Source: "locale"));
    c.Alias.Value.Type = "alias";
    (c.Pair.A, c.Pair.B) = (3, 4);
    var evalᴛ1 = c.Common.Default();
    fmt.Println(c.Type, c.CharData, (~c.Alias).Source, (~c.Alias).Type, evalᴛ1, c.Pair.A + c.Pair.B);

    c.Def = Ꮡ(new hidden_Def(Choice: "wide"));
    fmt.Println(c.Common.Default(), c.Common.Default());

    var e = new Era(Common: Ꮡ(new Common(Type: "era")), Index: 2);
    e.Def = c.Def;
    var p = Ꮡ(e).of(Era.ᏑAlias);
    p.ValueSlot = c.Alias;
    var evalᴛ2 = e.Default();
    fmt.Println(e.Type, e.Index, evalᴛ2, (~e.Alias).Source, e.Alias == c.Alias);

    Deep d = new(nil);
    d.Alias = c.Alias;
    d.Months = 12;
    d.Pair = c.Pair;
    var evalᴛ3 = d.Calendar.Common.Default();
    fmt.Println((~d.Alias).Source, d.Months, d.Pair, evalᴛ3 == ""u8);
}

} // end main_package
