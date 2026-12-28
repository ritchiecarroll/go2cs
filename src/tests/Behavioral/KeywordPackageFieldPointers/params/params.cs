namespace go.KeywordPackageFieldPointers;

partial class params_package {

partial struct ChainConfig {
    public nint ID;
    public slice<@string> Forks;
}

internal static nint Add⁔(/*this*/ ref ChainConfig c, @string s) {
    c.Forks = append(c.Forks, s);
    return len(c.Forks);
}

partial struct ClientConfig {
    /*embed*/ public ChainConfig ChainConfig;
    public slice<@string> Apis;
    public nint Threshold;
    public array<byte> Hash = new(4);
}

internal static nint Total⁔(/*this*/ ref ClientConfig c) { return c.ID + c.Threshold + len(c.Apis); }

} // end params_package
