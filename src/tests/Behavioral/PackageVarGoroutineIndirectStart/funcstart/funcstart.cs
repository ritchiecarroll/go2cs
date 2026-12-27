namespace go.PackageVarGoroutineIndirectStart;

partial class funcstart_package {

internal static nint @base = 3;

internal static partial nint start() {
    var c = new channel<nint>(0);
    var cʗ1 = c;
    goǃ([GoFunc("start.func1")] () => {
        cʗ1.ᐸꟷ(@base * 2);
    });
    return ᐸꟷ(c);
}

internal static Func<nint> f = start;

public static readonly ж<nint> ᏑAnswer = new StaticBox<nint>(default(nint));
public static ref nint Answer => ref ((StaticBox<nint>)ᏑAnswer).ValueSlot;
internal static void initᴛAnswer() { Answer = f(); }

} // end funcstart_package
