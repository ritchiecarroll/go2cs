namespace go.ForeignUnnamedStructMove;

using fmt = fmt_package;

partial class lib_package {

public partial struct Span_Start /*dyn*/ {
    public nint Line, Column;
}

partial struct Span {
    public @string Name;
    public Span_Start Start, End;
}

internal static ж<Span> SetStart⁔(/*this*/ ж<Span> Ꮡs, Span_Start at) {
    ref var s = ref Ꮡs.DerefOrNull();

    s.Start = at;
    return Ꮡs;
}

internal static @string String⁔(/*this*/ Span s) {
    return fmt.Sprintf("%s:%d:%d-%d:%d"u8, s.Name, s.Start.Line, s.Start.Column, s.End.Line, s.End.Column);
}

public static readonly ж<Span_Start> ᏑLast = new StaticBox<Span_Start>(default(Span_Start));
public static ref Span_Start Last => ref ((StaticBox<Span_Start>)ᏑLast).ValueSlot;

public static Span_Start Origin() { return new Span_Start(7, 8); }

public partial struct Row_Data /*dyn*/ {
    public array<nint> Cells = new(2);
    public slice<@string> Tags;
}

partial struct Row {
    public Row_Data Data;
}

} // end lib_package
