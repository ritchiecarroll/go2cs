global using ErrorCode = go.github.com.lib.pq.pqerror_package.Code;
global using ErrorClass = go.github.com.lib.pq.pqerror_package.Class;

namespace go.github.com.lib;

using driver = database.sql.driver_package;
using fmt = fmt_package;
using io = io_package;
using net = net_package;
using runtime = runtime_package;
using strconv = strconv_package;
using strings = strings_package;
using utf8 = go.unicode.utf8_package;
using pqerror = go.github.com.lib.pq.pqerror_package;
using database.sql;
using go.github.com.lib.pq;
using go.unicode;
using ꓸꓸꓸstring = variadic<@string>;

partial class pq_package {

partial struct Error {
    public @string Severity;
    public pqerror.Code Code;
    public @string Message;
    public @string Detail;
    public @string Hint;
    public @string Position;
    public @string InternalPosition;
    public @string InternalQuery;
    public @string Where;
    public @string Schema;
    public @string Table;
    public @string Column;
    public @string DataTypeName;
    public @string Constraint;
    public @string File;
    public @string Line;
    public @string Routine;
    internal @string query;
}

internal static ж<Error> parseError(ж<readBuf> Ꮡr, @string q) {
    ref var r = ref Ꮡr.DerefOrNull();

    var err = Ꮡ(new Error(query: q));
    for (var t = r.@byte(); t != 0; t = r.@byte()) {
        @string msg = r.@string();
        switch (t) {
        case (byte)'S': {
            err.Severity = msg;
            break;
        }
        case (byte)'C': {
            err.Code = (pqerror.Code)msg;
            break;
        }
        case (byte)'M': {
            err.Message = msg;
            break;
        }
        case (byte)'D': {
            err.Detail = msg;
            break;
        }
        case (byte)'H': {
            err.Hint = msg;
            break;
        }
        case (byte)'P': {
            err.Position = msg;
            break;
        }
        case (byte)'p': {
            err.InternalPosition = msg;
            break;
        }
        case (byte)'q': {
            err.InternalQuery = msg;
            break;
        }
        case (byte)'W': {
            err.Where = msg;
            break;
        }
        case (byte)'s': {
            err.Schema = msg;
            break;
        }
        case (byte)'t': {
            err.Table = msg;
            break;
        }
        case (byte)'c': {
            err.Column = msg;
            break;
        }
        case (byte)'d': {
            err.DataTypeName = msg;
            break;
        }
        case (byte)'n': {
            err.Constraint = msg;
            break;
        }
        case (byte)'F': {
            err.File = msg;
            break;
        }
        case (byte)'L': {
            err.Line = msg;
            break;
        }
        case (byte)'R': {
            err.Routine = msg;
            break;
        }}

    }
    return err;
}

internal static bool Fatal⁔(/*this*/ ref Error e) { return e.Severity == pqerror.SeverityFatal; }

internal static @string SQLState⁔(/*this*/ ref Error e) { return (@string)e.Code; }

internal static @string Error⁔(/*this*/ ref Error e) {
    @string msg = e.Message;
    if (e.query != ""u8 && e.Position != ""u8) {
        var (pos, err) = strconv.Atoi(e.Position);
        if (err == nil) {
            var lines = strings.Split(e.query, "\n");
            var (line, col) = posToLine(pos, lines);
            if (len(lines) == 1) {
                msg += " at column "u8 + strconv.Itoa(col);
            } else {
                msg += " at position "u8 + strconv.Itoa(line) + ":"u8 + strconv.Itoa(col);
            }
        }
    }

    if (e.Code != ""u8) {
        return "pq: "u8 + msg + " ("u8 + ((@string)e.Code) + ")"u8;
    }
    return "pq: "u8 + msg;
}

internal static @string ErrorWithDetail⁔(/*this*/ ref Error e) {
    var b = @new<strings.Builder>();
    b.Grow(len(e.Message) + len(e.Detail) + len(e.Hint) + 30);
    b.WriteString("ERROR:   ");
    b.WriteString(e.Message);
    if (e.Code != ""u8) {
        b.WriteString(" (");
        b.WriteString((@string)e.Code);
        b.WriteByte((byte)')');
    }
    if (e.Detail != ""u8) {
        b.WriteString("\nDETAIL:  ");
        b.WriteString(e.Detail);
    }
    if (e.Hint != ""u8) {
        b.WriteString("\nHINT:    ");
        b.WriteString(e.Hint);
    }

    if (e.query != ""u8 && e.Position != ""u8) {
        b.Grow(512);
        var (pos, err) = strconv.Atoi(e.Position);
        if (err != nil) {
            return b.String();
        }
        var lines = strings.Split(e.query, "\n");
        var (line, col) = posToLine(pos, lines);

        fmt.Fprintf(new strings_BuilderжWriter(b), "\nCONTEXT: line %d, column %d:\n\n"u8, line, col);
        if (line > 2) {
            fmt.Fprintf(new strings_BuilderжWriter(b), "% 7d | %s\n"u8, line - 2, expandTab(lines[line - 3]));
        }
        if (line > 1) {
            fmt.Fprintf(new strings_BuilderжWriter(b), "% 7d | %s\n"u8, line - 1, expandTab(lines[line - 2]));
        }
        @string expanded = expandTab(lines[line - 1]);
        nint diff = len(expanded) - len(lines[line - 1]);
        fmt.Fprintf(new strings_BuilderжWriter(b), "% 7d | %s\n"u8, line, expanded);
        fmt.Fprintf(new strings_BuilderжWriter(b), "% 10s%s%s\n"u8, "", strings.Repeat(" ", col - 1 + diff), "^");
    }

    return b.String();
}

internal static (nint line, nint col) posToLine(nint pos, slice<@string> lines) {
    nint line = default;
    nint col = default;

    nint read = 0;
    foreach (var i in range(len(lines))) {
        line++;
        nint ll = utf8.RuneCountInString(lines[i]) + 1;
        if (read + ll >= pos) {
            col = max(pos - read, 1);
            break;
        }
        read += ll;
    }
    return (line, col);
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

internal static error handleError⁔(/*this*/ ж<conn> Ꮡcn, error reported, params ꓸꓸꓸstring queryʗp) {
    var query = queryʗp.sslice();

    switch (reported.type()) {
    case null: {
        return default;
    }
    case {} ᴛ0 when ᴛ0._<runtime.Error>(out var _):
    case ж<net.OpError> _: {
        var err = reported;
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        break;
    }
    case ж<safeRetryError> err: {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        reported = driver.ErrBadConn;
        break;
    }
    case ж<Error> err: {
        if (len(query) > 0 && query[0] != "") {
            err.query = query[0];
            reported = new Errorжerror(err);
        }
        if (err.Fatal()) {
            reported = driver.ErrBadConn;
        }
        break;
    }
    case {} Δerr when Δerr._<error>(out var err): {
        if (AreEqual(err, io.EOF) || AreEqual(err, io.ErrUnexpectedEOF) || err.Error() == "remote error: handshake failure"u8) {
            reported = driver.ErrBadConn;
        }
        break;
    }
    default: {
        var err = reported;
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
        reported = fmt.Errorf("pq: unknown error %T: %[1]s"u8, err);
        break;
    }}

    if (AreEqual(reported, driver.ErrBadConn)) {
        Ꮡcn.Ꮡerr.set(driver.ErrBadConn);
    }
    return reported;
}

} // end pq_package
