global using alias = go.main_package.Inner;

namespace go;

using fmt = fmt_package;
using Δio = io_package;
using reflect = reflect_package;
using lib = AnonStructTypeText.lib_package;
using AnonStructTypeText;

partial class main_package {

partial struct Inner {
    public nint B;
}

partial struct Box<T> {
    public T V;
}

partial struct count /*num:nint*/;

partial interface Reader {
    nint Read();
}

partial struct Tree_Inner /*dyn*/ {
    public Inner Inner;
}

partial struct Tree_Lib /*dyn*/ {
    /*embed*/ public AnonStructTypeText.lib_package.Inner Inner;
}

partial struct Tree {
    public Tree_Inner Inner;
    public Tree_Lib Lib;
}

internal partial struct main_v /*dyn*/ {
    /*embed*/ public Inner Inner;
}

internal partial struct main_vᴛ1 /*dyn*/ {
    public ж<Inner> Inner;
}

internal partial struct main_vᴛ2 /*dyn*/ {
    /*embed*/ public ж<Inner> Inner;
}

internal partial struct main_vᴛ3 /*dyn*/ {
    public lib.Inner Inner;
}

internal partial struct main_vᴛ4 /*dyn*/ {
    /*embed*/ public ж<AnonStructTypeText.lib_package.Inner> Inner;
}

internal partial struct main_vᴛ5 /*dyn*/ {
    public lib.Inner Inner;
    /*embed*/ public ж<Box<nint>> Box;
}

internal partial struct main_vᴛ6 /*dyn*/ {
    public Box<nint> Box;
}

internal partial struct main_vᴛ7 /*dyn*/ {
    /*embed*/ public Box<@string> Box;
}

internal partial struct main_vᴛ8 /*dyn*/ {
    public Reader Reader;
}

internal partial struct main_vᴛ9 /*dyn*/ {
    /*embed*/ public Reader Reader;
}

internal partial struct main_vᴛ10 /*dyn*/ {
    /*embed*/ public io_package.Reader Reader;
}

internal partial struct main_vᴛ11 /*dyn*/ {
    public Δio.Reader Reader;
}

internal partial struct main_vᴛ12 /*dyn*/ {
    public lib.Namer Namer;
}

internal partial struct main_vᴛ13 /*dyn*/ {
    internal count count;
}

internal partial struct main_vᴛ14 /*dyn*/ {
    /*embed*/ internal count count;
}

internal partial struct main_vᴛ15 /*dyn*/ {
    internal nint @int;
}

internal partial struct main_vᴛ16 /*dyn*/ {
    /*embed*/ internal nint @int;
}

internal partial struct main_vᴛ17 /*dyn*/ {
    internal @string @string;
}

internal partial struct main_vᴛ18 /*dyn*/ {
    /*embed*/ internal byte @byte;
}

internal partial struct main_vᴛ19 /*dyn*/ {
    internal byte @byte;
}

internal partial struct main_vᴛ20 /*dyn*/ {
    internal error error;
}

internal partial struct main_vᴛ21 /*dyn*/ {
    /*embed*/ internal error error;
}

internal partial struct main_vᴛ22 /*dyn*/ {
    /*embed*/ internal any any;
}

internal partial struct main_vᴛ23 /*dyn*/ {
    /*embed*/ internal alias alias;
}

internal partial struct main_vᴛ24 /*dyn*/ {
    internal alias alias;
}

internal partial struct main_vᴛ25 /*dyn*/ {
    public Inner Inner; /*`json:"inner"`*/
    /*embed*/ internal count count; /*`json:"n"`*/
}

internal partial struct main_vᴛ26 /*dyn*/ {
    public Tree_Inner Inner;
}

internal static void main() { GoFrame ᒐ = default; try {
    show(new Tree_Inner(new Inner(2)));
    show(new main_v(new Inner(2)));
    show(new main_vᴛ1());
    show(new main_vᴛ2());
    show(new main_vᴛ3());
    show(new Tree_Lib());
    show(new main_vᴛ4());
    show(new main_vᴛ5());
    show(new main_vᴛ6());
    show(new main_vᴛ7());
    show(new main_vᴛ8());
    show(new main_vᴛ9());
    show(new main_vᴛ10());
    show(new main_vᴛ11());
    show(new main_vᴛ12());
    show(new main_vᴛ13());
    show(new main_vᴛ14());
    show(new main_vᴛ15());
    show(new main_vᴛ16());
    show(new main_vᴛ17());
    show(new main_vᴛ18());
    show(new main_vᴛ19());
    show(new main_vᴛ20());
    show(new main_vᴛ21());
    show(new main_vᴛ22());
    show(new main_vᴛ23());
    show(new main_vᴛ24());
    show(new main_vᴛ25());
    show(new main_vᴛ26());
    show(slice<Tree_Inner>([]));
    show(new map<@string, ж<main_v>>{});
    show([GoFunc("main.func1")] main_v (Tree_Inner _) => new main_v());
    show(new Tree().Inner);
    show(new Tree().Lib);
    show(new Box<Tree_Inner>());

    var inner = reflect.TypeFor<Inner>();
    show(reflect.New(reflect.StructOf([new(Name: "Inner", Type: inner)])).Elem().Interface());
    show(reflect.New(reflect.StructOf([new(Name: "Inner", Type: inner, Anonymous: true)])).Elem().Interface());

    defer([GoFunc("main.func2")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    any v = new Tree_Inner();
    fmt.Println(v._<main_v>());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void show(any v) {
    var t = reflect.TypeOf(v);
    fmt.Printf("%T | %s"u8, v, t);
    if (t.Kind() == reflect.Struct) {
        foreach (var i in range(t.NumField())) {
            fmt.Print(" | ", t.Field(i).Name, " ", t.Field(i).Anonymous);
        }
        fmt.Printf(" | %#v"u8, v);
    }
    fmt.Println();
}

} // end main_package
