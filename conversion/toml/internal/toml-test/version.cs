namespace go.github.com.BurntSushi.toml.@internal.toml_test;

partial class tomltest_package {

partial struct versionSpec {
    internal @string inherit;
    internal slice<@string> exclude;
}

[GoLazy] partial class lazyᴛversions { internal static map<@string, versionSpec> versions = new map<@string, versionSpec>{
    ["1.1.0"] = new versionSpec(
        exclude: [
            "valid/spec-1.0.0/*",
            "invalid/spec-1.0.0/*",
            "invalid/datetime/no-secs",
            "invalid/local-time/no-secs",
            "invalid/local-datetime/no-secs",
            "invalid/string/basic-byte-escapes",
            "invalid/inline-table/trailing-comma",
            "invalid/inline-table/linebreak-01",
            "invalid/inline-table/linebreak-02",
            "invalid/inline-table/linebreak-03",
            "invalid/inline-table/linebreak-04"
        ]
    ),

    ["1.0.0"] = new versionSpec(
        exclude: [
            "valid/spec-1.1.0/*",
            "invalid/spec-1.1.0/*",
            "valid/string/escape-esc",
            "valid/string/hex-escape", "invalid/string/bad-hex-esc",
            "valid/datetime/no-seconds",
            "valid/inline-table/newline",
            "valid/inline-table/newline-comment"
        ]
    )
}; }

} // end tomltest_package
