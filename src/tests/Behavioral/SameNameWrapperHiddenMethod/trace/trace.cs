namespace go.SameNameWrapperHiddenMethod;

using embedded = go.SameNameWrapperHiddenMethod.embedded_package;
using go.SameNameWrapperHiddenMethod;

partial class trace_package {

partial interface Span :
    embedded.Span
{
    @string Name();
    void End();
}

partial struct span {
    /*embed*/ public go.SameNameWrapperHiddenMethod.embedded_package.Span Span;
    internal @string name;
}

internal static @string Name⁔(/*this*/ span s) { return s.name; }
internal static void End⁔(/*this*/ span _) { }

public static Span New(@string name) { return new span(embedded.New("sealed "u8 + name), name); }

partial interface Mark {
    @string mark();
    @string Text();
}

partial struct mark /*@string*/;

internal static @string mark⁔(/*this*/ mark m) { return "mark of "u8 + ((@string)m); }
internal static @string Text⁔(/*this*/ mark m) { return (@string)m; }

public static Mark NewMark(@string name) { return ((mark)name); }

public static partial @string ReadMark(any v) {
    var (m, ok) = v._<Mark>(ᐧ); if (ok) {
        return m.mark();
    }

    return "no";
}

} // end trace_package
