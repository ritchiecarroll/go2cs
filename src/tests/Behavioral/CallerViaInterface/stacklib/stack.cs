namespace go.CallerViaInterface;

using fmt = fmt_package;
using filepath = path.filepath_package;
using runtime = runtime_package;
using path;

partial class stacklib_package {

public static partial @string Capture(nint skip) {
    var pcs = new slice<uintptr>(1);
    nint n = runtime.Callers(skip + 2, pcs);
    if (n == 0) {
        return "???";
    }
    var (frame, _) = runtime.CallersFrames(pcs.slice(0, n)).Next();
    return fmt.Sprintf("%s:%d"u8, filepath.Base(frame.File), frame.Line);
}

public static partial @string Take(nint skip) {
    @string frame = Capture(skip + 1);
    if (frame == "???"u8) {
        return "no frame";
    }
    return frame;
}

} // end stacklib_package
