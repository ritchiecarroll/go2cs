namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct pair {
    internal nint a, b;
}

internal static nint note(@string s, nint v) {
    fmt.Print(s, " ");
    return v;
}

internal static void main() {
    var x = slice<byte>([(byte)'a']);
    var xʗ1 = x;
    var exprᴛ1 = ((@string)x);
    switch (ᐧ) {
    case {} when exprᴛ1 == func([GoFunc("main.func1")] @string () => {
        xʗ1[0] = (byte)'b';
        return "b";
    })(): {
        fmt.Println("b");
        break;
    }
    default: {
        fmt.Println("default", (@string)x);
        break;
    }}

    nint n = 3;
    var m = new map<@string, nint>{["k"] = 3};
    var mʗ1 = m;
    var mʗ2 = m;
    switch (n) {
    case var ᴛ when ᴛ == func([GoFunc("main.func2")] nint () => {
        mʗ1["k"]++;
        return mʗ1["k"];
    })() || ᴛ == 9: {
        fmt.Println("four");
        break;
    }
    case var ᴛ when ᴛ == func([GoFunc("main.func3")] nint () => {
        mʗ2["k"]--;
        return mʗ2["k"];
    })(): {
        fmt.Println("three", m);
        break;
    }}

    var xʗ2 = x;
    var xʗ3 = x;
    switch (ᐧ) {
    case {} when (func([GoFunc("main.func4")] bool () => {
        xʗ2[0]++;
        return false;
    })()) || (func([GoFunc("main.func5")] bool () => {
        xʗ3[0]++;
        return xʗ3[0] == 'd';
    })()): {
        fmt.Println((@string)x);
        break;
    }}

    var xʗ4 = x;
    var xʗ5 = x;
    var matchᴛ1 = false;
    if (x[0] is (byte)'q') { matchᴛ1 = true;
        fmt.Println("no");
    }
    else if (func([GoFunc("main.func6")] bool () => {
        xʗ4[0]++;
        return true;
    })()) {
        fmt.Println((@string)x);
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && (func([GoFunc("main.func7")] bool () => {
        xʗ5[0] = (byte)'!';
        return true;
    })())) { matchᴛ1 = true;
        fmt.Println((@string)x);
    }

    var mʗ3 = m;
    var mʗ4 = m;
    switch (note("tag", n)) {
    case var ᴛ when ᴛ == note("one", 1) || ᴛ == func([GoFunc("main.func8")] nint () => {
        return note("two", mʗ3["k"] + 1);
    })(): {
        fmt.Println("no");
        break;
    }
    case var ᴛ when ᴛ == func([GoFunc("main.func9")] nint () => {
        return note("three", mʗ4["k"]);
    })() || ᴛ == note("never", 3): {
        fmt.Println("matched");
        break;
    }}

    foreach (var i in range(3)) {
        ref var p = ref heap<pair>(new pair(i, i * i), out var Ꮡp);
        switch (p.b) {
        case var ᴛ when ᴛ == func([GoFunc("main.func10")] nint () => {
            var q = Ꮡp;
            return q.a * 2;
        })(): {
            fmt.Println("double", i);
            break;
        }
        case var ᴛ when ᴛ == func([GoFunc("main.func11")] nint () => {
            return func([GoFunc("main.func11.1")] nint () => {
                return Ꮡp.Value.a;
            })();
        })(): {
            fmt.Println("same", i);
            break;
        }}

    }

    any e = new pair(1, 2);
    var xʗ6 = x;
    switch (e) {
    case var ᴛ when AreEqual(ᴛ, func([GoFunc("main.func12")] any () => {
        return new pair(len(xʗ6), 2);
    })()): {
        fmt.Println("pair");
        break;
    }}

outer:
    for (;;) {
        {
            var s = x;
            var sʗ1 = s;
            switch (ᐧ) {
            case {} when func([GoFunc("main.func13")] bool () => {
                sʗ1[0] = (byte)'#';
                return len(sʗ1) == 1;
            })(): {
                goto break_outer;
                break;
            }}
        }

continue_outer:;
    }
break_outer:;
    fmt.Println((@string)x);
    changed();
}

internal static nint put(ref slice<nint> p) {
    p = [2];
    return 9;
}

internal static partial void changed() {
    nint n = 1;
    ref var a = ref heap<array<nint>>(out var Ꮡa);
    a = array<nint>([1, 1]);
    ref var s = ref heap<slice<nint>>(out var Ꮡs);
    s = slice<nint>([1]);
    [GoFunc("changed.func1")] nint bump() {
        n++;
        Ꮡa.Value[0]++;
        return 9;
    }

    switch (2) {
    case var ᴛ when ᴛ == bump(): {
        fmt.Println("no");
        break;
    }
    case var ᴛ when ᴛ == func([GoFunc("changed.func2")] nint () => {
        return n;
    })(): {
        fmt.Println("variable", n);
        break;
    }}

    switch (3) {
    case var ᴛ when ᴛ == bump() || ᴛ == put(ref s): {
        fmt.Println("no");
        break;
    }
    case var ᴛ when ᴛ == func([GoFunc("changed.func3")] nint () => {
        return Ꮡa.Value[0];
    })(): {
        fmt.Println("array", a);
        break;
    }}

    switch (2) {
    case var ᴛ when ᴛ == func([GoFunc("changed.func4")] nint () => {
        return Ꮡs.ValueSlot[0];
    })(): {
        fmt.Println("through a pointer", s);
        break;
    }}

    {
        s = [5];
        switch (5) {
        case var ᴛ when ᴛ == func([GoFunc("changed.func5")] nint () => {
            Ꮡs.ValueSlot = append(Ꮡs.ValueSlot, (nint)6);
            return 9;
        })(): {
            fmt.Println("no");
            break;
        }
        case var ᴛ when ᴛ == func([GoFunc("changed.func6")] nint () => {
            return Ꮡs.ValueSlot[0] * (len(Ꮡs.ValueSlot) - 1);
        })(): {
            fmt.Println("init statement", s);
            break;
        }}
    }

}

} // end main_package
