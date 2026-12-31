namespace go.github.com.BurntSushi;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using strings = strings_package;
using unicode = unicode_package;
using utf8 = go.unicode.utf8_package;
using go.unicode;
using ꓸꓸꓸany = variadic<any>;

partial class toml_package {

partial struct itemType /*num:nint*/;

internal static itemType itemError => /* iota */ 0;
internal static itemType itemEOF => 1;
internal static itemType itemText => 2;
internal static itemType itemString => 3;
internal static itemType itemStringEsc => 4;
internal static itemType itemRawString => 5;
internal static itemType itemMultilineString => 6;
internal static itemType itemRawMultilineString => 7;
internal static itemType itemBool => 8;
internal static itemType itemInteger => 9;
internal static itemType itemFloat => 10;
internal static itemType itemDatetime => 11;
internal static itemType itemArray => 12;
internal static itemType itemArrayEnd => 13;
internal static itemType itemTableStart => 14;
internal static itemType itemTableEnd => 15;
internal static itemType itemArrayTableStart => 16;
internal static itemType itemArrayTableEnd => 17;
internal static itemType itemKeyStart => 18;
internal static itemType itemKeyEnd => 19;
internal static itemType itemCommentStart => 20;
internal static itemType itemInlineTableStart => 21;
internal static itemType itemInlineTableEnd => 22;

internal static UntypedInt eof => 0;

internal delegate stateFn stateFn(ж<lexer> lx);

internal static @string String⁔(/*this*/ Position p) {
    return fmt.Sprintf("at line %d; start %d; length %d"u8, p.Line, p.Start, p.Len);
}

partial struct lexer {
    internal @string input;
    internal nint start;
    internal nint pos;
    internal nint line;
    internal stateFn state;
    internal channel<item> items;
    internal bool esc;
    internal array<nint> prevWidths = new(4);
    internal nint nprev;
    internal bool atEOF;
    internal slice<stateFn> stack;
}

partial struct item {
    internal itemType typ;
    internal @string val;
    internal error err;
    internal Position pos;
}

internal static item nextItem⁔(/*this*/ ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    for (;;) {
        var selᴛ1 = lx.items;
        switch (builtin.trySelect(ᐸꟷ(selᴛ1, ꓸꓸꓸ))) {
        case 0 when selᴛ1.ꟷᐳ(out var item): {
            return item;
        }
        default: {
            lx.state = lx.state(Ꮡlx);
            break;
        }}
    }
}

internal static ж<lexer> lex(@string input) {
    var lx = Ꮡ(new lexer(
        input: input,
        state: new stateFn(lexTop),
        items: new channel<item>(10),
        stack: new slice<stateFn>(0, 10),
        line: 1
    ));
    return lx;
}

internal static void push⁔(/*this*/ ref lexer lx, stateFn state) {
    lx.stack = append(lx.stack, state);
}

internal static stateFn pop⁔(/*this*/ ref lexer lx) {
    if (len(lx.stack) == 0) {
        throw panic("BUG in lexer: no states to pop");
    }
    var last = lx.stack[len(lx.stack) - 1];
    lx.stack = lx.stack.slice(0, len(lx.stack) - 1);
    return last;
}

internal static @string current⁔(/*this*/ ref lexer lx) {
    return lx.input.slice(lx.start, lx.pos);
}

internal static Position getPos⁔(/*this*/ lexer lx) {
    lx = lx.ΔClone();

    var p = new Position(
        Line: lx.line,
        Start: lx.start,
        Len: lx.pos - lx.start
    );
    if (p.Len <= 0) {
        p.Len = 1;
    }
    return p;
}

internal static void emit⁔(/*this*/ ж<lexer> Ꮡlx, itemType typ) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    if (lx.start > lx.pos) {
        Ꮡlx.error(new errLexUTF8(lx.input[lx.pos]));
        return;
    }
    var evalᴛ1 = Ꮡlx.getPos();
    var evalᴛ2 = lx.current();
    lx.items.ᐸꟷ(new item(typ: typ, pos: evalᴛ1, val: evalᴛ2));
    lx.start = lx.pos;
}

internal static void emitTrim⁔(/*this*/ ж<lexer> Ꮡlx, itemType typ) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var evalᴛ1 = Ꮡlx.getPos();
    var evalᴛ2 = lx.current();
    var evalᴛ3 = strings.TrimSpace(evalᴛ2);
    lx.items.ᐸꟷ(new item(typ: typ, pos: evalᴛ1, val: evalᴛ3));
    lx.start = lx.pos;
}

internal static rune /*r*/ next⁔(/*this*/ ж<lexer> Ꮡlx) {
    rune r = default;
    ref var lx = ref Ꮡlx.DerefOrNull();

    if (lx.atEOF) {
        throw panic("BUG in lexer: next called after EOF");
    }
    if (lx.pos >= len(lx.input)) {
        lx.atEOF = true;
        return eof;
    }

    if (lx.input[lx.pos] == '\n') {
        lx.line++;
    }
    lx.prevWidths[3] = lx.prevWidths[2];
    lx.prevWidths[2] = lx.prevWidths[1];
    lx.prevWidths[1] = lx.prevWidths[0];
    if (lx.nprev < 4) {
        lx.nprev++;
    }

    (r, var w) = utf8.DecodeRuneInString(lx.input.slice(lx.pos));
    if (r == utf8.RuneError && w == 1) {
        Ꮡlx.error(new errLexUTF8(lx.input[lx.pos]));
        return utf8.RuneError;
    }

    if (isControl(r) || (r == '\r' && (len(lx.input) - 1 == lx.pos || lx.input[lx.pos + 1] != '\n'))) {
        Ꮡlx.errorControlChar(r);
        return utf8.RuneError;
    }

    lx.prevWidths[0] = w;
    lx.pos += w;
    return r;
}

internal static void ignore⁔(/*this*/ ref lexer lx) {
    lx.start = lx.pos;
}

internal static void backup⁔(/*this*/ ref lexer lx) {
    if (lx.atEOF) {
        lx.atEOF = false;
        return;
    }
    if (lx.nprev < 1) {
        throw panic("BUG in lexer: backed up too far");
    }
    nint w = lx.prevWidths[0];
    lx.prevWidths[0] = lx.prevWidths[1];
    lx.prevWidths[1] = lx.prevWidths[2];
    lx.prevWidths[2] = lx.prevWidths[3];
    lx.nprev--;

    lx.pos -= w;
    if (lx.pos < len(lx.input) && lx.input[lx.pos] == '\n') {
        lx.line--;
    }
}

internal static bool accept⁔(/*this*/ ж<lexer> Ꮡlx, rune valid) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    if (Ꮡlx.next() == valid) {
        return true;
    }
    lx.backup();
    return false;
}

internal static rune peek⁔(/*this*/ ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    lx.backup();
    return r;
}

internal static void skip⁔(/*this*/ ж<lexer> Ꮡlx, Func<rune, bool> pred) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    for (;;) {
        var r = Ꮡlx.next();
        if (pred(r)) {
            continue;
        }
        lx.backup();
        lx.ignore();
        return;
    }
}

internal static stateFn error⁔(/*this*/ ж<lexer> Ꮡlx, error err) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    if (lx.atEOF) {
        return Ꮡlx.errorPrevLine(err);
    }
    var evalᴛ1 = Ꮡlx.getPos();
    lx.items.ᐸꟷ(new item(typ: itemError, pos: evalᴛ1, err: err));
    return default;
}

internal static stateFn errorPrevLine⁔(/*this*/ ж<lexer> Ꮡlx, error err) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var pos = Ꮡlx.getPos();
    pos.Line--;
    pos.Len = 1;
    pos.Start = lx.pos - 1;
    lx.items.ᐸꟷ(new item(typ: itemError, pos: pos, err: err));
    return default;
}

internal static stateFn errorPos⁔(/*this*/ ж<lexer> Ꮡlx, nint start, nint length, error err) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var pos = Ꮡlx.getPos();
    pos.Start = start;
    pos.Len = length;
    lx.items.ᐸꟷ(new item(typ: itemError, pos: pos, err: err));
    return default;
}

internal static stateFn errorf⁔(/*this*/ ж<lexer> Ꮡlx, @string format, params ꓸꓸꓸany valuesʗp) {
    var values = valuesʗp.slice();
    ref var lx = ref Ꮡlx.DerefOrNull();

    if (lx.atEOF) {
        var pos = Ꮡlx.getPos();
        if (lx.pos >= 1 && lx.input[lx.pos - 1] == '\n') {
            pos.Line--;
        }
        pos.Len = 1;
        pos.Start = lx.pos - 1;
        var evalᴛ1 = fmt.Errorf(format, values.ꓸꓸꓸ);
        lx.items.ᐸꟷ(new item(typ: itemError, pos: pos, err: evalᴛ1));
        return default;
    }
    var evalᴛ2 = Ꮡlx.getPos();
    var evalᴛ3 = fmt.Errorf(format, values.ꓸꓸꓸ);
    lx.items.ᐸꟷ(new item(typ: itemError, pos: evalᴛ2, err: evalᴛ3));
    return default;
}

internal static stateFn errorControlChar⁔(/*this*/ ж<lexer> Ꮡlx, rune cc) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    return Ꮡlx.errorPos(lx.pos - 1, 1, new errLexControl(cc));
}

internal static stateFn lexTop(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    if (isWhitespace(r) || isNL(r)) {
        return lexSkip(Ꮡlx, new stateFn(lexTop));
    }
    switch (r) {
    case '#': {
        lx.push(new stateFn(lexTop));
        return lexCommentStart;
    }
    case '[': {
        return lexTableStart;
    }
    case var ᴛ when ᴛ == eof: {
        if (lx.pos > lx.start) {
            return Ꮡlx.errorf("unexpected EOF");
        }
        Ꮡlx.emit(itemEOF);
        return default;
    }}

    lx.backup();
    lx.push(new stateFn(lexTopEnd));
    return lexKeyStart;
}

internal static stateFn lexTopEnd(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when r is '#': {
        lx.push(new stateFn(lexTop));
        return lexCommentStart;
    }
    case {} when isWhitespace(r): {
        return lexTopEnd;
    }
    case {} when isNL(r): {
        lx.ignore();
        return lexTop;
    }
    case {} when r == eof: {
        Ꮡlx.emit(itemEOF);
        return default;
    }}

    return Ꮡlx.errorf("expected a top-level item to end with a newline, comment, or EOF, but got %q instead", r);
}

internal static stateFn lexTableStart(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    if (Ꮡlx.peek() == '[') {
        Ꮡlx.next();
        Ꮡlx.emit(itemArrayTableStart);
        lx.push(new stateFn(lexArrayTableEnd));
    } else {
        Ꮡlx.emit(itemTableStart);
        lx.push(new stateFn(lexTableEnd));
    }
    return lexTableNameStart;
}

internal static stateFn lexTableEnd(ж<lexer> lx) {
    lx.emit(itemTableEnd);
    return lexTopEnd;
}

internal static stateFn lexArrayTableEnd(ж<lexer> lx) {
    var r = lx.next(); if (r != ']') {
        return lx.errorf("expected end of table array name delimiter ']', but got %q instead", r);
    }
    lx.emit(itemArrayTableEnd);
    return lexTopEnd;
}

internal static stateFn lexTableNameStart(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    Ꮡlx.skip(isWhitespace);
    var r = Ꮡlx.peek();
    switch (ᐧ) {
    case {} when r == ']' || r == eof: {
        return Ꮡlx.errorf("unexpected end of table name (table names cannot be empty)");
    }
    case {} when r is '.': {
        return Ꮡlx.errorf("unexpected table separator (table names cannot be empty)");
    }
    case {} when r == '"' || r == '\'': {
        lx.ignore();
        lx.push(new stateFn(lexTableNameEnd));
        return lexQuotedName;
    }
    default: {
        lx.push(new stateFn(lexTableNameEnd));
        return lexBareName;
    }}

}

internal static stateFn lexTableNameEnd(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    Ꮡlx.skip(isWhitespace);
    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when r is '.': {
        lx.ignore();
        return lexTableNameStart;
    }
    case {} when r is ']': {
        return lx.pop();
    }
    default: {
        return Ꮡlx.errorf("expected '.' or ']' to end table name, but got %q instead", r);
    }}

}

internal static stateFn lexBareName(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    if (isBareKeyChar(r)) {
        return lexBareName;
    }
    lx.backup();
    Ꮡlx.emit(itemText);
    return lx.pop();
}

internal static stateFn lexQuotedName(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when r is '"': {
        lx.ignore();
        return lexString;
    }
    case {} when r is '\'': {
        lx.ignore();
        return lexRawString;
    }
    case {} when isWhitespace(r): {
        return lexSkip(Ꮡlx, new stateFn(lexValue));
    }
    case {} when r == eof: {
        return Ꮡlx.errorf("unexpected EOF; expected value");
    }
    default: {
        return Ꮡlx.errorf("expected value but found %q instead", r);
    }}

}

internal static stateFn lexKeyStart(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    Ꮡlx.skip(isWhitespace);
    var r = Ꮡlx.peek();
    var matchᴛ1 = false;
    if (r == '=' || r == eof) { matchᴛ1 = true;
        return Ꮡlx.errorf("unexpected '=': key name appears blank");
    }
    if (r is '.') { matchᴛ1 = true;
        return Ꮡlx.errorf("unexpected '.': keys cannot start with a '.'");
    }
    if (r == '"' || r == '\'') { matchᴛ1 = true;
        lx.ignore();
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1) { /* default: */
        Ꮡlx.emit(itemKeyStart);
        return lexKeyNameStart;
    }
    return default;

}

internal static stateFn lexKeyNameStart(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    Ꮡlx.skip(isWhitespace);
    var r = Ꮡlx.peek();
    switch (ᐧ) {
    default: {
        lx.push(new stateFn(lexKeyEnd));
        return lexBareName;
    }
    case {} when r == '"' || r == '\'': {
        lx.ignore();
        lx.push(new stateFn(lexKeyEnd));
        return lexQuotedName;
    }
    case {} when r == '=' || r == eof: {
        return Ꮡlx.errorf("unexpected '='");
    }
    case {} when r is '.': {
        return Ꮡlx.errorf("unexpected '.'");
    }}

}

internal static stateFn lexKeyEnd(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    Ꮡlx.skip(isWhitespace);
    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when isWhitespace(r): {
        return lexSkip(Ꮡlx, new stateFn(lexKeyEnd));
    }
    case {} when r == eof: {
        return Ꮡlx.errorf("unexpected EOF; expected key separator '='");
    }
    case {} when r is '.': {
        lx.ignore();
        return lexKeyNameStart;
    }
    case {} when r is '=': {
        Ꮡlx.emit(itemKeyEnd);
        return lexSkip(Ꮡlx, new stateFn(lexValue));
    }
    default: {
        if (r == '\n') {
            return Ꮡlx.errorPrevLine(fmt.Errorf("expected '.' or '=', but got %q instead"u8, r));
        }
        return Ꮡlx.errorf("expected '.' or '=', but got %q instead", r);
    }}

}

internal static stateFn lexValue(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when isWhitespace(r): {
        return lexSkip(Ꮡlx, new stateFn(lexValue));
    }
    case {} when isDigit(r): {
        lx.backup();
        return lexNumberOrDateStart;
    }}

    switch (r) {
    case '[': {
        lx.ignore();
        Ꮡlx.emit(itemArray);
        return lexArrayValue;
    }
    case '{': {
        lx.ignore();
        Ꮡlx.emit(itemInlineTableStart);
        return lexInlineTableValue;
    }
    case '"': {
        if (Ꮡlx.accept('"')) {
            if (Ꮡlx.accept('"')) {
                lx.ignore();
                return lexMultilineString;
            }
            lx.backup();
        }
        lx.ignore();
        return lexString;
    }
    case '\'': {
        if (Ꮡlx.accept('\'')) {
            if (Ꮡlx.accept('\'')) {
                lx.ignore();
                return lexMultilineRawString;
            }
            lx.backup();
        }
        lx.ignore();
        return lexRawString;
    }
    case '.': {
        return Ꮡlx.errorf("floats must start with a digit, not '.'");
    }
    case 'i' or 'n': {
        if ((Ꮡlx.accept('n') && Ꮡlx.accept('f')) || (Ꮡlx.accept('a') && Ꮡlx.accept('n'))) {
            Ꮡlx.emit(itemFloat);
            return lx.pop();
        }
        break;
    }
    case '-' or '+': {
        return lexDecimalNumberStart;
    }}

    if (unicode.IsLetter(r)) {
        lx.backup();
        return lexBool;
    }
    if (r == eof) {
        return Ꮡlx.errorf("unexpected EOF; expected value");
    }
    if (r == '\n') {
        return Ꮡlx.errorPrevLine(fmt.Errorf("expected value but found %q instead"u8, r));
    }
    return Ꮡlx.errorf("expected value but found %q instead", r);
}

internal static stateFn lexArrayValue(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when isWhitespace(r) || isNL(r): {
        return lexSkip(Ꮡlx, new stateFn(lexArrayValue));
    }
    case {} when r is '#': {
        lx.push(new stateFn(lexArrayValue));
        return lexCommentStart;
    }
    case {} when r is ',': {
        return Ꮡlx.errorf("unexpected comma");
    }
    case {} when r is ']': {
        return lexArrayEnd;
    }}

    lx.backup();
    lx.push(new stateFn(lexArrayValueEnd));
    return lexValue;
}

internal static stateFn lexArrayValueEnd(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when isWhitespace(r) || isNL(r): {
        return lexSkip(Ꮡlx, new stateFn(lexArrayValueEnd));
    }
    case {} when r is '#': {
        lx.push(new stateFn(lexArrayValueEnd));
        return lexCommentStart;
    }
    case {} when r is ',': {
        lx.ignore();
        return lexArrayValue;
    }
    case {} when r is ']': {
        return lexArrayEnd;
    }
    default: {
        return Ꮡlx.errorf("expected a comma (',') or array terminator (']'), but got %s", runeOrEOF(r));
    }}

}

internal static stateFn lexArrayEnd(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    lx.ignore();
    Ꮡlx.emit(itemArrayEnd);
    return lx.pop();
}

internal static stateFn lexInlineTableValue(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when isWhitespace(r): {
        return lexSkip(Ꮡlx, new stateFn(lexInlineTableValue));
    }
    case {} when isNL(r): {
        return lexSkip(Ꮡlx, new stateFn(lexInlineTableValue));
    }
    case {} when r is '#': {
        lx.push(new stateFn(lexInlineTableValue));
        return lexCommentStart;
    }
    case {} when r is ',': {
        return Ꮡlx.errorf("unexpected comma");
    }
    case {} when r is '}': {
        return lexInlineTableEnd;
    }}

    lx.backup();
    lx.push(new stateFn(lexInlineTableValueEnd));
    return lexKeyStart;
}

internal static stateFn lexInlineTableValueEnd(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when isWhitespace(r): {
        return lexSkip(Ꮡlx, new stateFn(lexInlineTableValueEnd));
    }
    case {} when isNL(r): {
        return lexSkip(Ꮡlx, new stateFn(lexInlineTableValueEnd));
    }
    case {} when r is '#': {
        lx.push(new stateFn(lexInlineTableValueEnd));
        return lexCommentStart;
    }
    case {} when r is ',': {
        lx.ignore();
        Ꮡlx.skip(isWhitespace);
        if (Ꮡlx.peek() == '}') {
            return lexInlineTableValueEnd;
        }
        return lexInlineTableValue;
    }
    case {} when r is '}': {
        return lexInlineTableEnd;
    }
    default: {
        return Ꮡlx.errorf("expected a comma or an inline table terminator '}', but got %s instead", runeOrEOF(r));
    }}

}

internal static @string runeOrEOF(rune r) {
    if (r == eof) {
        return "end of file";
    }
    return "'"u8 + ((@string)r) + "'"u8;
}

internal static stateFn lexInlineTableEnd(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    lx.ignore();
    Ꮡlx.emit(itemInlineTableEnd);
    return lx.pop();
}

internal static stateFn lexString(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when r == eof: {
        return Ꮡlx.errorf(@"unexpected EOF; expected '""'");
    }
    case {} when isNL(r): {
        return Ꮡlx.errorPrevLine(new errLexStringNL());
    }
    case {} when r is '\\': {
        lx.push(new stateFn(lexString));
        return lexStringEscape;
    }
    case {} when r is '"': {
        lx.backup();
        if (lx.esc) {
            lx.esc = false;
            Ꮡlx.emit(itemStringEsc);
        } else {
            Ꮡlx.emit(itemString);
        }
        Ꮡlx.next();
        lx.ignore();
        return lx.pop();
    }}

    return lexString;
}

internal static stateFn lexMultilineString(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (r) {
    default: {
        return lexMultilineString;
    }
    case var ᴛ when ᴛ == eof: {
        return Ꮡlx.errorf(@"unexpected EOF; expected '""""""'");
    }
    case '\\': {
        return lexMultilineStringEscape;
    }
    case '"': {
        if (Ꮡlx.accept('"')) {
            if (Ꮡlx.accept('"')) {
                if (Ꮡlx.peek() == '"') {
                    if (strings.HasSuffix(lx.current(), @"""""""""""") && !strings.HasSuffix(lx.current(), @"\""""""""""")) {
                        return Ꮡlx.errorf(@"unexpected '""""""""""""'");
                    }
                    lx.backup();
                    lx.backup();
                    return lexMultilineString;
                }

                lx.backup();
                lx.backup();
                lx.backup();
                lx.esc = false;
                Ꮡlx.emit(itemMultilineString);
                Ꮡlx.next();
                Ꮡlx.next();
                Ꮡlx.next();
                lx.ignore();
                return lx.pop();
            }
            lx.backup();
        }
        return lexMultilineString;
    }}

}

internal static stateFn lexRawString(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (ᐧ) {
    default: {
        return lexRawString;
    }
    case {} when r == eof: {
        return Ꮡlx.errorf(@"unexpected EOF; expected ""'""");
    }
    case {} when isNL(r): {
        return Ꮡlx.errorPrevLine(new errLexStringNL());
    }
    case {} when r is '\'': {
        lx.backup();
        Ꮡlx.emit(itemRawString);
        Ꮡlx.next();
        lx.ignore();
        return lx.pop();
    }}

}

internal static stateFn lexMultilineRawString(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (r) {
    default: {
        return lexMultilineRawString;
    }
    case var ᴛ when ᴛ == eof: {
        return Ꮡlx.errorf(@"unexpected EOF; expected ""'''""");
    }
    case '\'': {
        if (Ꮡlx.accept('\'')) {
            if (Ꮡlx.accept('\'')) {
                if (Ꮡlx.peek() == '\'') {
                    if (strings.HasSuffix(lx.current(), "'''''")) {
                        return Ꮡlx.errorf(@"unexpected ""''''''""");
                    }
                    lx.backup();
                    lx.backup();
                    return lexMultilineRawString;
                }

                lx.backup();
                lx.backup();
                lx.backup();
                Ꮡlx.emit(itemRawMultilineString);
                Ꮡlx.next();
                Ꮡlx.next();
                Ꮡlx.next();
                lx.ignore();
                return lx.pop();
            }
            lx.backup();
        }
        return lexMultilineRawString;
    }}

}

internal static stateFn lexMultilineStringEscape(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    if (isNL(Ꮡlx.next())) {
        return lexMultilineString;
    }
    lx.backup();
    lx.push(new stateFn(lexMultilineString));
    return lexStringEscape(Ꮡlx);
}

internal static stateFn lexStringEscape(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    lx.esc = true;
    var r = Ꮡlx.next();
    var matchᴛ1 = false;
    if (r is 'e') { matchᴛ1 = true;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && r is 'b') { matchᴛ1 = true;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && r is 't') { matchᴛ1 = true;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && r is 'n') { matchᴛ1 = true;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && r is 'f') { matchᴛ1 = true;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && r is 'r') { matchᴛ1 = true;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && r is '"') { matchᴛ1 = true;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && (r is ' ' or '\t')) { matchᴛ1 = true;
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && r is '\\') { matchᴛ1 = true;
        return lx.pop();
    }
    if (r is 'x') { matchᴛ1 = true;
        return lexHexEscape;
    }
    if (r is 'u') {
        return lexShortUnicodeEscape;
    }
    if (r is 'U') { matchᴛ1 = true;
        return lexLongUnicodeEscape;
    }

    return Ꮡlx.error(new errLexEscape(r));
}

internal static stateFn lexHexEscape(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    rune r = default;
    for (nint i = 0; i < 2; i++) {
        r = Ꮡlx.next();
        if (!isHex(r)) {
            return Ꮡlx.errorf(@"expected two hexadecimal digits after '\x', but got %q instead", lx.current());
        }
    }
    return lx.pop();
}

internal static stateFn lexShortUnicodeEscape(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    rune r = default;
    for (nint i = 0; i < 4; i++) {
        r = Ꮡlx.next();
        if (!isHex(r)) {
            return Ꮡlx.errorf(@"expected four hexadecimal digits after '\u', but got %q instead", lx.current());
        }
    }
    return lx.pop();
}

internal static stateFn lexLongUnicodeEscape(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    rune r = default;
    for (nint i = 0; i < 8; i++) {
        r = Ꮡlx.next();
        if (!isHex(r)) {
            return Ꮡlx.errorf(@"expected eight hexadecimal digits after '\U', but got %q instead", lx.current());
        }
    }
    return lx.pop();
}

internal static stateFn lexNumberOrDateStart(ж<lexer> lx) {
    if (lx.next() == '0') {
        return lexBaseNumberOrDate;
    }
    return lexNumberOrDate;
}

internal static stateFn lexNumberOrDate(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    if (isDigit(r)) {
        return lexNumberOrDate;
    }
    switch (r) {
    case '-' or ':': {
        return lexDatetime;
    }
    case '_': {
        return lexDecimalNumber;
    }
    case '.' or 'e' or 'E': {
        return lexFloat;
    }}

    lx.backup();
    Ꮡlx.emit(itemInteger);
    return lx.pop();
}

internal static stateFn lexDatetime(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    if (isDigit(r)) {
        return lexDatetime;
    }
    switch (r) {
    case '-' or ':' or 'T' or 't' or ' ' or '.' or 'Z' or 'z' or '+': {
        return lexDatetime;
    }}

    lx.backup();
    Ꮡlx.emitTrim(itemDatetime);
    return lx.pop();
}

internal static stateFn lexHexInteger(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    if (isHex(r)) {
        return lexHexInteger;
    }
    switch (r) {
    case '_': {
        return lexHexInteger;
    }}

    lx.backup();
    Ꮡlx.emit(itemInteger);
    return lx.pop();
}

internal static stateFn lexOctalInteger(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    if (isOctal(r)) {
        return lexOctalInteger;
    }
    switch (r) {
    case '_': {
        return lexOctalInteger;
    }}

    lx.backup();
    Ꮡlx.emit(itemInteger);
    return lx.pop();
}

internal static stateFn lexBinaryInteger(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    if (isBinary(r)) {
        return lexBinaryInteger;
    }
    switch (r) {
    case '_': {
        return lexBinaryInteger;
    }}

    lx.backup();
    Ꮡlx.emit(itemInteger);
    return lx.pop();
}

internal static stateFn lexDecimalNumber(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    if (isDigit(r)) {
        return lexDecimalNumber;
    }
    switch (r) {
    case '.' or 'e' or 'E': {
        return lexFloat;
    }
    case '_': {
        return lexDecimalNumber;
    }}

    lx.backup();
    Ꮡlx.emit(itemInteger);
    return lx.pop();
}

internal static stateFn lexDecimalNumberStart(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();

    switch (r) {
    case 'i': {
        if (!Ꮡlx.accept('n') || !Ꮡlx.accept('f')) {
            return Ꮡlx.errorf("invalid float: '%s'", lx.current());
        }
        Ꮡlx.emit(itemFloat);
        return lx.pop();
    }
    case 'n': {
        if (!Ꮡlx.accept('a') || !Ꮡlx.accept('n')) {
            return Ꮡlx.errorf("invalid float: '%s'", lx.current());
        }
        Ꮡlx.emit(itemFloat);
        return lx.pop();
    }
    case '0': {
        var p = Ꮡlx.peek();
        switch (p) {
        case 'b' or 'o' or 'x': {
            return Ꮡlx.errorf("cannot use sign with non-decimal numbers: '%s%c'", lx.current(), p);
        }}

        break;
    }
    case '.': {
        return Ꮡlx.errorf("floats must start with a digit, not '.'");
    }}

    if (isDigit(r)) {
        return lexDecimalNumber;
    }

    return Ꮡlx.errorf("expected a digit but got %q", r);
}

internal static stateFn lexBaseNumberOrDate(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    if (isDigit(r)) {
        return lexNumberOrDate;
    }
    switch (r) {
    case '_': {
        return lexDecimalNumber;
    }
    case '.' or 'e' or 'E': {
        return lexFloat;
    }
    case 'b': {
        r = Ꮡlx.peek();
        if (!isBinary(r)) {
            Ꮡlx.errorf("not a binary number: '%s%c'", lx.current(), r);
        }
        return lexBinaryInteger;
    }
    case 'o': {
        r = Ꮡlx.peek();
        if (!isOctal(r)) {
            Ꮡlx.errorf("not an octal number: '%s%c'", lx.current(), r);
        }
        return lexOctalInteger;
    }
    case 'x': {
        r = Ꮡlx.peek();
        if (!isHex(r)) {
            Ꮡlx.errorf("not a hexadecimal number: '%s%c'", lx.current(), r);
        }
        return lexHexInteger;
    }}

    lx.backup();
    Ꮡlx.emit(itemInteger);
    return lx.pop();
}

internal static stateFn lexFloat(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    if (isDigit(r)) {
        return lexFloat;
    }
    switch (r) {
    case '_' or '.' or '-' or '+' or 'e' or 'E': {
        return lexFloat;
    }}

    lx.backup();
    Ꮡlx.emit(itemFloat);
    return lx.pop();
}

internal static stateFn lexBool(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();
    var rsᴷ = new stackAppend<rune>();

    slice<rune> rs = default;
    for (;;) {
        var r = Ꮡlx.next();
        if (!unicode.IsLetter(r)) {
            lx.backup();
            break;
        }
        rs = append(rsᴷ, rs, r);
    }
    @string s = (@string)rs;
    switch (ᐧ) {
    case {} when s == "true"u8 || s == "false"u8: {
        Ꮡlx.emit(itemBool);
        return lx.pop();
    }}

    return Ꮡlx.errorf("expected value but found %q instead", s);
}

internal static stateFn lexCommentStart(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    lx.ignore();
    Ꮡlx.emit(itemCommentStart);
    return lexComment;
}

internal static stateFn lexComment(ж<lexer> Ꮡlx) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    var r = Ꮡlx.next();
    switch (ᐧ) {
    case {} when isNL(r) || r == eof: {
        lx.backup();
        Ꮡlx.emit(itemText);
        return lx.pop();
    }
    default: {
        return lexComment;
    }}

}

internal static stateFn lexSkip(ж<lexer> Ꮡlx, stateFn nextState) {
    ref var lx = ref Ꮡlx.DerefOrNull();

    lx.ignore();
    return nextState;
}

internal static @string String⁔(/*this*/ stateFn s) {
    if (s == nil) {
        return "<nil>";
    }
    @string name = runtime.FuncForPC(reflect.ValueOf((s).OrTypedNilFunc()).Pointer()).Name();
    nint i = strings.LastIndexByte(name, (byte)'.'); if (i > -1) {
        name = name.slice(i + 1);
    }
    return name + "()"u8;
}

internal static @string String⁔(/*this*/ itemType itype) {
    switch (itype) {
    case var ᴛ when ᴛ == itemError: {
        return "Error";
    }
    case var ᴛ when ᴛ == itemEOF: {
        return "EOF";
    }
    case var ᴛ when ᴛ == itemText: {
        return "Text";
    }
    case var ᴛ when ᴛ == itemString || ᴛ == itemStringEsc || ᴛ == itemRawString || ᴛ == itemMultilineString || ᴛ == itemRawMultilineString: {
        return "String";
    }
    case var ᴛ when ᴛ == itemBool: {
        return "Bool";
    }
    case var ᴛ when ᴛ == itemInteger: {
        return "Integer";
    }
    case var ᴛ when ᴛ == itemFloat: {
        return "Float";
    }
    case var ᴛ when ᴛ == itemDatetime: {
        return "DateTime";
    }
    case var ᴛ when ᴛ == itemArray: {
        return "Array";
    }
    case var ᴛ when ᴛ == itemArrayEnd: {
        return "ArrayEnd";
    }
    case var ᴛ when ᴛ == itemTableStart: {
        return "TableStart";
    }
    case var ᴛ when ᴛ == itemTableEnd: {
        return "TableEnd";
    }
    case var ᴛ when ᴛ == itemArrayTableStart: {
        return "ArrayTableStart";
    }
    case var ᴛ when ᴛ == itemArrayTableEnd: {
        return "ArrayTableEnd";
    }
    case var ᴛ when ᴛ == itemKeyStart: {
        return "KeyStart";
    }
    case var ᴛ when ᴛ == itemKeyEnd: {
        return "KeyEnd";
    }
    case var ᴛ when ᴛ == itemCommentStart: {
        return "CommentStart";
    }
    case var ᴛ when ᴛ == itemInlineTableStart: {
        return "InlineTableStart";
    }
    case var ᴛ when ᴛ == itemInlineTableEnd: {
        return "InlineTableEnd";
    }}

    throw panic(fmt.Sprintf("BUG: Unknown type '%d'."u8, (nint)itype));
}

internal static @string String⁔(/*this*/ item item) {
    return fmt.Sprintf("(%s, %s)"u8, item.typ, item.val);
}

internal static bool isWhitespace(rune r) { return r == '\t' || r == ' '; }
internal static bool isNL(rune r) { return r == '\n' || r == '\r'; }
internal static bool isControl(rune r) {
    switch (r) {
    case '\t' or '\r' or '\n': {
        return false;
    }
    default: {
        return (r >= 0x00 && r <= 0x1f) || r == 0x7f;
    }}

}
internal static bool isDigit(rune r) { return r >= '0' && r <= '9'; }
internal static bool isBinary(rune r) { return r == '0' || r == '1'; }
internal static bool isOctal(rune r) { return r >= '0' && r <= '7'; }
internal static bool isHex(rune r) { return (r >= '0' && r <= '9') || ((r | 0x20) >= 'a' && (r | 0x20) <= 'f'); }
internal static bool isBareKeyChar(rune r) {
    return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-';
}

} // end toml_package
