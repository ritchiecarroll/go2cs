namespace go;

using fmt = fmt_package;
using Δany = ReservedImportNames.any_package;
using Δarray = ReservedImportNames.array_package;
using renamed = ReservedImportNames.slice_package;
using ReservedImportNames;
using Δslice = ReservedImportNames.slice_package;

partial class main_package {

partial struct message {
    public ж<Δany.Any> Request;
    public any Value;
}

internal static slice<any> goTypes = [
    (ж<message>)nil,
    (ж<Δany.Any>)nil,
    (@string)"text"
];

internal static any one = Ꮡ(new Δany.Any(URL: "one"));

internal static map<@string, any> byName = new map<@string, any>{["a"] = (nint)1, ["b"] = new Δany.Any(URL: "u")};

internal static partial @string describe(any v) {
    switch (v.type()) {
    case {} Δt when Δt._<fmt.Stringer>(out var t): {
        return t.String();
    }
    case slice<any> t: {
        return fmt.Sprint("list of ", len(t));
    }
    case null: {
        return "nil";
    }}

    return fmt.Sprintf("%T"u8, v);
}

partial interface counter {
    nint Count();
}

internal static map<@string, counter> counters = new map<@string, counter>{["item"] = new array_Itemжcounter(Ꮡ(new Δarray.Item(N: 10)))};

internal static partial void main() {
    fmt.Println(counters["item"].Count(), counters["item"].Count());

    foreach (var (_, t) in range(goTypes)) {
        fmt.Printf("%T\n"u8, t);
    }

    fmt.Println(one._<ж<Δany.Any>>().URL, byName["a"], byName["b"]);
    fmt.Println(describe(one), describe(goTypes), describe(default), describe(new message(Ꮡ(new Δany.Any(URL: "x")), (nint)1)));

    var items = slice<Δarray.Item>([new(N: 1), new(N: 2)]);
    var @fixed = array<ж<Δarray.Item>>([Δarray.New(3), Ꮡ(new Δarray.Item(N: 4))]);
    fmt.Println(items, @fixed[0].N, @fixed[1].N, new Δarray.Item(N: 5));

    own(6);
    fmt.Println(renamed.New(7).N, Ꮡ(new renamed.Item(N: 8)));
}

} // end main_package
