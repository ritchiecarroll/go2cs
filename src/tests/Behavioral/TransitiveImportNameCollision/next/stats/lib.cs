namespace go.TransitiveImportNameCollision.next;

partial class stats_package {

partial interface Recorder {
    nint Count();
}

partial struct Fixed /*num:nint*/;

internal static nint Count⁔(/*this*/ Fixed f) { return (nint)f; }

} // end stats_package
