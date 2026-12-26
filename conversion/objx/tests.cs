namespace go.github.com.stretchr;

partial class objx_package {

internal static bool Has⁔(/*this*/ Map m, @string selector) {
    if (m == nil) {
        return false;
    }
    return !m.Get(selector).IsNil();
}

internal static bool IsNil⁔(/*this*/ ж<Value> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    return Ꮡv == nil || v.data == nil;
}

} // end objx_package
