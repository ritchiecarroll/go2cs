namespace go.AotDecodeStructValues;

using deep = go.AotDecodeStructValues.deep_package;
using go.AotDecodeStructValues;

partial class lib_package {

partial struct Config {
    public @string Name;
    public map<@string, deep.Item> Items;
}

partial struct Author {
    public @string By;
}

partial struct Stamped {
    /*embed*/ public Author Author;
    public @string Title;
}

} // end lib_package
