namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using reflect = reflect_package;

partial class main_package {

partial struct MyInt /*num:nint*/;

partial struct FS /*[]float64*/;

internal static void main() {
    var nan = Δmath.NaN();

    fmt.Println("1 []string:", reflect.DeepEqual(slice<@string>(["a", "b"]), slice<@string>(["a", "b"])), reflect.DeepEqual(slice<@string>(["a"]), slice<@string>(["b"])));
    fmt.Println("2 []float64:", reflect.DeepEqual(slice<float64>([1.5D, 2D]), slice<float64>([1.5D, 2D])), reflect.DeepEqual(slice<float64>([nan]), slice<float64>([nan])));
    var shared = slice<float64>([nan]);
    fmt.Println("3 []float64 NaN, one backing:", reflect.DeepEqual(shared, shared));
    fmt.Println("4 []complex128:", reflect.DeepEqual(slice<complex128>([1D + 2D.i()]), slice<complex128>([1D + 2D.i()])), reflect.DeepEqual(slice<complex128>([complex(nan, 0D)]), slice<complex128>([complex(nan, 0D)])));
    fmt.Println("5 [][2]int:", reflect.DeepEqual(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2), GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2)), reflect.DeepEqual(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2])}.slice(), 2), GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 3])}.slice(), 2)));
    fmt.Println("6 []MyInt:", reflect.DeepEqual(slice<MyInt>([1, 2]), slice<MyInt>([1, 2])), reflect.DeepEqual(slice<MyInt>([1]), slice<MyInt>([2])));
    var h1 = new map<@string, slice<@string>>{["k"] = ["a", "b"], ["j"] = ["c"]};
    var h2 = new map<@string, slice<@string>>{["j"] = ["c"], ["k"] = ["a", "b"]};
    fmt.Println("7 map[string][]string:", reflect.DeepEqual(h1, h2));
    fmt.Println("8 bool int8 uint8 int16 uint16:",
        reflect.DeepEqual(slice<bool>([true, false]), slice<bool>([true, false])),
        reflect.DeepEqual(slice<int8>([(int8)(-1)]), slice<int8>([(int8)(-1)])),
        reflect.DeepEqual(slice<uint8>([255]), slice<uint8>([255])),
        reflect.DeepEqual(slice<int16>([(int16)(-2)]), slice<int16>([(int16)(-2)])),
        reflect.DeepEqual(slice<uint16>([2]), slice<uint16>([3])));
    fmt.Println("9 int32 uint32 int64 uint64 int uint uintptr:",
        reflect.DeepEqual(slice<int32>([1]), slice<int32>([1])),
        reflect.DeepEqual(slice<uint32>([1]), slice<uint32>([1])),
        reflect.DeepEqual(slice<int64>([-9]), slice<int64>([-9])),
        reflect.DeepEqual(slice<uint64>([9]), slice<uint64>([8])),
        reflect.DeepEqual(slice<nint>([7]), slice<nint>([7])),
        reflect.DeepEqual(slice<nuint>([7]), slice<nuint>([7])),
        reflect.DeepEqual(slice<uintptr>([3]), slice<uintptr>([3])));
    fmt.Println("10 float32 complex64:",
        reflect.DeepEqual(slice<float32>([0.5F]), slice<float32>([0.5F])),
        reflect.DeepEqual(slice<float32>([(float32)nan]), slice<float32>([(float32)nan])),
        reflect.DeepEqual(slice<complex64>([1F.i()]), slice<complex64>([1F.i()])));
    fmt.Println("11 [2][]float64 and [][]byte:",
        reflect.DeepEqual(array<slice<float64>>([[1D], [2D]]), array<slice<float64>>([[1D], [2D]])),
        reflect.DeepEqual(slice<slice<byte>>([slice<byte>("ab"u8), default]), slice<slice<byte>>([slice<byte>("ab"u8), default])),
        reflect.DeepEqual(slice<slice<byte>>([default]), slice<slice<byte>>([[]])));
    fmt.Println("12 nil and empty:", reflect.DeepEqual(slice<@string>(default), slice<@string>([])), reflect.DeepEqual(slice<nint>([]), slice<nint>([])));
    fmt.Println("13 defined []float64:", reflect.DeepEqual(new FS(new float64[]{1D, 2D}.slice()), new FS(new float64[]{1D, 2D}.slice())), reflect.DeepEqual(new FS(new float64[]{nan}.slice()), new FS(new float64[]{nan}.slice())));
    var inner = slice<float64>([nan]);
    fmt.Println("14 [][]float64 one inner backing, NaN:", reflect.DeepEqual(slice<slice<float64>>([inner]), slice<slice<float64>>([inner])), reflect.DeepEqual(slice<slice<float64>>([[nan]]), slice<slice<float64>>([[nan]])));
}

} // end main_package
