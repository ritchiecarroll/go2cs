namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct numbered {
    public nint A;
}
partial struct numberedOne {
    public nint A;
}
partial struct numberedTwo {
    public nint A;
}
partial struct numberedText /*@string*/;
partial struct numberedTexts /*[]@string*/;

internal static void Do(this ref numbered _) { }
internal static void Do(this ref numberedOne _) { }

partial interface doer {
    void Do();
}

internal partial struct typeNumbers_values /*dyn*/ {
    public nint A;
}

internal partial struct typeNumbers_valuesᴛ1 /*dyn*/ {
    public nint B;
}

internal partial struct typeNumbers_valuesᴛ2 /*dyn*/ {
    public nint A, B;
}

internal static partial void typeNumbers() {
    var values = slice<any>([new numbered(), new numberedOne(), new numberedTwo(), (numberedText)(@string)""u8, new numberedTexts(new @string[]{}.slice()), Ꮡ(new numbered()), Ꮡ(new numberedOne()), slice<numbered>([]), slice<numberedOne>([]),
        new map<@string, numbered>{}, new map<@string, numberedOne>{}, new map<@string, nint>{}, new map<@string, int8>{}, new nint[]{}.array(3), new nint[]{}.array(4), new nint[]{}.array(5), new channel<nint>(0), new /*<-*/channel<nint>(0, GoChanDir.Recv), new channel/*<-*/<nint>(0, GoChanDir.Send),
        [GoFunc("typeNumbers.func1")] (numbered _) => {
        }, [GoFunc("typeNumbers.func2")] (numberedOne _) => {
    }, new typeNumbers_values(), new typeNumbers_valuesᴛ1(), new typeNumbers_valuesᴛ2(), (nint)0, (int8)0, (int16)0, (int32)0, (int64)0, (nuint)0, (@string)""u8, 0.0D, (float32)0F]);
    var table = new map<uintptr, @string>{};
    var texts = new map<@string, bool>{};
    var pointers = new map<@unsafe.Pointer, bool>{};
    foreach (var (_, v) in range(values)) {
        var t = reflect.TypeOf(v);
        table[reflect.ValueOf(t).Pointer()] = t.String();
        texts[fmt.Sprintf("%p"u8, t)] = true;
        pointers[reflect.ValueOf(t).UnsafePointer()] = true;
    }
    fmt.Println("types with a number of their own:", len(values), len(table), len(texts), len(pointers));
    foreach (var (_, v) in range(values)) {
        var t = reflect.TypeOf(v);
        var evalᴛ1 = reflect.ValueOf(t);
        var evalᴛ2 = evalᴛ1.Pointer();
        var evalᴛ3 = t.String();
        if (table[evalᴛ2] != evalᴛ3) {
            fmt.Println("wrong type for the number of", t);
        }
    }

    var many = new map<uintptr, bool>{};
    foreach (var i in range(200)) {
        many[reflect.ValueOf(reflect.ArrayOf(i, reflect.TypeOf(new numbered()))).Pointer()] = true;
        many[reflect.ValueOf(reflect.MapOf(reflect.TypeOf(""), reflect.ArrayOf(i, reflect.TypeOf((nint)0)))).Pointer()] = true;
    }
    fmt.Println("made at run time:", len(many));

    var (one, elem) = (reflect.TypeOf(new numbered()), reflect.TypeOf((ж<numbered>)nil).Elem());
    var number = reflect.ValueOf(one).Pointer();
    fmt.Println("one number:", number == reflect.ValueOf(elem).Pointer(), number == reflect.ValueOf(reflect.TypeOf(slice<numbered>([])).Elem()).Pointer(),
        number == (uintptr)reflect.ValueOf(one).UnsafePointer(), fmt.Sprintf("%p"u8, one) == fmt.Sprintf("0x%x"u8, number), number != 0);
    fmt.Println("doers:", reflect.ValueOf(reflect.TypeOf((doer)new numberedжdoer(Ꮡ(new numbered())))).Pointer() == reflect.ValueOf(reflect.TypeOf((doer)new numberedOneжdoer(Ꮡ(new numberedOne())))).Pointer());

    var keys = new map<any, nint>{};
    foreach (var i in range(4)) {
        (keys[new numbered(i)], keys[new numberedOne(i)], keys[new numberedTwo(i)], keys[((numberedText)fmt.Sprint("t", i))]) = (1, 2, 3, 4);
    }
    @string first = fmt.Sprint(keys);
    var same = true;
    foreach (var _ᴛ1 in range(40)) {
        var again = new map<any, nint>{};
        foreach (var (k, v) in keys) {
            again[k] = v;
        }
        same = same && fmt.Sprint(again) == first;
    }
    nint runs = 0;
    @string last = "";
    foreach (var (_, field) in range(strings.Fields(strings.Trim(first, "map[]")))) {
        @string kind = field.slice(strings.LastIndex(field, ":") + 1); if (kind != last) {
            (runs, last) = (runs + 1, kind);
        }
    }
    fmt.Println("printed:", len(first), "same", same, "groups", runs);
}

} // end main_package
