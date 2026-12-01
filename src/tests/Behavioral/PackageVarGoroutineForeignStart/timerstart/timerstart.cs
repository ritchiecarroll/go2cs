namespace go.PackageVarGoroutineForeignStart;

using time = time_package;

partial class timerstart_package {

internal static nint @base = 3;

public static readonly ж<nint> ᏑTimed = new StaticBox<nint>(default(nint));
public static ref nint Timed => ref ((StaticBox<nint>)ᏑTimed).ValueSlot;
internal static void initᴛTimed() { Timed = after(); }

internal static nint after() {
    var c = new channel<nint>(0);
    var cʗ1 = c;
    time.AfterFunc(0, [GoFunc("after.func1")] () => {
        cʗ1.ᐸꟷ(@base + 3);
    });
    return ᐸꟷ(c);
}

} // end timerstart_package
