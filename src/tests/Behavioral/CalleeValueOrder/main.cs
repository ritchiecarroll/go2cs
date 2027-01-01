namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal delegate bool action(nint a, nint b);

partial interface shower {
    bool show(nint a, nint b);
}

partial struct item {
    internal @string name;
}

internal static bool show(this ref item i, nint a, nint b) {
    fmt.Println(i.name, a, b);
    return true;
}

internal static bool value(this item i, nint a, nint b) {
    fmt.Println(i.name, a, b);
    return true;
}

partial struct holder_deep /*dyn*/ {
    internal action run;
}

partial struct holder {
    internal action run;
    internal slice<action> runs;
    internal map<@string, action> named;
    internal shower it;
    internal slice<shower> its;
    internal ж<item> ptr;
    internal item val;
    internal holder_deep deep;
}

internal static ж<holder> h;
internal static slice<byte> key = slice<byte>("k"u8);

internal static action act(@string name) {
    return [GoFunc("act.func1")] (nint a, nint b) => {
        fmt.Println(name, a, b);
        return true;
    };
}

internal static void set(@string name) {
    if (h == nil) {
        h = Ꮡ(new holder(runs: new slice<action>(1), named: new map<@string, action>{}, its: new slice<shower>(1)));
    }
    var evalᴛ1 = act(name);
    var evalᴛ2 = act(name);
    var evalᴛ3 = act(name);
    var evalᴛ4 = act(name);
    (h.run, h.runs[0], h.named["k"], h.deep.run) = (evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4);
    (h.it, h.its[0], h.ptr, h.val) = (new itemжshower(Ꮡ(new item(name))), new itemжshower(Ꮡ(new item(name))), Ꮡ(new item(name)), new item(name));
}

internal static ж<holder> get() {
    fmt.Print("get ");
    return h;
}

internal static slice<action> runs() {
    fmt.Print("runs ");
    return h.runs;
}

internal static nint at(nint i) {
    fmt.Print("at ");
    return i;
}

internal static nint one() {
    fmt.Print("one ");
    set("new");
    return 1;
}

internal static (nint, nint) two() {
    fmt.Print("two ");
    set("new");
    return (1, 2);
}

internal static nint pair(nint a, nint b) { return a + b; }

internal static bool ready = func([GoFunc("init.func1")] bool () => {
    set("old");
    return true;
})();
internal static action evalᴛ1ʗ = get().runs[0];
internal static (nint, nint) tupleᴛ1ʗ = two();
internal static bool first = evalᴛ1ʗ(tupleᴛ1ʗ.Item1, tupleᴛ1ʗ.Item2);

internal static partial void main() {
    fmt.Println(ready, first);

    foreach (var (i, f) in range(new Action[]{
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => {
            var evalᴛ1 = runs()[0];
            var (ᴛ1, ᴛ2) = two();
            evalᴛ1(ᴛ1, ᴛ2);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
            runs()[0](one(), 2);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => {
            var evalᴛ2 = at(0);
            var evalᴛ3 = h.runs[evalᴛ2];
            var (ᴛ3, ᴛ4) = two();
            evalᴛ3(ᴛ3, ᴛ4);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => {
            var evalᴛ4 = at(1);
            h.runs[evalᴛ4 - 1](one(), 2);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => {
            var evalᴛ5 = h.runs[len(h.runs) - 1];
            var (ᴛ5, ᴛ6) = two();
            evalᴛ5(ᴛ5, ᴛ6);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => {
            h.runs[len(h.runs) - 1](one(), 2);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => {
            var evalᴛ6 = h.named[builtin.tmpstring(key)];
            var (ᴛ7, ᴛ8) = two();
            evalᴛ6(ᴛ7, ᴛ8);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => {
            h.named[builtin.tmpstring(key)](one(), 2);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => {
            var evalᴛ7 = get().run;
            var (ᴛ9, ᴛ10) = two();
            evalᴛ7(ᴛ9, ᴛ10);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => {
            get().run(one(), 2);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => {
            var evalᴛ8 = (get().Value).run;
            var (ᴛ11, ᴛ12) = two();
            evalᴛ8(ᴛ11, ᴛ12);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => {
            (get().Value).run(one(), 2);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func13")] () => {
            var evalᴛ9 = get().deep.run;
            var (ᴛ13, ᴛ14) = two();
            evalᴛ9(ᴛ13, ᴛ14);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func14")] () => {
            get().deep.run(one(), 2);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func15")] () => {
            var evalᴛ10 = get().it;
            var (ᴛ15, ᴛ16) = two();
            evalᴛ10.show(ᴛ15, ᴛ16);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func16")] () => {
            get().it.show(one(), 2);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func17")] () => {
            var evalᴛ11 = at(0);
            var evalᴛ12 = h.its[evalᴛ11];
            var (ᴛ17, ᴛ18) = two();
            evalᴛ12.show(ᴛ17, ᴛ18);
        },
        [GoFunc("main.func18")] () => {
            var evalᴛ13 = get();
            var (ᴛ19, ᴛ20) = two();
            evalᴛ13.ptr.show(ᴛ19, ᴛ20);
        },
        [GoFunc("main.func19")] () => {
            var evalᴛ14 = get();
            var evalᴛ15 = one();
            evalᴛ14.ptr.show(evalᴛ15, 2);
        },
        [GoFunc("main.func20")] () => {
            var evalᴛ16 = get();
            var (ᴛ21, ᴛ22) = two();
            evalᴛ16.Ꮡval.show(ᴛ21, ᴛ22);
        },
        [GoFunc("main.func21")] () => {
            var evalᴛ17 = get();
            var (ᴛ23, ᴛ24) = two();
            evalᴛ17.val.value(ᴛ23, ᴛ24);
        },
        [GoFunc("main.func22")] () => {
            var evalᴛ18 = get();
            var evalᴛ19 = one();
            evalᴛ18.val.value(evalᴛ19, 2);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func23")] () => {
            var (ᴛ25, ᴛ26) = two();
            h.runs[0](ᴛ25, ᴛ26);
        },
        [GoFunc("main.func24")] () => {
            var (ᴛ27, ᴛ28) = two();
            h.ptr.show(ᴛ27, ᴛ28);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func25")] () => {
            fmt.Println(h != nil && ((get().runs[0]) is var evalᴛ20 && two() is var (ᴛ29, ᴛ30) && evalᴛ20(ᴛ29, ᴛ30)));
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func26")] () => {
            fmt.Println(h == nil || ((get().it) is var evalᴛ21 && two() is var (ᴛ31, ᴛ32) && evalᴛ21.show(ᴛ31, ᴛ32) && ((get()) is var evalᴛ22 && two() is var (ᴛ33, ᴛ34) && evalᴛ22.ptr.show(ᴛ33, ᴛ34))));
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func27")] () => {
            var x = pair(at(1), at(2)) == 3 && ((runs()[at(0)]) is var evalᴛ23 && two() is var (ᴛ35, ᴛ36) && evalᴛ23(ᴛ35, ᴛ36));
            fmt.Println(x);
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func28")] () => {
            var evalᴛ24 = at(5);
            var evalᴛ25 = runs()[0];
            var (ᴛ37, ᴛ38) = two();
            fmt.Println(evalᴛ24, evalᴛ25(ᴛ37, ᴛ38), at(6));
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func29")] () => {
            for (nint n = 0; n < 2 && ((get().run) is var evalᴛ26 && two() is var (ᴛ39, ᴛ40) && evalᴛ26(ᴛ39, ᴛ40)); n++) {
                set("old");
            }
        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func30")] () => { GoFrame ᒐ = default; try {
            defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1.Item1, ᴛ1.Item2), get().runs[0], two(), ref ᒐ);
            fmt.Println("body");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func31")] () => { GoFrame ᒐ = default; try {
            defer(((runs()[at(0)]) is {} fnᴛ1 ? new Func<nint, nint, bool>(fnᴛ1) : null), one(), (nint)2, ref ᒐ);
            fmt.Println("body");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func32")] () => {
            switch (ᐧ) {
            case {} when ((get().runs[0]) is var evalᴛ27 && two() is var (ᴛ41, ᴛ42) && evalᴛ27(ᴛ41, ᴛ42)): {
                fmt.Println("case");
                break;
            }}

        },
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func33")] () => {
            @try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func33.1")] () => {
                var evalᴛ28 = runs()[at(3)];
                var (ᴛ43, ᴛ44) = two();
                evalᴛ28(ᴛ43, ᴛ44);
            });
        }
    }.slice())) {
        set("old");
        fmt.Print(i, " ");
        f();
    }
}

internal static partial void @try(Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
