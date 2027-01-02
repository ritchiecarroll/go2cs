namespace go.TransitiveImportNameCollision;

using fmt = fmt_package;
using stats = go.TransitiveImportNameCollision.old.stats_package;
using go.TransitiveImportNameCollision.old;

partial class wrap_package {

partial struct tagger {
    internal stats.Handler h;
}

internal static (stats.Handler, bool) with⁔(/*this*/ tagger t, stats.Handler h) { return (h, t.h == nil); }

public static partial void Sibling() {
    var (h, first) = new tagger().with((stats.Tagged)(@string)"sibling");
    fmt.Println("sibling:", h.Tag(), first);
}

} // end wrap_package
