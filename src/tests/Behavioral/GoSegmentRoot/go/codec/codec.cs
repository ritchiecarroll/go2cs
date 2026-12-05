namespace go.GoSegmentRoot.go;

using math = math_package;
using big = global::go.math.big_package;
using global::go.math;

partial class codec_package {

public static (@string, bool) Scale(int64 n, nuint k) {
    var v = @new<big.Int>().Lsh(big.NewInt(n), k);
    var (f, _) = @new<big.Float>().SetInt(v).Float64();

    return (v.String(), !math.IsInf(f, 0));
}

} // end codec_package
