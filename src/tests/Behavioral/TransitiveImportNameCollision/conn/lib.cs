namespace go.TransitiveImportNameCollision;

using nextstats = go.TransitiveImportNameCollision.next.stats_package;
using stats = go.TransitiveImportNameCollision.old.stats_package;
using go.TransitiveImportNameCollision.next;
using go.TransitiveImportNameCollision.old;

partial class conn_package {

partial interface Conn {
    stats.Handler Handler();
    nextstats.Recorder Recorder();
    @string Close();
}

partial interface Counter {
    nextstats.Recorder Recorder();
    @string Close();
}

partial interface Mixer {
    stats.Handler Back(nextstats.Recorder r);
    nextstats.Recorder Mix(stats.Handler h);
    @string Close();
}

partial struct impl {
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string handlerˢ = "handler"u8;

internal static stats.Handler Handler⁔(/*this*/ impl _) { return ((stats.Tagged)(@string)handlerˢ); }
internal static nextstats.Recorder Recorder⁔(/*this*/ impl _) { return ((nextstats.Fixed)42); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string moreˢ = "more"u8;
private static readonly @string lessˢ = "less"u8;

internal static partial stats.Handler Back⁔(/*this*/ impl _, nextstats.Recorder r) {
    if (r.Count() > 20) {
        return ((stats.Tagged)(@string)moreˢ);
    }

    return ((stats.Tagged)(@string)lessˢ);
}

internal static partial nextstats.Recorder Mix⁔(/*this*/ impl _, stats.Handler h) { return ((nextstats.Fixed)len(h.Tag())); }

internal static @string Close⁔(/*this*/ impl _) { return "impl"; }

public static Conn New() { return new impl(); }
public static Counter NewCounter() { return new impl(); }
public static Mixer NewMixer() { return new impl(); }

} // end conn_package
