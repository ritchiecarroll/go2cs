namespace go.CallerAcrossAnInterface;

using runtime = runtime_package;

partial class sink_package {

partial struct Text {
    public nint N;
}

internal static partial @string Info⁔(/*this*/ ref Text t, @string msg) {
    var (pc, _, _, _) = runtime.Caller(2);
    return runtime.FuncForPC(pc).Name();
}

} // end sink_package
