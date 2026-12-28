namespace go.PackageVarImportInitGoroutine;

using System.Runtime.CompilerServices;

partial class waits_package {

internal static nint @base = 7;

partial struct number {
    internal nint n;
}

internal static nint square⁔(/*this*/ number x) { return x.n * x.n; }

public static readonly ж<nint> ᏑResult = new StaticBox<nint>(default(nint));
public static ref nint Result => ref ((StaticBox<nint>)ᏑResult).ValueSlot;

[MethodImpl(MethodImplOptions.NoInlining)] internal static void init() {
    var done = new channel<nint>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("init.0.func1")] () => {
        doneʗ1.ᐸꟷ(new number(@base).square());
    });
    Result = ᐸꟷ(done);
}

} // end waits_package
