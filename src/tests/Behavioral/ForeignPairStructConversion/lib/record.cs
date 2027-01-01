namespace go.ForeignPairStructConversion;

partial class lib_package {







partial struct Record {
    public Table_In In;
    public Func<nint, Table_Make> Make;
    public map<@string, Table_In> Map;
    public ж<Table_In> Ptr;
    public slice<Table_In> List;
    public array<Table_In> Arr = new(2);
    public nint N;
}

} // end lib_package
