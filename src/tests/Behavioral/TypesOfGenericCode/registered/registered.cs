global using Any = object;

namespace go.TypesOfGenericCode;

using bytes = bytes_package;
using gob = encoding.gob_package;
using fmt = fmt_package;
using reflect = reflect_package;
using sync = sync_package;
using encoding;
using io = io_package;

partial class registered_package {

partial struct W {
    public any X;
}

internal static partial @string enc<T>(T v) {
    v = v.ΔCopy();

    ref var b = ref heap(new bytes.Buffer(), out var Ꮡb);
    var errΔ1 = gob.NewEncoder(new bytes_BufferжWriter(Ꮡb)).Encode(new W((v).OrTypedNilOf())); if (errΔ1 != nil) {
        return errΔ1.Error();
    }
    ref var w = ref heap(new W(), out var Ꮡw);
    var err = gob.NewDecoder(new bytes_BufferжReader(Ꮡb)).Decode(Ꮡw);
    return fmt.Sprint(w, err);
}

internal static void reg<T>(T v) {
    v = v.ΔCopy();

    gob.Register((v).OrTypedNilOf());
}

internal static reflect.Type typ<T>(T v) {
    v = v.ΔCopy();

    return reflect.TypeOf((v).OrTypedNilOf());
}

public static void Run() {
    gob.Register(global::go.golib.DeclaredType.Of(new map<nint, Any>{}, typeof(map<nint, Anyᴅ>)));
    fmt.Println(enc(new map<nint, Any>{[1] = (nint)1}));
    reg(new map<@string, Any>{});
    ref var b = ref heap(new bytes.Buffer(), out var Ꮡb);
    fmt.Println(gob.NewEncoder(new bytes_BufferжWriter(Ꮡb)).Encode(new W(global::go.golib.DeclaredType.Of(new map<@string, Any>{["a"] = (nint)1}, typeof(map<@string, Anyᴅ>)))));
    ref var s = ref heap(new sync.Map(), out var Ꮡs);
    Ꮡs.Store(typ(slice<Any>([])), (nint)1);
    var (ᴛ1, ᴛ2) = Ꮡs.Load(reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>))));
    fmt.Println(ᴛ1, ᴛ2);
    var m = new map<reflect.Type, nint>{[typ(slice<Any>([]))] = 1};
    fmt.Println(m[reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))]);
}

} // end registered_package
