namespace go.TransitiveImportNameCollision;

using nextstats = go.TransitiveImportNameCollision.next.stats_package;
using stats = go.TransitiveImportNameCollision.old.stats_package;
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

partial struct impl {
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string handlerˢ = "handler"u8;

internal static stats.Handler Handler⁔(/*this*/ impl _) { return ((stats.Tagged)(@string)handlerˢ); }
internal static nextstats.Recorder Recorder⁔(/*this*/ impl _) { return ((nextstats.Fixed)42); }

internal static @string Close⁔(/*this*/ impl _) { return "impl"; }

public static Conn New() { return new impl(); }
public static Counter NewCounter() { return new impl(); }

} // end conn_package
