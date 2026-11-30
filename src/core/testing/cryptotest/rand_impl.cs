// RED CONTROL, never merged: a hand-written file in testing/cryptotest, outside crypto/, that names
// crypto/internal/rand. Go code under testing/ may not import a crypto/internal package, so GO2CS0022
// must report it, exactly once, here.
namespace go.testing;

partial class cryptotest_package {
    internal static object PlantedInternalName() => go.crypto.@internal.rand_package.Reader;
}
