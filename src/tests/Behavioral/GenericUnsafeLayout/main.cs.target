namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct pairOf<T> {
    internal T f1;
    internal nint f2;
}

internal static uintptr offset<T>(this ref pairOf<T> r) { return @unsafe.Offsetof(typeof(pairOf<T>), "f2"); }
internal static (uintptr, uintptr) sizes<T>(this pairOf<T> r) {
    r = r.ΔClone();

    return (@unsafe.Sizeof(r), @unsafe.Alignof(typeof(pairOf<T>)));
}

partial struct mixed<K, V> {
    internal bool a;
    internal K k;
    internal bool b;
    internal V v;
    internal array<V> c = new(3);
    internal byte d;
}

internal static slice<uintptr> all<K, V>(this ref mixed<K, V> m) {
    return slice<uintptr>([@unsafe.Offsetof(typeof(mixed<K, V>), "k"), @unsafe.Offsetof(typeof(mixed<K, V>), "b"), @unsafe.Offsetof(typeof(mixed<K, V>), "v"), @unsafe.Offsetof(typeof(mixed<K, V>), "c"), @unsafe.Offsetof(typeof(mixed<K, V>), "d"), @unsafe.Sizeof(m), @unsafe.Alignof(typeof(mixed<K, V>))]);
}

internal partial struct field_loc<T> /*dyn*/ {
    internal bool p;
    internal T v;
}

internal static uintptr field<T>() {
    field_loc<T> l = builtin.GoZero<field_loc<T>, T>();
    return @unsafe.Offsetof(typeof(field_loc<T>), "v");
}

internal static void main() {
    fmt.Println(@new<pairOf<nint>>().offset(), @new<pairOf<any>>().offset(), @new<pairOf<@string>>().offset(), @new<pairOf<int8>>().offset(), @new<pairOf<slice<nint>>>().offset(), @new<pairOf<inner>>().offset());
    fmt.Println(@new<pairOf<EmptyStruct>>().offset(), @new<pairOf<ж<nint>>>().offset(), @new<pairOf<Action>>().offset(), @new<pairOf<pairOf<@string>>>().offset(), @new<pairOf<complex128>>().offset());
    var (ᴛ1, ᴛ2) = new pairOf<any>().sizes();
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = new pairOf<int8>().sizes();
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(@new<mixed<@string, int16>>().all());
    fmt.Println(@new<mixed<int8, any>>().all());
    fmt.Println(@new<mixed<byte, byte>>().all());
    fmt.Println(field<int32>(), field<@string>(), field<bool>());
}

partial struct celsius /*num:int8*/;
partial struct words /*[2]uint16*/;
partial struct inner {
    internal celsius x;
    internal words w;
}

internal static uintptr align<T>(T x) { return @unsafe.Alignof(typeof(T)); }

internal partial struct fieldAlign_s<T> /*dyn*/ {
    internal T one;
    internal array<T> arr = new(2);
    internal pairOf<T> @in;
}

internal static slice<uintptr> fieldAlign<T>() {
    fieldAlign_s<T> s = new();
    return slice<uintptr>([@unsafe.Alignof(typeof(T)), @unsafe.Alignof(typeof(array<T>)), @unsafe.Alignof(typeof(pairOf<T>)), @unsafe.Alignof(typeof(fieldAlign_s<T>))]);
}

internal partial struct init_x /*dyn*/ {
    internal array<bool> a = new(2);
    internal complex64 b;
}

internal static void init() {
    fmt.Println(align(true), align((int16)0), align((int32)0), align<nint>(1), align(1.5D), align((float32)1F), align((complex64)0F), align((complex128)0D), align((@string)"s"), align((uintptr)0));
    fmt.Println(align((celsius)0), align(new words(new uint16[2].array())), align(new inner()), align(new byte[]{}.array(3)), align(slice<byte>([])), align(new map<int8, int8>{}), align((ж<int8>)nil), align([GoFunc("init.0.func1")] () => {
    }), align(new EmptyStruct()), align<any>(default), align<error>(default), align(new channel<int8>(0)));
    fmt.Println(align(new int64[]{}.array()), align(new array<int16>[]{}.array(2, () => new(3))), align(new init_x()), align(new inner[]{}.array(2, () => new())), align((@unsafe.Pointer)default));
    fmt.Println(fieldAlign<int8>(), fieldAlign<int32>(), fieldAlign<@string>(), fieldAlign<inner>());
}

} // end main_package
