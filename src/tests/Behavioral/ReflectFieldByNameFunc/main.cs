namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct person {
    public @string Name;
    public nint Age;
    internal slice<@string> tags;
}

partial struct pair {
    public nint ID;
    public nint Id;
}

partial struct deep {
    public nint Depth, Shared;
}
partial struct middle {
    /*embed*/ internal deep deep;
    public nint Level;
}
partial struct Outer {
    /*embed*/ internal middle middle;
    public @string Top;
    public @string Shared;
}

partial struct viaPointer {
    /*embed*/ public ж<Outer> Outer;
    public bool Own;
}

partial struct left {
    public nint Side, OnlyLeft;
}
partial struct right {
    public nint Side;
}
partial struct both {
    /*embed*/ internal left left;
    /*embed*/ internal right right;
}

partial struct a {
    /*embed*/ internal deep deep;
}
partial struct b {
    /*embed*/ internal deep deep;
}
partial struct twice {
    /*embed*/ internal a a;
    /*embed*/ internal b b;
}

partial struct below {
    public nint Side;
}
partial struct carrier {
    /*embed*/ internal below below;
}
partial struct hidden {
    /*embed*/ internal left left;
    /*embed*/ internal right right;
    /*embed*/ internal carrier carrier;
}

partial struct Loop {
    public nint Count;
    /*embed*/ public ж<Loop> ΔLoop;
}

partial struct sized {
    public array<byte> Hash = new(4);
    public channel/*<-*/<nint> Send = channel/*<-*/<nint>.SendOnly;
}
partial struct withSized {
    /*embed*/ internal sized sized;
}

partial struct Number /*num:nint*/;
partial struct holder {
    /*embed*/ public Number Number;
    /*embed*/ public fmt_package.Stringer Stringer;
}

internal static Func<@string, bool> @is(@string want) { return [GoFunc("is.func1")] (@string s) => s == want; }
internal static Func<@string, bool> fold(@string want) { return [GoFunc("fold.func1")] (@string s) => strings.EqualFold(s, want); }

internal static partial void show(@string label, any v, Func<@string, bool> match) {
    var (f, ok) = reflect.TypeOf(v).FieldByNameFunc(match);
    if (!ok) {
        fmt.Println(label, "none", f.Name == ""u8, f.Type == nil, len(f.Index));
        return;
    }
    fmt.Println(label, f.Name, f.Type, f.Index, f.Anonymous, f.IsExported(), f.PkgPath);
}

internal static void value(@string label, any v, Func<@string, bool> match) { GoFrame ᒐ = default; try {
    defer([GoFunc("value.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(label, "panic:", r);
        }
    }, ref ᒐ);
    var f = reflect.ValueOf(v).FieldByNameFunc(match);
    fmt.Println(label, f.IsValid(), f);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    ref var p = ref heap<person>(new person("Ann", 30, ["x"]), out var Ꮡp);
    var evalᴛ1 = @is("Age");
    show("exact", p, evalᴛ1);
    var evalᴛ2 = fold("NAME");
    show("fold", p, evalᴛ2);
    var evalᴛ3 = @is("tags");
    show("unexported", p, evalᴛ3);
    var evalᴛ4 = @is("Email");
    show("no match", p, evalᴛ4);
    show("two direct", new pair(), fold("id"));
    show("one of two", new pair(), @is("Id"));

    show("two depths", new Outer(), @is("Depth"));
    show("one depth", new Outer(), fold("level"));
    show("shallow wins", new Outer(), @is("Shared"));
    show("embed itself", new Outer(), @is("middle"));
    show("inner embed", new Outer(), @is("deep"));
    show("through pointer", new viaPointer(), fold("top"));
    show("pointer embed itself", new viaPointer(), @is("Outer"));
    show("three down", new viaPointer(), @is("Depth"));

    show("ambiguous", new both(), @is("Side"));
    show("beside ambiguous", new both(), @is("OnlyLeft"));
    show("reached twice", new twice(), @is("Depth"));
    show("hidden below", new hidden(), @is("Side"));
    show("loop", new Loop(), @is("Count"));
    show("loop none", new Loop(), @is("Missing"));
    show("array", new withSized(), @is("Hash"));
    show("channel", new withSized(), fold("send"));
    show("direct array", new sized(), @is("Hash"));
    show("defined embed", new holder(), @is("Number"));
    show("interface embed", new holder(), @is("Stringer"));
    show("empty struct", new EmptyStruct(), @is("x"));

    ref var seen = ref heap<slice<@string>>(out var Ꮡseen);
    var (f, ok) = reflect.TypeOf(new Outer()).FieldByNameFunc([GoFunc("main.func1")] (@string s) => {
        Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, s);
        return s == "Top"u8;
    });
    fmt.Println("seen", seen, f.Name, ok);
    seen = default;
    (_, ok) = reflect.TypeOf(new Outer()).FieldByNameFunc([GoFunc("main.func2")] (@string s) => {
        Ꮡseen.ValueSlot = append(Ꮡseen.ValueSlot, s);
        return false;
    });
    fmt.Println("seen", seen, ok);

    var evalᴛ5 = fold("age");
    value("value", p, evalᴛ5);
    var evalᴛ6 = @is("Email");
    value("value none", p, evalᴛ6);
    value("value deep", new Outer(middle: new middle(new deep(7, 8), 9), Shared: "s"), @is("Depth"));
    value("value pointer", new viaPointer(Outer: Ꮡ(new Outer(Top: "t"))), fold("TOP"));
    value("value nil pointer", new viaPointer(), fold("TOP"));
    value("value beside nil pointer", new viaPointer(Own: true), @is("Own"));
    value("value ambiguous", new both(), @is("Side"));
    value("value not a struct", (nint)5, @is("Side"));

    var e = reflect.ValueOf(Ꮡp).Elem().FieldByNameFunc(fold("NAME"));
    e.SetString("Bob");
    var evalᴛ7 = e.CanSet();
    fmt.Println("set", p.Name, evalᴛ7);

    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func3.1")] () => {
            fmt.Println("panic:", recover());
        }, ref ᒐ);
        reflect.TypeOf((nint)3).FieldByNameFunc(@is("x"));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func4.1")] () => {
            fmt.Println("match panic:", recover());
        }, ref ᒐ);
        reflect.TypeOf(Ꮡp.Value).FieldByNameFunc([GoFunc("main.func4.2")] (@string _Δp0) => {
            throw panic("own");
        });
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
