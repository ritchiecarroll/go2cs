namespace go.ForeignPairStructConversion;

partial class lib_package {

partial struct Table_In /*dyn*/ {
    public nint A;
}

partial struct Table_Make /*dyn*/ {
    public @string B;
}





partial struct Table {
    public Table_In In;
    public Func<nint, Table_Make> Make;
    public map<@string, Table_In> Map;
    public ж<Table_In> Ptr;
    public slice<Table_In> List;
    public array<Table_In> Arr = new(2);
    public nint N;
}

partial struct Defined /*Table*/;








partial struct Rowsᴛ1 /*dyn*/ {
    public Table_In In;
    public Func<nint, Table_Make> Make;
    public map<@string, Table_In> Map;
    public ж<Table_In> Ptr;
    public slice<Table_In> List;
    public array<Table_In> Arr = new(2);
    public nint N;
}
public static readonly ж<Rowsᴛ1> ᏑRows = new StaticBox<Rowsᴛ1>(new Rowsᴛ1());
public static ref Rowsᴛ1 Rows => ref ((StaticBox<Rowsᴛ1>)ᏑRows).ValueSlot;

internal static void init() {
    Rows.In.A = 1;
    Rows.Make = [GoFunc("init.0.func1")] (nint i) => new Table_Make((@string)(rune)('a' + i));
    Rows.Map = new map<@string, Table_In>{["k"] = new(2)};
    Rows.Ptr = Ꮡ(new Table_In(3));
    Rows.List = [new(4), new(5)];
    Rows.Arr[1].A = 6;
    Rows.N = 7;
}

partial struct Holder_In /*dyn*/ {
    public nint A, B;
}

partial struct Holder {
    public Holder_In In;
    public nint N;
}


partial struct Pair {
    public Table_In In;
    public array<nint> N = new(2);
}



partial struct Pairsᴛ1 /*dyn*/ {
    public Table_In In;
    public array<nint> N = new(2);
}
public static readonly ж<Pairsᴛ1> ᏑPairs = new StaticBox<Pairsᴛ1>(new Pairsᴛ1());
public static ref Pairsᴛ1 Pairs => ref ((StaticBox<Pairsᴛ1>)ᏑPairs).ValueSlot;

public static ж<Pair> NewPair() { return Ꮡ(new Pair(N: array<nint>([5, 6]))); }

partial struct Signals {
    public channel<EmptyStruct> Done;
    public map<@string, EmptyStruct> Set;
    public array<nint> N = new(2);
}

} // end lib_package
