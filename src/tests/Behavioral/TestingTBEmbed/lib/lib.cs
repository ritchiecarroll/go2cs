namespace go.TestingTBEmbed;

using testing = testing_package;
using context = context_package;
using io = io_package;
using ꓸꓸꓸany = variadic<any>;

partial class lib_package {

partial struct Recorder {
    /*embed*/ public testing_package.TB TB;
    internal nint count;
}

// Go method set entry for the promoted 'TB.ArtifactDir()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static @string ArtifactDir⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.ArtifactDir();

// Go method set entry for the promoted 'TB.Attr()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Attr⁔(/*this*/ Recorder recvᴛ, @string key, @string value) => recvᴛ.TB.Attr(key, value);

// Go method set entry for the promoted 'TB.Chdir()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Chdir⁔(/*this*/ Recorder recvᴛ, @string dir) => recvᴛ.TB.Chdir(dir);

// Go method set entry for the promoted 'TB.Cleanup()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Cleanup⁔(/*this*/ Recorder recvᴛ, Action arg1ᴛ) => recvᴛ.TB.Cleanup(arg1ᴛ);

// Go method set entry for the promoted 'TB.Context()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static context.Context Context⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.Context();

// Go method set entry for the promoted 'TB.Error()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Error⁔(/*this*/ Recorder recvᴛ, params ꓸꓸꓸany argsʗp) => recvᴛ.TB.Error(argsʗp);

// Go method set entry for the promoted 'TB.Fail()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Fail⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.Fail();

// Go method set entry for the promoted 'TB.FailNow()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void FailNow⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.FailNow();

// Go method set entry for the promoted 'TB.Failed()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static bool Failed⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.Failed();

// Go method set entry for the promoted 'TB.Fatal()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Fatal⁔(/*this*/ Recorder recvᴛ, params ꓸꓸꓸany argsʗp) => recvᴛ.TB.Fatal(argsʗp);

// Go method set entry for the promoted 'TB.Fatalf()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Fatalf⁔(/*this*/ Recorder recvᴛ, @string format, params ꓸꓸꓸany argsʗp) => recvᴛ.TB.Fatalf(format, argsʗp);

// Go method set entry for the promoted 'TB.Helper()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Helper⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.Helper();

// Go method set entry for the promoted 'TB.Log()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Log⁔(/*this*/ Recorder recvᴛ, params ꓸꓸꓸany argsʗp) => recvᴛ.TB.Log(argsʗp);

// Go method set entry for the promoted 'TB.Logf()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Logf⁔(/*this*/ Recorder recvᴛ, @string format, params ꓸꓸꓸany argsʗp) => recvᴛ.TB.Logf(format, argsʗp);

// Go method set entry for the promoted 'TB.Output()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static io.Writer Output⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.Output();

// Go method set entry for the promoted 'TB.Setenv()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Setenv⁔(/*this*/ Recorder recvᴛ, @string key, @string value) => recvᴛ.TB.Setenv(key, value);

// Go method set entry for the promoted 'TB.Skip()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Skip⁔(/*this*/ Recorder recvᴛ, params ꓸꓸꓸany argsʗp) => recvᴛ.TB.Skip(argsʗp);

// Go method set entry for the promoted 'TB.SkipNow()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void SkipNow⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.SkipNow();

// Go method set entry for the promoted 'TB.Skipf()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void Skipf⁔(/*this*/ Recorder recvᴛ, @string format, params ꓸꓸꓸany argsʗp) => recvᴛ.TB.Skipf(format, argsʗp);

// Go method set entry for the promoted 'TB.Skipped()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static bool Skipped⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.Skipped();

// Go method set entry for the promoted 'TB.TempDir()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static @string TempDir⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.TempDir();

// Go method set entry for the promoted 'TB.@private()' - provided ONLY by the embedded
// interface field in *Recorder's method set; see the pointer-only satisfaction record.
internal static void private⁔(/*this*/ Recorder recvᴛ) => recvᴛ.TB.@private();

public static ж<Recorder> New(testing.TB t) { return Ꮡ(new Recorder(TB: t)); }

internal static partial void Errorf⁔(/*this*/ ref Recorder r, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    r.count++;
    r.TB.Errorf(format, args.ꓸꓸꓸ);
}

internal static @string Name⁔(/*this*/ ref Recorder r) { return "recorder"; }
internal static nint Count⁔(/*this*/ ref Recorder r) { return r.count; }

public static partial @string Run(testing.TB t, @string name) {
    t.Helper();
    return t.Name() + "/"u8 + name;
}

partial interface Reporter :
    testing.TB
{
}

public static (bool, @string) Asks(any v) {
    var (_, ok) = v._<Reporter>(ᐧ);
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<Reporter>(out var _): {
        return (ok, "Reporter");
    }}

    return (ok, "neither");
}

} // end lib_package
