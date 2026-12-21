namespace go.ValueAdapterIfaceNameCollision;

partial class event_package {

partial interface Recorder {
    nint Record();
}

public static partial nint Twice(Recorder r) { return 2 * r.Record(); }

} // end event_package
