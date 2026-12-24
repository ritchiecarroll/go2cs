namespace go.gen2;

using json = encoding.json_package;
using reflect = reflect_package;
using encoding;

partial class lib_package {

public static (T, error) Decode<T>(@string s) {
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    var err = json.Unmarshal(slice<byte>(s), Ꮡv);
    return (v.ΔCopy(), err);
}

public static (map<@string, T>, error) DecodeMap<T>(@string s) {
    ref var v = ref heap<map<@string, T>>(out var Ꮡv);
    var err = json.Unmarshal(slice<byte>(s), Ꮡv);
    return (v, err);
}

public static (map<@string, slice<T>>, error) DecodeGroups<T>(@string s) {
    ref var v = ref heap<map<@string, slice<T>>>(out var Ꮡv);
    var err = json.Unmarshal(slice<byte>(s), Ꮡv);
    return (v, err);
}

partial struct Page<T> {
    public map<@string, slice<T>> Items;
    public ж<slice<T>> Next;
}

public static (Page<T>, error) DecodePage<T>(@string s) {
    ref var v = ref heap(new Page<T>(), out var Ꮡv);
    var err = json.Unmarshal(slice<byte>(s), Ꮡv);
    return (v, err);
}

public static nint NewSlice<T>() { return reflect.New(reflect.TypeOf(slice<T>([]))).Elem().Len(); }

public static (nint, error) CountGroups<T>(@string s) {
    ref var v = ref heap<map<@string, slice<T>>>(out var Ꮡv);
    var err = json.Unmarshal(slice<byte>(s), Ꮡv);
    return (len(v), err);
}

} // end lib_package
