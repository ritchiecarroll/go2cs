namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using template = text.template_package;
using text;
using Δio = io_package;

partial class main_package {

partial struct L /*[]nint*/;

public static nint /*s*/ Sum(this L l) {
    nint s = default;

    foreach (var (_, v) in range<nint>(l)) {
        s += v;
    }
    return s;
}

partial struct A /*[4]nint*/;
partial struct B /*[]byte*/;
partial struct Str /*@string*/;
partial struct G<T> /*[]T*/;
partial struct N /*[]L*/;
/*[2]*/ partial struct AA /*[]array<nint>*/;

public static @string Up(this Str s) { return strings.ToUpper((@string)s); }

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC", r);
        }
    }, ref ᒐ);
    fmt.Print(name, ": ");
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string abcˢ = "abc"u8;

internal partial struct main_x /*dyn*/ {
    public L F;
}

internal static partial void main() {
    var l = new L(new nint[]{1, 2, 3, 4, 5}.slice());
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(l), out var Ꮡv);
    var s = v.Slice(1, 3);
    fmt.Println(s.Type(), s.Len(), s.Cap(), s.Interface()._<L>().Sum(), AreEqual(s.Type(), v.Type()), s.NumMethod());
    s.Index(0).SetInt(20);
    var t = v.Slice3(1, 2, 4);
    fmt.Println(t.Type(), t.Len(), t.Cap(), t.Interface(), l);
    t = reflect.Append(t, reflect.ValueOf((nint)77));
    fmt.Println(t.Type(), t.Interface(), l);
    t = reflect.AppendSlice(t, s);
    fmt.Println(t.Type(), t.Interface(), l);
    fmt.Println(s.Slice(0, 4).Interface(), s.Slice(0, 4).Slice(1, 2).Type(), s.MethodByName("Sum").Call(default)[0]);
    ref var a = ref heap<A>(new A(new nint[]{1, 2, 3, 4}.array()), out var Ꮡa);
    var @as = reflect.ValueOf(Ꮡa).Elem().Slice(1, 3);
    fmt.Println(@as.Type(), @as.Cap());
    @as.Index(0).SetInt(9);
    var evalᴛ1 = reflect.ValueOf(Ꮡa);
    var evalᴛ2 = evalᴛ1.Elem();
    var evalᴛ3 = evalᴛ2.Slice3(0, 1, 2);
    var evalᴛ4 = evalᴛ3.Type();
    fmt.Println(a.Clone(), evalᴛ4);
    fmt.Println(reflect.ValueOf((B)slice<byte>((@string)"abc"u8)).Slice(1, 2).Type(), (@string)reflect.ValueOf((B)slice<byte>((@string)"abc"u8)).Slice(1, 2).Bytes());
    fmt.Println(reflect.ValueOf((Str)(@string)abcˢ).Slice(1, 2).Type(), reflect.ValueOf((Str)(@string)abcˢ).Slice(1, 2).Interface()._<Str>().Up());
    fmt.Println(reflect.ValueOf(new G<@string>(new @string[]{"a", "b"}.slice())).Slice(0, 1).Type(), reflect.ValueOf(slice<nint>([1, 2])).Slice(0, 1).Type());
    fmt.Println(reflect.ValueOf(new N(new L[]{slice<nint>([1]), slice<nint>([2])}.slice())).Slice(1, 2).Index(0).Interface()._<L>().Sum(), reflect.ValueOf(new N(new L[]{slice<nint>([1]), slice<nint>([2])}.slice())).Slice(1, 2).Type());
    var aa = reflect.ValueOf(new AA(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2))).Slice(1, 2);
    fmt.Println(aa.Type(), aa.Type().Elem(), aa.Interface(), aa.Index(0).Len());
    fmt.Println(reflect.ValueOf((AA)default).Slice(0, 0).Type(), reflect.ValueOf((AA)default).Slice(0, 0).IsNil(), reflect.ValueOf(l).Slice(5, 5).IsNil(), reflect.ValueOf(new L(new nint[]{}.slice())).Slice(0, 0).IsNil());
    ref var x = ref heap(new main_x(), out var Ꮡx);
    x.F = l;
    var f = reflect.ValueOf(Ꮡx).Elem().Field(0);
    f.Set(f.Slice(0, 2));
    var evalᴛ5 = x.F.Sum();
    fmt.Println(x, evalᴛ5);
    f.Set(f.Slice3(0, 1, 1));
    f.Set(reflect.Append(f, reflect.ValueOf((nint)5)));
    fmt.Println(x, l);
    ref var i = ref heap<any>(out var Ꮡi);

    i = l;
    var e = reflect.ValueOf(Ꮡi).Elem().Elem().Slice(0, 1);
    fmt.Println(e.Type(), e.CanSet(), e.CanAddr());
    var (ᴛ1, ᴛ2) = template.New("").Parse("{{(slice . 1 3).Sum}} {{slice . 0 2}} {{printf \"%T\" (slice . 1 2 3)}}\n");
    template.Must(ᴛ1, ᴛ2).Execute(new printer(), l);
    var vʗ1 = v;
    @try("bound", [GoFunc("main.func1")] () => {
        vʗ1.Slice(2, 9);
    });
    var vʗ2 = v;
    @try("bound3", [GoFunc("main.func2")] () => {
        vʗ2.Slice3(2, 3, 9);
    });
    @try("arr", [GoFunc("main.func3")] () => {
        reflect.ValueOf(Ꮡa.Value.Clone()).Slice(0, 1);
    });
    @try("nil", [GoFunc("main.func4")] () => {
        fmt.Println(reflect.ValueOf((L)default).Slice(0, 0).Type(), reflect.ValueOf((L)default).Slice3(0, 0, 0).IsNil());
    });
    var w = reflect.New(v.Type()).Elem();
    w.Set(reflect.MakeSlice(v.Type(), 2, 5));
    w.Grow(9);
    fmt.Println(w.Type(), w.Slice(0, 7).Len(), w.Slice(0, 7).Type());
    var sw = reflect.Swapper(s.Interface());
    sw(0, 1);
    fmt.Println(l, fmt.Sprintf("%T %v"u8, s.Interface(), s));
}

partial struct printer {
}

internal static (nint, error) Write(this printer _, slice<byte> p) {
    fmt.Print((@string)p);
    return (len(p), default);
}

} // end main_package
