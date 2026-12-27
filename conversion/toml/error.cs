namespace go.github.com.BurntSushi;

using fmt = fmt_package;
using strings = strings_package;
using io = io_package;

partial class toml_package {

partial struct ParseError {
    public @string Message;
    public @string Usage;
    public Position Position;
    public @string LastKey;
    public nint Line;
    internal error err;
    internal @string input;
}

partial struct Position {
    public nint Line;
    public nint Col;
    public nint Start;
    public nint Len;
}

internal static Position withCol⁔(/*this*/ Position p, @string tomlFile) {
    nint pos = default;
    slice<@string> lines = strings.Split(tomlFile, "\n");
    foreach (var i in range(len(lines))) {
        nint ll = len(lines[i]) + 1;
        if (pos + ll >= p.Start) {
            p.Col = p.Start - pos + 1;
            if (p.Col < 1) {
                p.Col = 1;
            }
            break;
        }
        pos += ll;
    }
    return p;
}

internal static @string Error⁔(/*this*/ ParseError pe) {
    if (pe.LastKey == ""u8) {
        return fmt.Sprintf("toml: line %d: %s"u8, pe.Position.Line, pe.Message);
    }
    return fmt.Sprintf("toml: line %d (last key %q): %s"u8,
        pe.Position.Line, pe.LastKey, pe.Message);
}

internal static @string ErrorWithPosition⁔(/*this*/ ParseError pe) {
    if (pe.input == ""u8) {
        return pe.Error();
    }

    slice<@string> lines = strings.Split(pe.input, "\n");
    ж<strings.Builder> b = @new<strings.Builder>();
    if (pe.Position.Len == 1) {
        fmt.Fprintf(new strings_BuilderжWriter(b), "toml: error: %s\n\nAt line %d, column %d:\n\n"u8,
            pe.Message, pe.Position.Line, pe.Position.Col);
    } else {
        fmt.Fprintf(new strings_BuilderжWriter(b), "toml: error: %s\n\nAt line %d, column %d-%d:\n\n"u8,
            pe.Message, pe.Position.Line, pe.Position.Col, pe.Position.Col + pe.Position.Len - 1);
    }
    if (pe.Position.Line > 2) {
        fmt.Fprintf(new strings_BuilderжWriter(b), "% 7d | %s\n"u8, pe.Position.Line - 2, expandTab(lines[pe.Position.Line - 3]));
    }
    if (pe.Position.Line > 1) {
        fmt.Fprintf(new strings_BuilderжWriter(b), "% 7d | %s\n"u8, pe.Position.Line - 1, expandTab(lines[pe.Position.Line - 2]));
    }

    @string expanded = expandTab(lines[pe.Position.Line - 1]);
    nint diff = len(expanded) - len(lines[pe.Position.Line - 1]);

    fmt.Fprintf(new strings_BuilderжWriter(b), "% 7d | %s\n"u8, pe.Position.Line, expanded);
    fmt.Fprintf(new strings_BuilderжWriter(b), "% 10s%s%s\n"u8, "", strings.Repeat(" ", pe.Position.Col - 1 + diff), strings.Repeat("^", pe.Position.Len));
    return b.String();
}

internal partial interface ErrorWithUsage_type /*dyn*/ {
    @string Usage();
}

internal static @string ErrorWithUsage⁔(/*this*/ ParseError pe) {
    @string m = pe.ErrorWithPosition();
    var (u, ok) = pe.err._<ErrorWithUsage_type>(ᐧ); if (ok && u.Usage() != ""u8) {
        var lines = strings.Split(strings.TrimSpace(u.Usage()), "\n");
        foreach (var i in range(len(lines))) {
            if (lines[i] != "") {
                lines[i] = "    " + lines[i];
            }
        }
        return m + "Error help:\n\n"u8 + strings.Join(lines, "\n") + "\n"u8;
    }
    return m;
}

internal static @string expandTab(@string s) {
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    nint l = default;
    Func<nint, @string> fill = [GoFunc("expandTab.func1")] (nint n) => {
        var bΔ1 = new slice<byte>(n);
        foreach (var i in range(len(bΔ1))) {
            bΔ1[i] = (byte)' ';
        }
        return (@string)bΔ1;
    };
    Ꮡb.Grow(len(s));
    foreach (var (_, r) in s) {
        switch (r) {
        case '\t': {
            nint tw = 8 - l % 8;
            Ꮡb.WriteString(fill(tw));
            l += tw;
            break;
        }
        default: {
            Ꮡb.WriteRune(r);
            l += 1;
            break;
        }}

    }
    return b.String();
}

partial struct errLexControl {
    internal rune r;
}

partial struct errLexEscape {
    internal rune r;
}

partial struct errLexUTF8 {
    internal byte b;
}

partial struct errParseDate {
    internal @string v;
}

partial struct errLexInlineTableNL {
}

partial struct errLexStringNL {
}

partial struct errParseRange {
    internal any i;
    internal @string size;
}

partial struct errUnsafeFloat {
    internal any i;
    internal @string size;
}

partial struct errParseDuration {
    internal @string d;
}

internal static @string Error⁔(/*this*/ errLexControl e) {
    return fmt.Sprintf("TOML files cannot contain control characters: '0x%02x'"u8, e.r);
}
internal static @string Usage⁔(/*this*/ errLexControl e) { return ""; }

internal static @string Error⁔(/*this*/ errLexEscape e) { return fmt.Sprintf(@"invalid escape in string '\%c'"u8, e.r); }
internal static @string Usage⁔(/*this*/ errLexEscape e) { return usageEscape; }
internal static @string Error⁔(/*this*/ errLexUTF8 e) { return fmt.Sprintf("invalid UTF-8 byte: 0x%02x"u8, e.b); }
internal static @string Usage⁔(/*this*/ errLexUTF8 e) { return ""; }
internal static @string Error⁔(/*this*/ errParseDate e) { return fmt.Sprintf("invalid datetime: %q"u8, e.v); }
internal static @string Usage⁔(/*this*/ errParseDate e) { return usageDate; }
internal static @string Error⁔(/*this*/ errLexInlineTableNL e) { return "newlines not allowed within inline tables"; }
internal static @string Usage⁔(/*this*/ errLexInlineTableNL e) { return usageInlineNewline; }
internal static @string Error⁔(/*this*/ errLexStringNL e) { return "strings cannot contain newlines"; }
internal static @string Usage⁔(/*this*/ errLexStringNL e) { return usageStringNewline; }
internal static @string Error⁔(/*this*/ errParseRange e) { return fmt.Sprintf("%v is out of range for %s"u8, e.i, e.size); }
internal static @string Usage⁔(/*this*/ errParseRange e) { return usageIntOverflow; }
internal static @string Error⁔(/*this*/ errUnsafeFloat e) {
    return fmt.Sprintf("%v is out of the safe %s range"u8, e.i, e.size);
}
internal static @string Usage⁔(/*this*/ errUnsafeFloat e) { return usageUnsafeFloat; }
internal static @string Error⁔(/*this*/ errParseDuration e) { return fmt.Sprintf("invalid duration: %q"u8, e.d); }
internal static @string Usage⁔(/*this*/ errParseDuration e) { return usageDuration; }

internal static readonly @string usageEscape = """

A '\' inside a "-delimited string is interpreted as an escape character.

The following escape sequences are supported:
\b, \t, \n, \f, \r, \", \\, \uXXXX, and \UXXXXXXXX

To prevent a '\' from being recognized as an escape character, use either:

- a ' or '''-delimited string; escape characters aren't processed in them; or
- write two backslashes to get a single backslash: '\\'.

If you're trying to add a Windows path (e.g. "C:\Users\martin") then using '/'
instead of '\' will usually also work: "C:/Users/martin".

"""u8.Raw();

internal static readonly @string usageInlineNewline = """

Inline tables must always be on a single line:

    table = {key = 42, second = 43}

It is invalid to split them over multiple lines like so:

    # INVALID
    table = {
        key    = 42,
        second = 43
    }

Use regular for this:

    [table]
    key    = 42
    second = 43

"""u8.Raw();

internal static readonly @string usageStringNewline = """"

Strings must always be on a single line, and cannot span more than one line:

    # INVALID
    string = "Hello,
    world!"

Instead use """ or ''' to split strings over multiple lines:

    string = """Hello,
    world!"""

""""u8.Raw();

internal static readonly @string usageIntOverflow = """

This number is too large; this may be an error in the TOML, but it can also be a
bug in the program that uses too small of an integer.

The maximum and minimum values are:

    size   │ lowest         │ highest
    ───────┼────────────────┼──────────────
    int8   │ -128           │ 127
    int16  │ -32,768        │ 32,767
    int32  │ -2,147,483,648 │ 2,147,483,647
    int64  │ -9.2 × 10¹⁷    │ 9.2 × 10¹⁷
    uint8  │ 0              │ 255
    uint16 │ 0              │ 65,535
    uint32 │ 0              │ 4,294,967,295
    uint64 │ 0              │ 1.8 × 10¹⁸

int refers to int32 on 32-bit systems and int64 on 64-bit systems.

"""u8.Raw();

internal static readonly @string usageUnsafeFloat = """

This number is outside of the "safe" range for floating point numbers; whole
(non-fractional) numbers outside the below range can not always be represented
accurately in a float, leading to some loss of accuracy.

Explicitly mark a number as a fractional unit by adding ".0", which will incur
some loss of accuracy; for example:

	f = 2_000_000_000.0

Accuracy ranges:

	float32 =            16,777,215
	float64 = 9,007,199,254,740,991

"""u8.Raw();

internal static readonly @string usageDuration = """

A duration must be as "number<unit>", without any spaces. Valid units are:

    ns         nanoseconds (billionth of a second)
    us, µs     microseconds (millionth of a second)
    ms         milliseconds (thousands of a second)
    s          seconds
    m          minutes
    h          hours

You can combine multiple units; for example "5m10s" for 5 minutes and 10
seconds.

"""u8.Raw();

internal static readonly @string usageDate = """

A TOML datetime must be in one of the following formats:

    2006-01-02T15:04:05Z07:00   Date and time, with timezone.
    2006-01-02T15:04:05         Date and time, but without timezone.
    2006-01-02                  Date without a time or timezone.
    15:04:05                    Just a time, without any timezone.

Seconds may optionally have a fraction, up to nanosecond precision:

    15:04:05.123
    15:04:05.856018510

"""u8.Raw();

} // end toml_package
