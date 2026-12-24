namespace go.ForeignUnnamedStructMove.v2;

using fmt = fmt_package;

partial class pos_package {

partial struct Pos {
    public nint Line, Column;
}

internal static @string String⁔(/*this*/ Pos p) { return fmt.Sprintf("<%d,%d>"u8, p.Line, p.Column); }

partial struct Range {
    public Pos Start, End;
}

partial struct Data {
    public array<nint> Cells = new(2);
    public slice<@string> Tags;
}

} // end pos_package
