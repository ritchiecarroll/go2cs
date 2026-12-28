namespace go.PromotedThroughExportedForeignEmbed;

partial class lib_package {

public partial struct builder {
    internal slice<nint> days;
}

internal static ж<builder> Append⁔(/*this*/ ж<builder> Ꮡb, nint v) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.days = append(b.days, v);
    return Ꮡb;
}

internal static nint Len⁔(/*this*/ ref builder b) { return len(b.days); }

partial struct DayBuilder {
    /*embed*/ internal ж<builder> builder;
}

public static DayBuilder NewDayBuilder() { return new DayBuilder(Ꮡ(new builder())); }

public partial struct unit /*num:nint*/;

internal static @string Text⁔(/*this*/ unit u) { return "unit "u8 + ((@string)(rune)('0' + (nint)u)); }

public partial struct inner {
    internal nint n;
}

internal static inner With⁔(/*this*/ inner i, nint n) { return new inner(n); }

internal static unit Unit⁔(/*this*/ inner i) { return (unit)i.n; }

internal static void Set⁔(/*this*/ ref inner i, unit u) { i.n = (nint)u; }

partial struct middle {
    /*embed*/ internal inner inner;
}

partial struct Value {
    /*embed*/ internal middle middle;
}

public partial struct list /*[]nint*/;

internal static list With⁔(/*this*/ list l, nint v) { return append(l, v); }

partial struct List {
    /*embed*/ internal list list;
}

public partial struct pile<T> {
    internal slice<T> items;
}

internal static ж<pile<T>> Push⁔<T>(/*this*/ ж<pile<T>> Ꮡp, T v) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.items = append(p.items, v.ΔCopy());
    return Ꮡp;
}

internal static (T, option<T>) Top⁔<T>(/*this*/ ref pile<T> p) {
    return (p.items[len(p.items) - 1].ΔCopy(), new option<T>(p.items));
}

public partial struct option<T> {
    public slice<T> Items;
}

partial struct Words {
    /*embed*/ internal ж<pile<@string>> pile;
}

public static Words NewWords() { return new Words(Ꮡ(new pile<@string>())); }

partial struct Pile<T> {
    /*embed*/ internal pile<T> pile;
}

} // end lib_package
