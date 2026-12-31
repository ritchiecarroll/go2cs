global using NullTime = go.database.sql_package.NullTime;

namespace go.github.com.lib;

using bytes = bytes_package;
using sql = database.sql_package;
using pqerror = go.github.com.lib.pq.pqerror_package;
using database;
using go.github.com.lib.pq;
using ꓸꓸꓸstring = variadic<@string>;

partial class pq_package {

public static readonly @string Efatal = "FATAL";
public static readonly @string Epanic = "PANIC";
public static readonly @string Ewarning = "WARNING";
public static readonly @string Enotice = "NOTICE";
public static readonly @string Edebug = "DEBUG";
public static readonly @string Einfo = "INFO";
public static readonly @string Elog = "LOG";

partial interface PGError {
    @string Error();
    bool Fatal();
    @string /*v*/ Get(byte k);
}

internal static @string /*v*/ Get⁔(/*this*/ ref Error e, byte k) {
    switch (k) {
    case (byte)'S': {
        return e.Severity;
    }
    case (byte)'C': {
        return (@string)e.Code;
    }
    case (byte)'M': {
        return e.Message;
    }
    case (byte)'D': {
        return e.Detail;
    }
    case (byte)'H': {
        return e.Hint;
    }
    case (byte)'P': {
        return e.Position;
    }
    case (byte)'p': {
        return e.InternalPosition;
    }
    case (byte)'q': {
        return e.InternalQuery;
    }
    case (byte)'W': {
        return e.Where;
    }
    case (byte)'s': {
        return e.Schema;
    }
    case (byte)'t': {
        return e.Table;
    }
    case (byte)'c': {
        return e.Column;
    }
    case (byte)'d': {
        return e.DataTypeName;
    }
    case (byte)'n': {
        return e.Constraint;
    }
    case (byte)'F': {
        return e.File;
    }
    case (byte)'L': {
        return e.Line;
    }
    case (byte)'R': {
        return e.Routine;
    }}

    return "";
}

public static (@string, error) ParseURL(@string url) { return convertURL(url); }

public static @string CopyIn(@string table, params ꓸꓸꓸstring columnsʗp) {
    var columns = columnsʗp;

    var b = bytes.NewBufferString("COPY ");
    BufferQuoteIdentifier(table, b);
    makeStmt(b, columns.ꓸꓸꓸ);
    return b.String();
}

public static @string CopyInSchema(@string schema, @string table, params ꓸꓸꓸstring columnsʗp) {
    var columns = columnsʗp;

    var b = bytes.NewBufferString("COPY ");
    BufferQuoteIdentifier(schema, b);
    b.WriteRune('.');
    BufferQuoteIdentifier(table, b);
    makeStmt(b, columns.ꓸꓸꓸ);
    return b.String();
}

internal static void makeStmt(ж<bytes.Buffer> Ꮡb, params ꓸꓸꓸstring columnsʗp) {
    var columns = columnsʗp.sslice();
    ref var b = ref Ꮡb.DerefOrNull();

    if (len(columns) == 0) {
        b.WriteString(" FROM STDIN");
        return;
    }
    b.WriteString(" (");
    foreach (var (i, col) in range(columns)) {
        if (i != 0) {
            b.WriteString(", ");
        }
        BufferQuoteIdentifier(col, Ꮡb);
    }
    b.WriteString(") FROM STDIN");
}

} // end pq_package
