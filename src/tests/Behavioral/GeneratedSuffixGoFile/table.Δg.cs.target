namespace go;

partial class main_package {

partial struct Table {
    public slice<@string> Rows;
}

public static void Add(this ref Table t, @string row) {
    t.Rows = append(t.Rows, row);
}

public static nint Len(this Table t) {
    return len(t.Rows);
}

} // end main_package
