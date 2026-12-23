namespace go.TransitiveImportNameCollision;

using fmt = fmt_package;
using conn = go.TransitiveImportNameCollision.conn_package;
using go.TransitiveImportNameCollision;
using go.TransitiveImportNameCollision.next;
using go.TransitiveImportNameCollision.old;
using stats = go.TransitiveImportNameCollision.next.stats_package;

partial class wrap_package {

partial struct mixed {
    /*embed*/ public go.TransitiveImportNameCollision.conn_package.Mixer Mixer;
    internal nint n;
}

// Go method set entry for the promoted 'Mixer.Back()' - provided ONLY by the embedded
// interface field in *mixed's method set; see the pointer-only satisfaction record.
internal static global::go.TransitiveImportNameCollision.old.stats_package.Handler Back⁔(/*this*/ mixed recvᴛ, stats.Recorder r) => recvᴛ.Mixer.Back(r);

// Go method set entry for the promoted 'Mixer.Mix()' - provided ONLY by the embedded
// interface field in *mixed's method set; see the pointer-only satisfaction record.
internal static stats.Recorder Mix⁔(/*this*/ mixed recvᴛ, global::go.TransitiveImportNameCollision.old.stats_package.Handler h) => recvᴛ.Mixer.Mix(h);

internal static @string Close⁔(/*this*/ ref mixed m) {
    m.n++;
    return "mixed";
}

public static partial void Mixed() {
    var m = Ꮡ(new mixed(Mixer: conn.NewMixer()));
    conn.Mixer i = new mixedжMixer(m);
    var r = (~m).Mixer.Mix(conn.New().Handler());
    fmt.Println("mixed:", r.Count(), i.Back(r).Tag(), (~m).Mixer.Back(conn.New().Recorder()).Tag(), i.Close(), m.n);
}

} // end wrap_package
