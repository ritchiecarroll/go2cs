namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct pair /*[2]nint*/;

partial struct holder {
    internal @string name;
    internal array<byte> key = new(3);
}

internal static slice<array<uintptr>> pairs(slice<uintptr> words) {
    var result = new slice<uintptr>(len(words));
    copy(result, words);
    return @unsafe.Slice(array<uintptr>.AliasPointer(Ꮡ(result, 0), 2), len(words) / 2);
}

internal static slice<nint> numbers(nint n) {
    var s = new slice<nint>(n);
    foreach (var i in range(len(s))) {
        s[i] = i;
    }
    return s;
}

internal static void main() {
    var vec = pairs([6, 4096, 16, 77]);
    fmt.Println(vec.OrTypedNil(2L), len(vec), cap(vec));
    vec = append(vec, array<uintptr>([1, 2]));
    fmt.Println(vec.OrTypedNil(2L));

    var flat = numbers(8);
    var view = @unsafe.Slice(array<nint>.AliasPointer(Ꮡ(flat, 0), 2), 4);
    var inner = view[1][..];
    view[0][1] = 100;
    view[1].Assign(array<nint>([20, 21]));
    flat[6] = 60;
    fmt.Println(flat, view.OrTypedNil(2L), inner);

    ref var viewᴛ1 = ref view[2];
    ref var viewᴛ3 = ref view[3];
    (var viewᴛ2, var viewᴛ4) = (view[3].Clone(), view[2].Clone());
    viewᴛ1.Assign(viewᴛ2);
    viewᴛ3.Assign(viewᴛ4);
    fmt.Println(flat, view.OrTypedNil(2L));

    fmt.Println(copy(GoReflect.WithElemDims(view[1..], 2), GoReflect.WithElemDims(view[..2], 2)), flat);
    view = append(GoReflect.WithElemDims(view[..1], 2), array<nint>([-1, -2]), array<nint>([-3, -4]));
    fmt.Println(flat, len(view), cap(view));

    var element = Ꮡ(view, 0);
    element.Assign(array<nint>([7, 8]));
    element.Value[0]++;
    fmt.Println(flat);

    foreach (var i in range(len(view))) {
        view[i][0] *= 2;
    }

    array<nint> Δarray = new(2);
    foreach (var (_, vᴛ1) in range(view)) {
        Δarray.Assign(vᴛ1);

        Δarray[0] = 0;
    }

    fmt.Println(flat, Δarray);

    var ch = new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 2 }));
    ch.ᐸꟷ(array<nint>([31, 32]));
    view[2].Assign(ᐸꟷ(ch));
    reflect.ValueOf(view.OrTypedNil(2L)).Index(1).Set(reflect.ValueOf(array<nint>([41, 42])));
    fmt.Println(flat);

    var whole = GoReflect.WithElemDims(view[..4], 2);
    var wholeʗ1 = whole;
    sort.Slice(whole.OrTypedNil(2L), [GoFunc("main.func1")] (nint i, nint j) => wholeʗ1[i][0] > wholeʗ1[j][0]);
    fmt.Println(flat, whole.OrTypedNil(2L));
    clear(GoReflect.WithElemDims(view[..2], 2));
    fmt.Println(flat, whole.OrTypedNil(2L));

    var middle = @unsafe.Slice(array<nint>.AliasPointer(Ꮡ(flat, 1), 2), 3);
    middle[2].Assign(array<nint>([51, 52]));
    fmt.Println(flat, middle.OrTypedNil(2L));

    ref var p = ref heap<pair>(new pair(new nint[]{61, 62}.array()), out var Ꮡp);
    var named = @unsafe.Slice(Ꮡp, 1);
    named[0].Assign(new pair(new nint[]{63, 64}.array()));
    fmt.Println(p, named, Ꮡ(named, 0) == Ꮡp);

    var texts = slice<@string>(["a", "b", "c", "d"]);
    var rows = @unsafe.Slice(array<@string>.AliasPointer(Ꮡ(texts, 0), 2), 2);
    rows[1].Assign(array<@string>(["x", "y"]));
    texts[0] = "z";
    fmt.Println(texts, rows.OrTypedNil(2L));

    ref var a = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡa);
    var one = @unsafe.Slice(Ꮡa, 1);
    one[0].Assign(array<nint>([3, 4]));
    fmt.Println(a, Ꮡ(one, 0) == Ꮡa, Ꮡ(one, 0).at<nint>(1) == Ꮡa.at<nint>(1));
    a.Assign(array<nint>([5, 6]));
    fmt.Println(one.OrTypedNil(2L), len(one), cap(one));

    ref var h = ref heap<holder>(new holder(name: "h", key: array<byte>([1, 2, 3])), out var Ꮡh);
    var key = @unsafe.Slice(Ꮡh.Ꮡkey, 1);
    key[0].Assign(array<byte>([4, 5, 6]));
    fmt.Println(h);
    h.AssignFrom(new holder(name: "g", key: array<byte>([7, 8, 9])));
    fmt.Println(key.OrTypedNil(3L), Ꮡ(key, 0) == Ꮡh.Ꮡkey);

    fmt.Println(len(@unsafe.Slice(array<nint>.AliasPointer(Ꮡ(flat, 0), 2), 0)));
    fmt.Println(Ꮡ(view, 1) == array<nint>.AliasPointer(Ꮡ(flat, 2), 2), @unsafe.SliceData(view) == Ꮡ(view, 0));
}

} // end main_package
