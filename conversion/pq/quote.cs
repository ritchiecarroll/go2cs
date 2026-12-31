namespace go.github.com.lib;

using bytes = bytes_package;
using strings = strings_package;

partial class pq_package {

public static @string QuoteIdentifier(@string name) {
    nint end = strings.IndexRune(name, 0);
    if (end > -1) {
        name = name.slice(0, end);
    }
    return @""""u8 + strings.Replace(name, @"""", @"""""", -1) + @""""u8;
}

public static void BufferQuoteIdentifier(@string name, ж<bytes.Buffer> Ꮡbuffer) {
    ref var buffer = ref Ꮡbuffer.DerefOrNull();

    nint end = strings.IndexRune(name, 0);
    if (end > -1) {
        name = name.slice(0, end);
    }
    buffer.WriteRune('"');
    buffer.WriteString(strings.Replace(name, @"""", @"""""", -1));
    buffer.WriteRune('"');
}

public static @string QuoteLiteral(@string literal) {
    literal = strings.Replace(literal, @"'", @"''", -1);
    if (strings.Contains(literal, @"\")) {
        literal = strings.Replace(literal, @"\", @"\\", -1);
        literal = @" E'"u8 + literal + @"'"u8;
    } else {
        literal = @"'"u8 + literal + @"'"u8;
    }
    return literal;
}

} // end pq_package
