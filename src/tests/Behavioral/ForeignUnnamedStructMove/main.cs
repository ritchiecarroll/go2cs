namespace go;

using fmt = fmt_package;
using lib = ForeignUnnamedStructMove.lib_package;
using pos = ForeignUnnamedStructMove.v2.pos_package;
using ForeignUnnamedStructMove;
using ꓸꓸꓸposꓸPos = variadic<ForeignUnnamedStructMove.v2.pos_package.Pos>;

partial class main_package {

internal static nint calls;

internal static pos.Pos next() {
    calls++;
    return new pos.Pos(Line: 100, Column: calls);
}

internal static ж<lib.Span> spanOf(ref pos.Range r) {
    return Ꮡ(new lib.Span(Name: "r", Start: libꓸSpan_Start(r.Start), End: libꓸSpan_Start(r.End)));
}

internal static pos.Pos @out(lib.Span s) { return posꓸPos(s.End); }

internal static (pos.Pos, pos.Pos) both(lib.Span s) { return (posꓸPos(s.Start), posꓸPos(s.End)); }

internal static void show(@string label, pos.Pos p) { fmt.Println(label, p, p.Line); }

internal static nint count(params ꓸꓸꓸposꓸPos psʗp) {
    var ps = psʗp.sslice();

    return len(ps);
}

internal static partial void main() {
    var r = new pos.Range(Start: new pos.Pos(Line: 1, Column: 2), End: new pos.Pos(Line: 3, Column: 4));

    var s = spanOf(ref r);
    fmt.Println("fields:", s.OrTypedNil());
    fmt.Println("by place:", new lib.Span("p", libꓸSpan_Start(r.End), libꓸSpan_Start(r.Start)));

    s.End = libꓸSpan_Start(new pos.Pos(Line: 9, Column: 9));
    s.SetStart(libꓸSpan_Start(r.End));
    lib.Last = libꓸSpan_Start(r.Start);
    fmt.Println("assigned:", s.OrTypedNil(), lib.Last.Line, lib.Last.Column);

    (s.Start, r.Start) = (libꓸSpan_Start(r.Start), posꓸPos(s.Start));
    fmt.Println("swapped:", s.OrTypedNil(), r.Start);

    r.End = posꓸPos(s.End);
    pos.Pos p = posꓸPos(s.Start);
    var evalᴛ1 = @out(s.Value);
    fmt.Println("out:", r.End, p, evalᴛ1);
    show("argument:", posꓸPos(s.End));
    show("call:", posꓸPos(lib.Origin()));
    var (a, b) = both(s.Value);
    fmt.Println("results:", a, b, count(posꓸPos(s.Start), r.End, posꓸPos(lib.Last)));

    var evalᴛ2 = posꓸPos(lib.Origin());
    var list = slice<pos.Pos>([posꓸPos(s.Start), evalᴛ2, new(Line: 5)]);
    var m = new map<@string, pos.Pos>{["end"] = posꓸPos(s.End)};
    m["last"] = posꓸPos(lib.Last);
    var ch = new channel<pos.Pos>(1);
    ch.ᐸꟷ(posꓸPos(s.End));
    var sʗ1 = s;
    [GoFunc("main.func1")] pos.Pos get() => posꓸPos(sʗ1.Start);
    fmt.Println("containers:", list, m, ᐸꟷ(ch), get());

    fmt.Println("written:", posꓸPos(s.End), posꓸPos(lib.Origin()).Column);
    fmt.Println("equal:", posꓸPos(s.End) == r.End, r.Start == posꓸPos(s.Start), posꓸPos(s.Start) != p);

    s.Start = libꓸSpan_Start(next());
    fmt.Println("once:", s.OrTypedNil(), calls);

    var d = new pos.Data(Cells: array<nint>([1, 2]), Tags: ["a", "b"]);
    var row = new lib.Row(Data: libꓸRow_Data(d).ΔClone());
    d.Cells[0] = 50;
    d.Tags[0] = "shared";
    fmt.Println("copy in:", row.Data.Cells, row.Data.Tags);
    pos.Data back = posꓸData(row.Data).ΔClone();
    row.Data.Cells[1] = 60;
    fmt.Println("copy out:", back.Cells, d.Cells);

    fmt.Printf("%T %T %v\n"u8, p, s.Start, s.Start);

    empty();
    several();
}

} // end main_package
