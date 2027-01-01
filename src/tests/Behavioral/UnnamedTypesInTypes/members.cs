global using members_pairᴛ1 = go.main_package.members_pair;

namespace go;

using json = encoding.json_package;
using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using encoding;
using go.sync;

partial class main_package {

partial interface Named {
    @string Name();
}

partial struct Dog {
    public @string N;
}

public static @string Name(this Dog d) { return d.N; }

partial struct kennel_dogs /*dyn*/ {
    /*embed*/ public ж<Dog> Dog;
}

partial struct kennel_errs /*dyn*/ {
    /*embed*/ internal error error;
}

partial struct kennel {
    internal map<kennel_dogsᴛ1, kennel_dogs> dogs;
    internal slice<Box<members_type>> boxes;
    internal atomic.Pointer<members_typeᴛ1> pool;
    internal map<kennel_errsᴛ1, kennel_errs> errs;
}

partial struct tree_kids /*dyn*/ {
    public nint L, R;
}

partial struct tree {
    internal map<tree_kids, Box<ж<tree_kidsᴛ1>>> kids;
}


partial struct Δtype /*dyn*/ {
    public nint X, Y;
}
[GoLazy] partial class lazyᴛtable { internal static map<@string, Box<Δtype>> table = new map<@string, Box<Δtype>>{["a"] = new(new Δtype(1, 2))}; }

[GoLazy] partial class lazyᴛlookup { internal static Func<map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>, members_m> lookup = [GoFunc("init.func1")] (map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m> m) => m[new UnnamedTypesInTypes.lib_package.Page_Indexᴛ1(1)]; }

internal static slice<K> /*r*/ keys<M, K, V>(M m)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{
    slice<K> r = default;

    foreach (var (k, _) in m) {
        r = append(r, k.ΔCopy());
    }
    return r;
}

internal static ж<kennel> add(this ж<kennel> Ꮡk, Dog dʗp) {
    ref var k = ref Ꮡk.DerefOrNull();
    ref var d = ref heap(dʗp, out var Ꮡd);

    k.dogs[new kennel_dogsᴛ1(d)] = new kennel_dogs(Ꮡd);
    return Ꮡk;
}

internal partial struct generic_R0 /*dyn*/ {
    public @string G;
}

internal static map<generic_R0, T> generic<T>(T v) {
    return new map<generic_R0, T>{[new("g")] = v.ΔCopy()};
}

internal partial struct members_type /*dyn*/ {
    /*embed*/ public Dog Dog;
    public nint Age; /*`json:"age"`*/
}

internal partial struct members_typeᴛ1 /*dyn*/ {
    public nint Hits;
}

public partial struct members_m /*dyn*/ {
    public nint B;
}

internal partial struct members_pair /*dyn*/ {
    internal map<UnnamedTypesInTypes.lib_package.Page_Twoᴛ2, UnnamedTypesInTypes.lib_package.Page_Twoᴛ3> a;
}

internal partial struct members_typeᴛ2 /*dyn*/ {
    public nint X, Z;
}

internal static partial void members() {
    var k = (Ꮡ(new kennel(dogs: new map<kennel_dogsᴛ1, kennel_dogs>{}))).add(new Dog("rex"));
    foreach (var (a, b) in k.dogs) {
        Named n = a;
        fmt.Println(n.Name(), b.Name(), ((Named)b).Name());
    }
    k.boxes = append(k.boxes, new Box<members_type>());
    k.boxes[0].V.Age = 3;
    k.boxes[0].V.N = "bo";
    var (js, err) = json.Marshal(k.boxes);
    var evalᴛ1 = k.boxes[0].V.Name();
    fmt.Println((@string)js, err, evalᴛ1);
    k.Ꮡpool.Store(Ꮡ(new members_typeᴛ1(8)));
    k.Ꮡpool.Load().Value.Hits++;
    fmt.Println((~k.Ꮡpool.Load()).Hits);
    k.errs = new map<kennel_errsᴛ1, kennel_errs>{[new(1)] = new(errors.New("bad"))};
    fmt.Println(k.errs[new kennel_errsᴛ1(1)]);
    error e = k.errs[new kennel_errsᴛ1(1)];
    fmt.Println(e.Error());
    fmt.Println(reflect.TypeOf(k.Value).Field(1).Type, reflect.TypeOf(new tree()).Field(0).Type);
    var evalᴛ2 = lookup(new map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>{[new(1)] = new(5)});
    fmt.Println(table["a"].V.Y, evalᴛ2);
    var ks = keys<map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>, UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>(new map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>{[new(2)] = new(), [new(1)] = new()});
    var ksʗ1 = ks;
    sort.Slice(ks, [GoFunc("members.func1")] (nint i, nint j) => ksʗ1[i].A < ksʗ1[j].A);
    fmt.Println(ks);
    fmt.Println(generic((nint)4)[new generic_R0("g")]);
    ref var m = ref heap(new Δsync.Map(), out var Ꮡm);
    Ꮡm.Store(new UnnamedTypesInTypes.lib_package.Page_Indexᴛ1(1), new members_m(2));
    var (v, ok) = Ꮡm.Load(new UnnamedTypesInTypes.lib_package.Page_Indexᴛ1(1));
    fmt.Println(v._<members_m>().B, ok);
    var t = new tree(kids: new map<tree_kids, Box<ж<tree_kidsᴛ1>>>{[new(1, 2)] = new()}
    );
    fmt.Println(len(t.kids), t.kids[new tree_kids(1, 2)].V == nil);
    func([GoFunc("members.func2")] () => {
        var p = new members_pairᴛ1(a: new map<UnnamedTypesInTypes.lib_package.Page_Twoᴛ2, UnnamedTypesInTypes.lib_package.Page_Twoᴛ3>{[new(1)] = new(2)});
        p.a[new UnnamedTypesInTypes.lib_package.Page_Twoᴛ2(3)] = new UnnamedTypesInTypes.lib_package.Page_Twoᴛ3(4);
        fmt.Println(p);
    })();
    var c = new channel<map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>>(1);
    c.ᐸꟷ(new map<UnnamedTypesInTypes.lib_package.Page_Indexᴛ1, members_m>{[new(9)] = new(9)});
    foreach (var (kᴛ1, vᴛ1) in ᐸꟷ(c)) {
        var kΔ1 = kᴛ1;
        var vΔ1 = vᴛ1;

        (kΔ1.A, vΔ1.B) = (vΔ1.B, kΔ1.A + 1);
        fmt.Println(kΔ1, vΔ1);
    }
    var any1 = (any)new Box<Δtype>();
    var (_, same) = any1._<Box<Δtype>>(ᐧ);
    var (_, other) = any1._<Box<members_typeᴛ2>>(ᐧ);
    fmt.Println(same, other);
}

partial struct S {
    /*embed*/ public ж<Dog> Dog;
}

internal static partial void conversions() {
    var d = Ꮡ(new Dog("a"));
    fmt.Println(((Named)new S(d)).Name());
    var x = new kennel_dogs(d);
    fmt.Println(((Named)x).Name());
    var y = new kennel_dogsᴛ1(d.Value);
    fmt.Println(((Named)y).Name());
    Named n = new kennel_dogs(d);
    fmt.Println(n.Name());
}

partial struct kennel_dogsᴛ1 /*dyn*/ {
    /*embed*/ public Dog Dog;
}

partial struct kennel_errsᴛ1 /*dyn*/ {
    public nint Code;
}


partial struct tree_kidsᴛ1_Inner /*dyn*/ {
    public array<H_e> E = new(2);
}

partial struct tree_kidsᴛ1 /*dyn*/ {
    public map<H_dᴛ1, tree_kidsᴛ1_Inner> Inner;
}

} // end main_package
