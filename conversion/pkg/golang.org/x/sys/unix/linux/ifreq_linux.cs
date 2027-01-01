// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

using @unsafe = unsafe_package;

partial class unix_package {

partial struct Ifreq {
    internal array<int64> _ = new(0);
    internal ifreq raw;
}

public static (ж<Ifreq>, error) NewIfreq(@string name) {
    if (len(name) >= IFNAMSIZ) {
        return (default, EINVAL);
    }

    ref var ifr = ref heap(new ifreq(), out var Ꮡifr);
    copy(Ꮡifr.ᏑIfrn.ΔInlineSlice<byte>()[..], name);

    return (Ꮡ(new Ifreq(raw: ifr)), default);
}

internal static @string Name⁔(/*this*/ ж<Ifreq> Ꮡifr) {
    return ByteSliceToString(Ꮡifr.Ꮡraw.ᏑIfrn.ΔInlineSlice<byte>()[..]);
}

internal static (slice<byte>, error) Inet4Addr⁔(/*this*/ ж<Ifreq> Ꮡifr) {
    ref var raw = ref heap<RawSockaddrInet4>(~Ꮡ(Ꮡifr.Ꮡraw.ᏑIfru.ΔInlineSlice<byte>()[..(int)(SizeofSockaddrInet4)], 0).Reinterpret<byte, RawSockaddrInet4>(), out var Ꮡraw);
    if (raw.Family != AF_INET) {
        return (default, EINVAL);
    }

    return (Ꮡraw.ᏑAddr.ΔInlineSlice<byte>()[..], default);
}

internal static error SetInet4Addr⁔(/*this*/ ж<Ifreq> Ꮡifr, slice<byte> v) {
    if (len(v) != 4) {
        return EINVAL;
    }

    array<byte> addr = new(4);
    copy(addr[..], v);

    Ꮡifr.clear();
    (Ꮡ(Ꮡifr.Ꮡraw.ᏑIfru.ΔInlineSlice<byte>()[..(int)(SizeofSockaddrInet4)], 0).Reinterpret<byte, RawSockaddrInet4>()).Value = new RawSockaddrInet4(
        Family: AF_INET,
        Addr: addr.Clone()
    );

    return default;
}

internal static uint16 Uint16⁔(/*this*/ ж<Ifreq> Ꮡifr) {
    return ~Ꮡ(Ꮡifr.Ꮡraw.ᏑIfru.ΔInlineSlice<byte>()[..2], 0).Reinterpret<byte, uint16>();
}

internal static void SetUint16⁔(/*this*/ ж<Ifreq> Ꮡifr, uint16 v) {
    Ꮡifr.clear();
    (Ꮡ(Ꮡifr.Ꮡraw.ᏑIfru.ΔInlineSlice<byte>()[..2], 0).Reinterpret<byte, uint16>()).Value = v;
}

internal static uint32 Uint32⁔(/*this*/ ж<Ifreq> Ꮡifr) {
    return ~Ꮡ(Ꮡifr.Ꮡraw.ᏑIfru.ΔInlineSlice<byte>()[..4], 0).Reinterpret<byte, uint32>();
}

internal static void SetUint32⁔(/*this*/ ж<Ifreq> Ꮡifr, uint32 v) {
    Ꮡifr.clear();
    (Ꮡ(Ꮡifr.Ꮡraw.ᏑIfru.ΔInlineSlice<byte>()[..4], 0).Reinterpret<byte, uint32>()).Value = v;
}

internal static void clear⁔(/*this*/ ж<Ifreq> Ꮡifr) {
    clear(Ꮡifr.Ꮡraw.ᏑIfru.ΔInlineSlice<byte>()[..]);
}

partial struct ifreqData {
    internal array<byte> name = new(IFNAMSIZ);
    internal @unsafe.Pointer data;
    internal array<byte> _ = new((/* len(ifreq{}.Ifru) */ (nint)24) - (nint)SizeofPtr);
}

internal static ifreqData withData⁔(/*this*/ Ifreq ifr, @unsafe.Pointer p) {
    return new ifreqData(
        name: ifr.raw.Ifrn.ΔCopy(),
        data: p
    );
}

} // end unix_package
