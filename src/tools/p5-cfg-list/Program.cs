// Diagnostic: per system DLL, the named exports in executable sections that its CFG function table leaves out or marks suppressed.
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
unsafe {
foreach (string dll in args) {
    if (!NativeLibrary.TryLoad(dll, out nint h)) { Console.WriteLine($"{dll}: not loaded"); continue; }
    byte* m = (byte*)h; byte* nt = m + *(int*)(m + 0x3C); byte* opt = nt + 24;
    uint lc = *(uint*)(opt + 112 + 80), ex = *(uint*)(opt + 112), exSize = *(uint*)(opt + 116);
    byte* cfg = m + lc; ulong table = *(ulong*)(cfg + 0x80), count = *(ulong*)(cfg + 0x88); uint flags = *(uint*)(cfg + 0x90);
    if (lc == 0 || table == 0) { Console.WriteLine($"{dll}: no CFG table"); continue; }
    int stride = 4 + (int)(flags >> 28); var valid = new Dictionary<uint, byte>();
    for (ulong i = 0; i < count; i++) { byte* e = (byte*)table + i * (ulong)stride; valid[*(uint*)e] = stride > 4 ? e[4] : (byte)0; }
    byte* d = m + ex; uint names = *(uint*)(d + 24); uint* fn = (uint*)(m + *(uint*)(d + 28)); uint* nm = (uint*)(m + *(uint*)(d + 32)); ushort* or = (ushort*)(m + *(uint*)(d + 36));
    ushort sections = *(ushort*)(nt + 6); byte* sec = opt + *(ushort*)(nt + 20); var absent = new List<string>(); var suppressed = new List<string>(); int n = 0;
    for (uint i = 0; i < names; i++) {
        uint rva = fn[or[i]]; if (rva >= ex && rva < ex + exSize) continue; bool code = false;
        for (int s = 0; s < sections; s++) { byte* p = sec + s * 40; uint va = *(uint*)(p + 12); if (rva >= va && rva < va + *(uint*)(p + 8)) code = (*(uint*)(p + 36) & 0x20000000) != 0; }
        if (!code) continue; n++; string name = Marshal.PtrToStringAnsi((nint)(m + nm[i]));
        if (!valid.TryGetValue(rva, out byte f)) absent.Add(name); else if ((f & 1) != 0) suppressed.Add(name);
    }
    Console.WriteLine($"{dll}: {n} code exports; suppressed {suppressed.Count}: {string.Join(' ', suppressed)}; absent {absent.Count}: {string.Join(' ', absent)}");
}}
