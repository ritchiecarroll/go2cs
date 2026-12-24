namespace go.AdapterOfSameNamePackage.smithy;

using fmt = fmt_package;

partial class http_package {

partial struct ResponseError {
    public nint Status;
    public error Err;
}

internal static @string Error⁔(/*this*/ ref ResponseError e) { return fmt.Sprintf("http %d: %v"u8, e.Status, e.Err); }
internal static error Unwrap⁔(/*this*/ ref ResponseError e) { return e.Err; }
internal static nint StatusCode⁔(/*this*/ ref ResponseError e) { return e.Status; }

partial struct Code {
    public nint N;
}

internal static @string Error⁔(/*this*/ Code c) { return fmt.Sprint("smithy code ", c.N); }

} // end http_package
