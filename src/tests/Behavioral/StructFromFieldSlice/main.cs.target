namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct T {
    internal array<nint> arr = new(4);
    internal nint n;
}
partial struct W {
    internal T t;
    internal nint k;
}
partial struct D /*[4]nint*/;
partial struct N {
    internal D d;
    internal @string s;
}

internal static ж<T> first(slice<nint> s) { return Ꮡ(s, 0).Reinterpret<nint, T>(); }

internal static void main() {
    var t = Ꮡ(new T(n: 7));
    var tʗ1 = t;
    @try("local slice eq", [GoFunc("main.func1")] () => {
        var s = tʗ1.Ꮡarr.inItsPlace().slice();
        fmt.Println("local slice eq", Ꮡ(s, 0).Reinterpret<nint, T>() == tʗ1);
    });
    var tʗ2 = t;
    @try("local slice n", [GoFunc("main.func2")] () => {
        var s = tʗ2.Ꮡarr.inItsPlace().slice();
        fmt.Println("local slice n", (Ꮡ(s, 0).Reinterpret<nint, T>()).n);
    });
    var tʗ3 = t;
    @try("store", [GoFunc("main.func3")] () => {
        var s = tʗ3.Ꮡarr.inItsPlace().slice();
        (Ꮡ(s, 0).Reinterpret<nint, T>()).n = 8;
        fmt.Println("store", tʗ3.n);
    });
    var tʗ4 = t;
    @try("param", [GoFunc("main.func4")] () => {
        fmt.Println("param", first(tʗ4.Ꮡarr.inItsPlace().slice()) == tʗ4, first(tʗ4.Ꮡarr.inItsPlace().slice()).n);
    });
    var tʗ5 = t;
    @try("part", [GoFunc("main.func5")] () => {
        fmt.Println("part", first(tʗ5.Ꮡarr.inItsPlace().slice(0, 2)) == tʗ5, first(tʗ5.Ꮡarr.inItsPlace().slice(0, 1)).n);
    });
    var tʗ6 = t;
    @try("slicedata", [GoFunc("main.func6")] () => {
        var s = tʗ6.Ꮡarr.inItsPlace().slice();
        var p = @unsafe.SliceData(s).Reinterpret<nint, T>();
        fmt.Println("slicedata", p == tʗ6, p.n);
    });
    var tʗ7 = t;
    @try("moved back", [GoFunc("main.func7")] () => {
        var s = tʗ7.Ꮡarr.inItsPlace().slice();
        var p = @unsafe.Pointer.To<T>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 2)), -16));
        fmt.Println("moved back", p == tʗ7, p.n);
    });
    var tʗ8 = t;
    @try("resliced", [GoFunc("main.func8")] () => {
        var s = tʗ8.Ꮡarr.inItsPlace().slice(2);
        var p = @unsafe.Pointer.To<T>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), -16));
        fmt.Println("resliced", p == tʗ8, p.n);
    });
    var tʗ9 = t;
    @try("element", [GoFunc("main.func9")] () => {
        var p = @unsafe.Pointer.To<T>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(tʗ9.at(T.Ꮡarr, 1)), -8));
        fmt.Println("element", p == tʗ9, p.n);
    });
    @try("nested", [GoFunc("main.func10")] () => {
        var w = Ꮡ(new W(k: 3));
        w.t.n = 4;
        var s = w.Ꮡt.Ꮡarr.inItsPlace().slice();
        var p = Ꮡ(s, 0).Reinterpret<nint, W>();
        fmt.Println("nested", p == w, p.k, p.t.n, Ꮡ(s, 0).Reinterpret<nint, T>() == w.Ꮡt);
    });
    @try("var", [GoFunc("main.func11")] () => {
        ref var v = ref heap(new T(), out var Ꮡv);
        v.n = 5;
        var s = Ꮡv.Ꮡarr.inItsPlace().slice();
        var p = Ꮡ(s, 0).Reinterpret<nint, T>();
        p.n++;
        fmt.Println("var", v.n, p == Ꮡv);
    });
    @try("defined", [GoFunc("main.func12")] () => {
        var x = Ꮡ(new N(s: "hi"));
        var s = x.Ꮡd.inItsPlace().Value[..];
        var p = Ꮡ(s, 0).Reinterpret<nint, N>();
        fmt.Println("defined", p == x, p.s);
    });
    @try("slice of structs", [GoFunc("main.func13")] () => {
        var ts = new slice<T>(3, () => new());
        ts[1].n = 6;
        var s = Ꮡ(ts, 1).Ꮡarr.inItsPlace().slice();
        var p = Ꮡ(s, 0).Reinterpret<nint, T>();
        fmt.Println("slice of structs", p == Ꮡ(ts, 1), p.n);
    });
    var tʗ10 = t;
    @try("appended", [GoFunc("main.func14")] () => {
        var s = append(tʗ10.Ꮡarr.inItsPlace().slice(0, 0), (nint)1, (nint)2);
        var p = Ꮡ(s, 0).Reinterpret<nint, T>();
        fmt.Println("appended", p == tʗ10, p.n, tʗ10.arr);
    });

    pointers();
    structs();
}

} // end main_package
