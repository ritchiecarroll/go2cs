namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct box {
    public nint N;
}

partial struct holder<T> {
    internal T v;
}

internal partial struct one_item<T> /*dyn*/ {
    public T V;
}

internal static any one<T>(T v) {
    return new one_item<T>(v.ΔCopy());
}

internal partial struct pointer_item<T> /*dyn*/ {
    public T V;
}

internal static any pointer<T>(T v) {
    return Ꮡ(new pointer_item<T>(v.ΔCopy()));
}

internal partial struct two_pair<K, V> /*dyn*/ {
    public K ΔK;
    public V ΔV;
}

internal static any two<K, V>(K k, V v) {
    return slice<two_pair<K, V>>([new(k.ΔCopy(), v.ΔCopy())]);
}

internal partial interface getters_getter<T> /*dyn*/ {
    T Get();
}

internal static any getters<T>() {
    return slice<getters_getter<T>>([]);
}

[GoLocalName("change")] internal delegate T function_change<T>(T _);

internal static any function<T>() {
    return (default(function_change<T>)!).OrTypedNilFunc();
}

internal partial struct table_list<T> /*[]T*/;

internal static any table<T>(T v) {
    return new map<@string, table_list<T>>{["a"] = slice<T>([v.ΔCopy()])};
}

internal partial struct local_kept<T> /*dyn*/ {
    public T V;
}

internal static any local<T>(this holder<T> h) {
    return new local_kept<T>(h.v.ΔCopy());
}

internal partial struct literal_inner<T> /*dyn*/ {
    public T V;
}

internal static any literal<T>(T v) {
    v = v.ΔCopy();

    return func([GoFunc("literal[...].func1")] any () => {
        return new literal_inner<T>(v.ΔCopy());
    })();
}

internal partial struct ordinary_item /*dyn*/ {
    public nint V;
}

internal static any ordinary() {
    return new ordinary_item(1);
}

internal static partial void main() { GoFrame ᒐ = default; try {
    foreach (var (_, v) in range(slice<any>([
        one<nint>(1), one((@string)"a"), one(new box(1)), one(slice<nint>([1])), one(new map<@string, ж<box>>{}), one<any>((nint)1), one<error>(default),
        pointer<nint>(1), two((@string)"k", 1.5D), getters<nint>(), function<@string>(), table<nint>(1), new holder<nint>(1).local(), literal<nint>(1),
        ordinary()
    ]))) {
        var t = reflect.TypeOf(v);
        fmt.Printf("%T | %#v | %s\n"u8, v, v, t.Name());
    }

    fmt.Println(AreEqual(reflect.TypeOf(one<nint>(1)), reflect.TypeOf(one<nint>(2))), AreEqual(reflect.TypeOf(one<nint>(1)), reflect.TypeOf(one((@string)"a"))));

    defer([GoFunc("main.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    _ = one<nint>(1)._<box>();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
