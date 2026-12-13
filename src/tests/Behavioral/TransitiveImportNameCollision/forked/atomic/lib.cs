namespace go.TransitiveImportNameCollision.forked;

using atomic = sync.atomic_package;
using sync;

partial class atomic_package {

partial struct Slots /*map[@string, ж<atomic.Pointer<nint>>]*/;

internal static Slots Set⁔(/*this*/ Slots s, @string k, nint vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    var p = @new<atomic.Pointer<nint>>();
    p.Store(Ꮡv);
    s[k] = p;
    return s;
}

internal static nint Get⁔(/*this*/ Slots s, @string k) {
    var p = s[k]; if (p != nil && p.Load() != nil) {
        return p.Load().Value;
    }
    return -1;
}

} // end atomic_package
