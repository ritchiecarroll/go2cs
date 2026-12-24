namespace go;

using bytes = bytes_package;
using gob = encoding.gob_package;
using json = encoding.json_package;
using xml = encoding.xml_package;
using fmt = fmt_package;
using reflect = reflect_package;
using lib = gen2.lib_package;
using encoding;
using gen2;
using Δio = io_package;

partial class main_package {

internal static (T, error) decode<T>(@string s) {
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    var err = json.Unmarshal(slice<byte>(s), Ꮡv);
    return (v.ΔCopy(), err);
}

partial struct client<T> {
    internal @string body;
}

internal static (T, error) get<T>(this client<T> c) {
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    var err = json.NewDecoder(new bytes_BufferжReader(bytes.NewBufferString(c.body))).Decode(Ꮡv);
    return (v.ΔCopy(), err);
}

internal static @string text<T>(T v, error err) {
    v = v.ΔCopy();

    var (b, e) = json.Marshal((v).OrTypedNilOf());
    return fmt.Sprint((@string)b, " ", err, " ", e);
}

internal static (T, error) gobs<T>(T v) {
    v = v.ΔCopy();

    ref var b = ref heap(new bytes.Buffer(), out var Ꮡb);
    ref var w = ref heap(builtin.GoZero<T>(), out var Ꮡw);
    var errΔ1 = gob.NewEncoder(new bytes_BufferжWriter(Ꮡb)).Encode((v).OrTypedNilOf()); if (errΔ1 != nil) {
        return (w.ΔCopy(), errΔ1);
    }
    var err = gob.NewDecoder(new bytes_BufferжReader(Ꮡb)).Decode(Ꮡw);
    return (w.ΔCopy(), err);
}

internal static (T, error) xmls<T>(@string s) {
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    var err = xml.Unmarshal(slice<byte>(s), Ꮡv);
    return (v.ΔCopy(), err);
}

internal static void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct X01 {
    public nint N;
}
partial struct T01 {
    public map<@string, slice<X01>> M;
}

partial struct X02 {
    public nint N;
}
partial struct T02 /*map[@string, slice<X02>]*/;

partial struct X03 {
    public nint N;
}
partial struct T03 /*[]X03*/;

partial struct X04 {
    public nint N;
}
partial struct T04 {
    public slice<X04> S;
}

partial struct X05 {
    public nint N;
}
partial struct T05 {
    public map<@string, X05> M;
}

partial struct X06 {
    public nint N;
}
partial struct T06 {
    public map<@string, ж<X06>> M;
}

partial struct X07 {
    public nint N;
}
partial struct T07 {
    public /*[2]*/ map<@string, array<X07>> M;
}

partial struct X08 {
    public nint N;
}
partial struct T08 {
    public map<@string, map<@string, X08>> M;
}

partial struct X09 {
    public nint N;
}
partial struct T09 {
    public slice<slice<X09>> S;
}

partial struct X10 {
    public nint N;
}
partial struct T10 {
    public ж<slice<X10>> P;
}

partial struct X11 {
    public nint N;
}
partial struct T11 {
    public ж<map<@string, X11>> P;
}

partial struct X20 {
    public nint N;
}
partial struct T20 {
    public map<@string, slice<X20>> M;
}
partial struct X21 {
    public nint N;
}
partial struct T21 {
    public map<@string, slice<X21>> M;
}
partial struct X22 {
    public nint N; /*`xml:"n"`*/
}
partial struct T22 {
    public slice<X22> S; /*`xml:"s"`*/
    public ж<slice<X22>> P; /*`xml:"p"`*/
}
partial struct X23 {
    public nint N;
}
partial struct T23 {
    public map<@string, slice<X23>> M;
}
partial struct X24 {
    public nint N;
}
partial struct T24 {
    public map<@string, slice<X24>> M;
}

internal static any _ᴛ1ʗ = new T23();

partial struct L1 {
    public nint N;
}
partial struct L2 {
    public nint N;
}
partial struct L3 {
    public nint N;
}
partial struct L4 {
    public nint N;
}
partial struct L5 {
    public nint N;
}
partial struct L6 {
    public nint N;
}
partial struct L7 {
    public nint N;
}

partial struct reply {
    public nint Code;
    public any Data;
}
partial struct store {
    internal any held;
}

internal static void put(this ref store s, any v) { s.held = v; }

partial struct R1 {
    public nint N;
}
partial struct R2 {
    public nint N;
}
partial struct R3 {
    public nint N;
}

internal static void main() {
    @try("json struct with map of slices", [GoFunc("main.func1")] () => {
        var (ᴛ1, ᴛ2) = decode<T01>(@"{""M"":{""a"":[{""N"":1}]}}");
        return text(ᴛ1, ᴛ2);
    });
    @try("json map of slices", [GoFunc("main.func2")] () => {
        var (ᴛ3, ᴛ4) = decode<T02>(@"{""a"":[{""N"":1}]}");
        return text(ᴛ3, ᴛ4);
    });
    @try("json slice", [GoFunc("main.func3")] () => {
        var (ᴛ5, ᴛ6) = decode<T03>(@"[{""N"":1}]");
        return text(ᴛ5, ᴛ6);
    });
    @try("json struct with slice", [GoFunc("main.func4")] () => {
        var (ᴛ7, ᴛ8) = decode<T04>(@"{""S"":[{""N"":1}]}");
        return text(ᴛ7, ᴛ8);
    });
    @try("json struct with map", [GoFunc("main.func5")] () => {
        var (ᴛ9, ᴛ10) = decode<T05>(@"{""M"":{""a"":{""N"":1}}}");
        return text(ᴛ9, ᴛ10);
    });
    @try("json struct with map of pointers", [GoFunc("main.func6")] () => {
        var (ᴛ11, ᴛ12) = decode<T06>(@"{""M"":{""a"":{""N"":1}}}");
        return text(ᴛ11, ᴛ12);
    });
    @try("json struct with map of arrays", [GoFunc("main.func7")] () => {
        var (ᴛ13, ᴛ14) = decode<T07>(@"{""M"":{""a"":[{""N"":1},{""N"":2}]}}");
        return text(ᴛ13, ᴛ14);
    });
    @try("json struct with map of maps", [GoFunc("main.func8")] () => {
        var (ᴛ15, ᴛ16) = decode<T08>(@"{""M"":{""a"":{""b"":{""N"":1}}}}");
        return text(ᴛ15, ᴛ16);
    });
    @try("json struct with slice of slices", [GoFunc("main.func9")] () => {
        var (ᴛ17, ᴛ18) = decode<T09>(@"{""S"":[[{""N"":1}]]}");
        return text(ᴛ17, ᴛ18);
    });
    @try("json struct with pointer to slice", [GoFunc("main.func10")] () => {
        var (ᴛ19, ᴛ20) = decode<T10>(@"{""P"":[{""N"":1}]}");
        return text(ᴛ19, ᴛ20);
    });
    @try("json struct with pointer to map", [GoFunc("main.func11")] () => {
        var (ᴛ21, ᴛ22) = decode<T11>(@"{""P"":{""a"":{""N"":1}}}");
        return text(ᴛ21, ᴛ22);
    });
    @try("json generic client", [GoFunc("main.func12")] () => {
        var (ᴛ23, ᴛ24) = new client<T20>(@"{""M"":{""a"":[{""N"":1}]}}").get();
        return text(ᴛ23, ᴛ24);
    });
    @try("gob", [GoFunc("main.func13")] () => {
        var (ᴛ25, ᴛ26) = gobs(new T21(new map<@string, slice<X21>>{["a"] = [new(1)]}));
        return text(ᴛ25, ᴛ26);
    });
    @try("xml", [GoFunc("main.func14")] () => {
        var (ᴛ27, ᴛ28) = xmls<T22>(@"<T22><s><n>1</n></s><s><n>2</n></s><p><n>3</n></p></T22>");
        return text(ᴛ27, ᴛ28);
    });
    @try("line json", [GoFunc("main.func15")] () => {
        var (ᴛ29, ᴛ30) = decode<T23>(@"{""M"":{""a"":[{""N"":1}]}}");
        return text(ᴛ29, ᴛ30);
    });
    @try("not generic", [GoFunc("main.func16")] () => {
        ref var v = ref heap(new T24(), out var Ꮡv);
        var err = json.Unmarshal(slice<byte>(@"{""M"":{""a"":[{""N"":1}]}}"u8), Ꮡv);
        return text(v, err);
    });
    @string g = @"{""a"":[{""N"":1}]}";
    @try("lib decode of T", [GoFunc("main.func17")] () => {
        var (ᴛ31, ᴛ32) = lib.Decode<map<@string, slice<L1>>>(g);
        return text(ᴛ31, ᴛ32);
    });
    @try("lib map of T", [GoFunc("main.func18")] () => {
        var (ᴛ33, ᴛ34) = lib.DecodeMap<L2>(@"{""a"":{""N"":1}}");
        return text(ᴛ33, ᴛ34);
    });
    @try("lib map of slices of T, result printed", [GoFunc("main.func19")] () => {
        var (ᴛ35, ᴛ36) = lib.DecodeGroups<L3>(g);
        return text(ᴛ35, ᴛ36);
    });
    @try("lib map of T with T a slice", [GoFunc("main.func20")] () => {
        var (ᴛ37, ᴛ38) = lib.DecodeMap<slice<L4>>(g);
        return text(ᴛ37, ᴛ38);
    });
    @try("lib struct over T", [GoFunc("main.func21")] () => {
        var (ᴛ39, ᴛ40) = lib.DecodePage<L5>(@"{""Items"":" + g + @",""Next"":[{""N"":2}]}");
        return text(ᴛ39, ᴛ40);
    });
    @try("lib reflect.New of []T", [GoFunc("main.func22")] () => fmt.Sprint(lib.NewSlice<L6>()));
    @try("lib map of slices of T, kept inside", [GoFunc("main.func23")] () => {
        var (ᴛ41, ᴛ42) = lib.CountGroups<L7>(g);
        return fmt.Sprint(ᴛ41, ᴛ42);
    });
    @try("literal field", [GoFunc("main.func24")] () => fmt.Sprint(reflect.New(reflect.TypeOf(new reply(1, slice<R1>([new(1)])).Data)).Elem().Len()));
    @try("literal field map", [GoFunc("main.func25")] () => fmt.Sprint(reflect.New(reflect.TypeOf(new reply(1, new map<@string, R2>{["a"] = new(1)}).Data)).Elem().Len()));
    @try("pointer method", [GoFunc("main.func26")] () => {
        var s = Ꮡ(new store());
        s.put(slice<R3>([new(1)]));
        return fmt.Sprint(reflect.New(reflect.TypeOf(s.held)).Elem().Len());
    });
}

} // end main_package
