namespace go.github.com.lib.pq.@internal;

using filepath = path.filepath_package;
using syscall = syscall_package;
using path;

partial class pqutil_package {

public static (@string, error) User() {
    slice<uint16> name = new slice<uint16>(128);
    ref var pwnameSz = ref heap(new uint32(), out var ᏑpwnameSz);

    pwnameSz = (uint32)len(name) - 1;
    var err = syscall.GetUserNameEx(syscall.NameSamCompatible, Ꮡ(name, 0), ᏑpwnameSz);
    if (err != nil) {
        return ("", err);
    }
    @string s = syscall.UTF16ToString(name);
    return (filepath.Base(s), default);
}

} // end pqutil_package
