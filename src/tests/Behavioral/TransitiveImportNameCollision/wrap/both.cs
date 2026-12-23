namespace go.TransitiveImportNameCollision;

using fmt = fmt_package;
using conn = go.TransitiveImportNameCollision.conn_package;
using go.TransitiveImportNameCollision;
using go.TransitiveImportNameCollision.next;
using go.TransitiveImportNameCollision.old;
using stats = go.TransitiveImportNameCollision.old.stats_package;

partial class wrap_package {

partial struct wrapped {
    /*embed*/ public go.TransitiveImportNameCollision.conn_package.Conn Conn;
    internal nint n;
}

// Go method set entry for the promoted 'Conn.Handler()' - provided ONLY by the embedded
// interface field in *wrapped's method set; see the pointer-only satisfaction record.
internal static stats.Handler Handler⁔(/*this*/ wrapped recvᴛ) => recvᴛ.Conn.Handler();

// Go method set entry for the promoted 'Conn.Recorder()' - provided ONLY by the embedded
// interface field in *wrapped's method set; see the pointer-only satisfaction record.
internal static global::go.TransitiveImportNameCollision.next.stats_package.Recorder Recorder⁔(/*this*/ wrapped recvᴛ) => recvᴛ.Conn.Recorder();

internal static @string Close⁔(/*this*/ ref wrapped w) {
    w.n++;
    return "wrapped";
}

public static partial void Both() {
    var w = Ꮡ(new wrapped(conn.New(), 1));
    var (h, r) = ((~w).Conn.Handler(), (~w).Conn.Recorder());
    fmt.Println("both:", h.Tag(), r.Count() + w.n);

    conn.Conn c = new wrappedжConn(w);
    fmt.Println("through the interface:", c.Handler().Tag(), c.Recorder().Count(), c.Close(), w.n);
}

} // end wrap_package
