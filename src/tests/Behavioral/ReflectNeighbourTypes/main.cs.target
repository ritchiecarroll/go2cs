namespace go;

using cmp = cmp_package;
using fmt = fmt_package;
using os = os_package;
using reflect = reflect_package;
using slices = slices_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

internal static partial void run(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("run.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%s: recovered: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial any arrayOf(any list) {
    var v = reflect.ValueOf(list);
    var a = reflect.New(reflect.ArrayOf(v.Len(), v.Type().Elem())).Elem();
    for (nint i = 0; i < v.Len(); i++) {
        a.Index(i).Set(v.Index(i));
    }
    return a.Interface();
}

public partial struct celsius /*num:float64*/;

partial struct reading {
    public @string Place;
    public celsius Value;
}

public partial struct label /*@string*/;

partial struct keyValue {
    public label Key;
    public int64 Value;
}

internal static partial any sorted(any list, Func<reflect.Value, reflect.Value, nint> compare) {
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(list), out var Ꮡv);
    var order = new slice<nint>(v.Len());
    foreach (var i in range(len(order))) {
        order[i] = i;
    }
    var vʗ1 = v;
    slices.SortFunc(order, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("sorted.func1")] (nint a, nint b) => compare(vʗ1.Index(a), vʗ1.Index(b)));
    var s = reflect.MakeSlice(reflect.SliceOf(v.Type().Elem()), v.Len(), v.Len());
    foreach (var (i, from) in range(order)) {
        s.Index(i).Set(v.Index(from));
    }
    return s.Interface();
}

partial struct rank /*num:uint8*/;

internal static partial void members(any m) {
    var v = reflect.ValueOf(m);
    nint n = v.Len();
    ref var keys = ref heap<reflect.Value>(reflect.MakeSlice(reflect.SliceOf(v.Type().Key()), n, n), out var Ꮡkeys);
    var vals = reflect.MakeSlice(reflect.SliceOf(v.Type().Elem()), n, n);
    for ((nint i, var iter) = (0, v.MapRange()); iter.Next(); i++) {
        keys.Index(i).SetIterKey(iter);
        vals.Index(i).SetIterValue(iter);
    }
    var order = new slice<nint>(n);
    foreach (var i in range(len(order))) {
        order[i] = i;
    }
    var keysʗ1 = keys;
    slices.SortFunc(order, [GoFunc("members.func1")] (nint a, nint b) => cmp.Compare(keysʗ1.Index(a).String(), keysʗ1.Index(b).String()));
    foreach (var (_, i) in range(order)) {
        fmt.Print(" ", keys.Index(i), "=", vals.Index(i));
    }
    fmt.Printf(" %T %T\n"u8, keys.Interface(), vals.Interface());
}

partial struct city /*@string*/;

partial struct people {
    public nint Count;
}

internal static partial any repeated(any m, params ꓸꓸꓸany keysʗp) {
    var keys = keysʗp.sslice();

    var seen = reflect.MakeMap(reflect.MapOf(reflect.TypeOf(m).Key(), reflect.TypeOf(new EmptyStruct())));
    foreach (var (_, key) in range(keys)) {
        var k = reflect.ValueOf(key);
        if (seen.MapIndex(k).IsValid()) {
            return fmt.Sprintf("%v in %T"u8, key, seen.Interface());
        }
        seen.SetMapIndex(k, reflect.ValueOf(new EmptyStruct()));
    }
    return default;
}

partial struct port /*num:uint16*/;

partial struct host {
    public @string Name;
}

internal static partial void main() {
    @string only = "";
    if (len(os.Args) > 1) {
        only = os.Args[1];
    }
    [GoFunc("main.func1")] void group(@string name, Action f) {
        if (only == ""u8 || only == name) {
            run(name, f);
        }
    }

    group("1 array of a slice", [GoFunc("main.func2")] () => {
        fmt.Printf("1a %v %[1]T\n"u8, arrayOf(slice<celsius>([1.5D, 2.5D])));
        fmt.Printf("1b %v %[1]T\n"u8, arrayOf(slice<reading>([new("Oslo", 3D)])));
        fmt.Println("1c", AreEqual(arrayOf(slice<celsius>([4D])), arrayOf(slice<celsius>([4D]))));
    });
    group("2 array as a map key", [GoFunc("main.func3")] () => {
        var sets = new map<any, nint>{};
        sets[arrayOf(slice<keyValue>([new((@string)"a", 1), new((@string)"b", 2)]))]++;
        sets[arrayOf(slice<keyValue>([new((@string)"a", 1), new((@string)"b", 2)]))]++;
        sets[arrayOf(slice<keyValue>([new((@string)"a", 1)]))]++;
        fmt.Println("2", len(sets), sets[arrayOf(slice<keyValue>([new((@string)"a", 1), new((@string)"b", 2)]))]);
    });
    group("3 slice of an array", [GoFunc("main.func4")] () => {
        var byValue = [GoFunc("main.func4.1")] (reflect.Value a, reflect.Value b) => cmp.Compare(a.Uint(), b.Uint());
        fmt.Printf("3 %v %[1]T\n"u8, sorted(array<rank>([9, 2, 7, 4]), byValue));
    });
    group("4 slices of a map", [GoFunc("main.func5")] () => {
        fmt.Print("4");
        members(new map<city, people>{[(@string)"Rome"] = new(3), [(@string)"Bonn"] = new(1), [(@string)"Lima"] = new(2)});
    });
    group("5 set of a map's keys", [GoFunc("main.func6")] () => {
        fmt.Println("5a", repeated(new map<port, @string>{}, (port)80, (port)443, (port)80));
        fmt.Println("5b", repeated(new map<host, bool>{}, new host("a"), new host("b"), new host("a")));
        var h = Ꮡ(new host("c"));
        fmt.Println("5c", repeated(new map<ж<host>, bool>{}, h.OrTypedNil(), Ꮡ(new host("c"))) == nil);
    });
}

} // end main_package
