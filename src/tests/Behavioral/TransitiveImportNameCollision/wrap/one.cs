namespace go.TransitiveImportNameCollision;

using fmt = fmt_package;
using conn = go.TransitiveImportNameCollision.conn_package;
using go.TransitiveImportNameCollision;
using go.TransitiveImportNameCollision.next;
using stats = go.TransitiveImportNameCollision.next.stats_package;

partial class wrap_package {

partial struct counted {
    /*embed*/ public go.TransitiveImportNameCollision.conn_package.Counter Counter;
    internal nint n;
}

// Go method set entry for the promoted 'Counter.Recorder()' - provided ONLY by the embedded
// interface field in *counted's method set; see the pointer-only satisfaction record.
internal static stats.Recorder Recorder⁔(/*this*/ counted recvᴛ) => recvᴛ.Counter.Recorder();

internal static @string Close⁔(/*this*/ ref counted c) {
    c.n++;
    return "counted";
}

public static partial void One() {
    var c = Ꮡ(new counted(Counter: conn.NewCounter()));
    conn.Counter i = new countedжCounter(c);
    fmt.Println("one:", (~c).Counter.Recorder().Count(), i.Recorder().Count(), i.Close(), c.n);
}

} // end wrap_package
