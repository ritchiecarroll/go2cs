namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct count /*num:nint*/;
partial struct counts /*[]nint*/;
partial struct oneInt {
    public nint N;
}
partial struct oneIntAgain {
    public nint N;
}
partial struct overOneInt /*oneInt*/;
partial struct oneSlice {
    public slice<nint> S;
}
partial struct oneMap {
    public map<@string, nint> M;
}
partial struct oneAny {
    public any I;
}
partial struct oneString {
    internal @string s;
}
partial struct oneEmbedded {
    /*embed*/ internal oneInt oneInt;
}
partial struct oneArray {
    public array<nint> A = new(2);
}
partial struct oneFunc {
    public Func<nint> F;
}
partial struct oneOf<T> {
    public T V;
}

internal partial struct oneField_type /*dyn*/ {
    public nint N;
}

internal partial struct oneField_typeᴛ1 /*dyn*/ {
    public slice<nint> S;
}

internal static partial void oneField() {
    var structs = slice<reflect.Type>([reflect.TypeFor<oneInt>(), reflect.TypeFor<overOneInt>(), reflect.TypeFor<oneSlice>(), reflect.TypeFor<oneMap>(), reflect.TypeFor<oneAny>(), reflect.TypeFor<oneString>(), reflect.TypeFor<oneEmbedded>(), reflect.TypeFor<oneArray>(), reflect.TypeFor<oneFunc>(), reflect.TypeFor<oneOf<nint>>(), reflect.TypeFor<oneOf<slice<nint>>>(), reflect.TypeFor<oneField_type>(), reflect.TypeFor<oneField_typeᴛ1>()
    ]);
    var values = slice<any>([(nint)7, 2.5D, (@string)"s", slice<nint>([1]), new map<@string, nint>{["a"] = 1}, (count)3, new counts(new nint[]{4}.slice()), [GoFunc("oneField.func1")] nint () => 1, new oneInt(5), new oneAny((nint)6)]);

    foreach (var (_, value) in range(values)) {
        ref var v = ref heap<reflect.Value>(reflect.ValueOf(value), out var Ꮡv);
        foreach (var (_, t) in range(structs)) {
            var tʗ1 = t;
            var vʗ1 = v;
            attempt(fmt.Sprintf("%T converts to %v %t:"u8, value, t, v.CanConvert(t)), [GoFunc("oneField.func2")] () => fmt.Sprintf("%+v"u8, vʗ1.Convert(tʗ1)));

            if (v.Type().AssignableTo(t)) {
                continue;
            }

            var tʗ2 = t;
            var vʗ2 = v;
            attempt(fmt.Sprintf("%T set to %v:"u8, value, t), [GoFunc("oneField.func3")] () => {
                var slot = reflect.New(tʗ2).Elem();
                slot.Set(vʗ2);
                return slot;
            });
            var tʗ3 = t;
            var vʗ3 = v;
            attempt(fmt.Sprintf("%T appended to []%v:"u8, value, t), [GoFunc("oneField.func4")] () => reflect.Append(reflect.Zero(reflect.SliceOf(tʗ3)), vʗ3));
            var tʗ4 = t;
            var vʗ4 = v;
            attempt(fmt.Sprintf("%T as a value of map[string]%v:"u8, value, t), [GoFunc("oneField.func5")] () => {
                var m = reflect.MakeMap(reflect.MapOf(reflect.TypeFor<@string>(), tʗ4));
                m.SetMapIndex(reflect.ValueOf("k"), vʗ4);
                return m;
            });
        }
    }

    fmt.Println(reflect.ValueOf(new oneInt(8)).Convert(reflect.TypeFor<oneIntAgain>()).Interface()._<oneIntAgain>().N);
    fmt.Println(reflect.ValueOf(new oneInt(9)).Convert(reflect.TypeFor<overOneInt>()).Interface()._<overOneInt>().N);
    fmt.Println(reflect.ValueOf(new overOneInt(new oneInt(10))).Convert(reflect.TypeFor<oneInt>()).Interface()._<oneInt>().N);
    fmt.Println(reflect.ValueOf(new oneField_type(11)).Convert(reflect.TypeFor<oneInt>()).Interface()._<oneInt>().N);
    fmt.Println(reflect.ValueOf(12.5D).Convert(reflect.TypeFor<count>()).Interface()._<count>());
    fmt.Println(reflect.ValueOf(slice<nint>([13])).Convert(reflect.TypeFor<counts>()).Interface()._<counts>());
}

} // end main_package
