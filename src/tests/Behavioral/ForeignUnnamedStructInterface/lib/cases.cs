namespace go.ForeignUnnamedStructInterface;

partial class lib_package {

partial struct Box {
    public nint N;
}

internal static void Add⁔(/*this*/ ref Box b, nint n) { b.N += n; }
internal static nint Get⁔(/*this*/ ref Box b) { return b.N; }


public partial struct Casesᴛ1 /*dyn*/ {
    public Box Box;
    public @string Text;
    public array<nint> Arr = new(2);
}
[GoLazy] partial class lazyᴛCases { public static readonly ж<slice<Casesᴛ1>> ᏑCases = new StaticBox<slice<Casesᴛ1>>([new(new Box(1), "a", array<nint>([1, 2])), new(new Box(2), "b", array<nint>([3, 4]))]); }
public static ref slice<Casesᴛ1> Cases => ref ((StaticBox<slice<Casesᴛ1>>)ᏑCases).ValueSlot;


public partial struct Oneᴛ1 /*dyn*/ {
    public Box Box;
    public Action F;
}
public static readonly ж<Oneᴛ1> ᏑOne = new StaticBox<Oneᴛ1>(new Oneᴛ1(Box: new Box(5)));
public static ref Oneᴛ1 One => ref ((StaticBox<Oneᴛ1>)ᏑOne).ValueSlot;

public partial struct Held_Part /*dyn*/ {
    public Box In;
    public map<@string, nint> M;
}

public partial struct Held_Ptr /*dyn*/ {
    public Box In;
}

partial struct Held {
    public Held_Part Part;
    public ж<Held_Ptr> Ptr;
}

public static ж<Held> NewHeld() {
    var h = Ꮡ(new Held(Ptr: Ꮡ(new Held_Ptr(new Box(9)))));
    h.Part.In.N = 7;
    return h;
}

} // end lib_package
