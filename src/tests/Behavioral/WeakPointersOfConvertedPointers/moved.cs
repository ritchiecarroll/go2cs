namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using weak = weak_package;

partial class main_package {

partial struct entry {
    internal @string name;
    internal slice<nint> list;
}
partial struct table {
    internal nint n;
    internal array<entry> rows = new(4);
    internal array<array<@string>> text = new(4, () => new(2));
}

internal static ж<T> at<T>(@unsafe.Pointer p, nint n) { return @unsafe.Pointer.To<T>(@unsafe.Add(p, n)); }

internal static partial void meet<T>(@string what, Func<nint, ж<T>> f, Func<nint, ж<T>> g) { GoFrame ᒐ = default; try {
    defer([GoFunc("meet[...].func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(what, "panic", r);
        }
    }, ref ᒐ);
    array<nint> equal = new(2), keyed = new(2), weakly = new(2);
    foreach (var i in range(4)) {
        var p = f(i);
        var (m, w) = (new map<ж<T>, nint>{[p] = 1}, new map<weak.Pointer<T>, nint>{[weak.Make<T>(p)] = 1});
        foreach (var j in range(4)) {
            nint k = 1;
            if (i == j) {
                k = 0;
            }
            var q = g(j);
            if (p == q) {
                equal[k]++;
            }
            keyed[k] += m[q];
            var evalᴛ1 = weak.Make<T>(q);
            weakly[k] += w[evalᴛ1];
        }
        runtime.KeepAlive(p.OrTypedNil());
    }
    fmt.Println(what, equal, keyed, weakly);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void movedPointers() {
    const nint size = /* int(unsafe.Sizeof(entry{})) */ 40;
    var s = new slice<entry>(5);
    var t = @new<table>();
    var h = GoReflect.WithElemDims(new slice<array<@string>>(5, () => new(2)), 2);
    var sʗ1 = s;

    var sʗ2 = s;
    meet("slice, from 1 and 4", [GoFunc("movedPointers.func1")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(sʗ1, 1)), i * size + 5), [GoFunc("movedPointers.func2")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(sʗ2, 4)), (i - 3) * size + 5));
    var sʗ3 = s;

    var sʗ4 = s;
    meet("slice, there and from 3", [GoFunc("movedPointers.func3")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(sʗ3, i + 1)), 5), [GoFunc("movedPointers.func4")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(sʗ4, 3)), (i - 2) * size + 5));
    var tʗ1 = t;

    var tʗ2 = t;
    meet("array, from 1 and 3", [GoFunc("movedPointers.func5")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(tʗ1.at(table.Ꮡrows, 1)), (i - 1) * size + 5), [GoFunc("movedPointers.func6")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(tʗ2.at(table.Ꮡrows, 3)), (i - 3) * size + 5));
    var tʗ3 = t;

    var tʗ4 = t;
    meet("array, from it and from 2", [GoFunc("movedPointers.func7")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(tʗ3.Ꮡrows), i * size + 5), [GoFunc("movedPointers.func8")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(tʗ4.at(table.Ꮡrows, 2)), (i - 2) * size + 5));
    var tʗ5 = t;

    var tʗ6 = t;
    meet("array of arrays", [GoFunc("movedPointers.func9")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(tʗ5.Ꮡtext), i * 32 + 5), [GoFunc("movedPointers.func10")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(tʗ6.Ꮡtext), i * 32 + 5));
    var tʗ7 = t;

    var tʗ8 = t;
    meet("array of arrays, there", [GoFunc("movedPointers.func11")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(tʗ7.at(table.Ꮡtext, i)), 0), [GoFunc("movedPointers.func12")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(tʗ8.at(table.Ꮡtext, 1)), (i - 1) * 32));
    var hʗ1 = h;

    var hʗ2 = h;
    meet("slice of arrays", [GoFunc("movedPointers.func13")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(hʗ1, 1)), i * 32), [GoFunc("movedPointers.func14")] ж<byte> (nint i) => at<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(hʗ2, i + 1)), 0));
    runtime.KeepAlive(s);
    runtime.KeepAlive(t.OrTypedNil());
    runtime.KeepAlive(h.OrTypedNil(2L));
}

} // end main_package
