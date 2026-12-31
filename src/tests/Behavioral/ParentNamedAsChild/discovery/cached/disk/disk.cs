namespace go.ParentNamedAsChild.discovery.cached;

using memory = go.ParentNamedAsChild.discovery.cached.memory_package;
using go.ParentNamedAsChild.discovery.cached;

partial class disk_package {

public static ж<memory.Store> Open() {
    var s = memory.New();
    s.Put("k", "disk");

    return s;
}

} // end disk_package
