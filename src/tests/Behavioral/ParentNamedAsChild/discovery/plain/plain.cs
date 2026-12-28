namespace go.ParentNamedAsChild.discovery;

using memory = go.ParentNamedAsChild.discovery.cachedΔ.memory_package;
using go.ParentNamedAsChild.discovery.cachedΔ;

partial class plain_package {

public static @string Name() {
    var s = memory.New();
    s.Put("k", "plain");

    return s.Get("k") + new memory.Item(Key: "a", Value: "b").Get("a");
}

} // end plain_package
