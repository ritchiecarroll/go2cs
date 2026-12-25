namespace go.ForeignArrayDefinedType;

partial class lib_package {

partial struct Item {
    public nint N;
}

partial struct Arr /*[2]Item*/;
partial struct Ptrs /*[2]ж<Item>*/;
/*[2][3]*/ partial struct Grid /*[2]array<Item>*/;
partial struct Of /*[2]Arr*/;
partial struct Maps /*[2]map<Item, slice<ж<Item>>>*/;
partial struct Funcs /*[2]Func<Item, Item>*/;
partial struct Ints /*[2]nint*/;
partial struct Pair<T> /*[2]T*/;
partial struct Deep /*Arr*/;

internal static nint Sum⁔(/*this*/ Arr a) {
    a = a.Clone();

    return a[0].N + a[1].N;
}

partial struct Needy {
    public array<nint> B = new(2);
}
partial struct Needies /*[2]Needy*/;

partial struct Items /*[]Item*/;

} // end lib_package
