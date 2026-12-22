namespace go.ForeignAliasSpelling.forms;

partial class pb_package {

partial struct Response_File {
    public @string Name;
    public @string Content;
}

partial struct Response {
    public slice<ж<Response_File>> File;
}

} // end pb_package
