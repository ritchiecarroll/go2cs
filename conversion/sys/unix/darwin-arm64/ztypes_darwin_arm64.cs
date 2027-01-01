namespace go.golang.org.x.sys;

using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class unix_package {

public static UntypedInt SizeofPtr => 0x8;
public static UntypedInt SizeofShort => 0x2;
public static UntypedInt SizeofInt => 0x4;
public static UntypedInt SizeofLong => 0x8;
public static UntypedInt SizeofLongLong => 0x8;

partial struct _C_short /*num:int16*/;

partial struct _C_int /*num:int32*/;

partial struct _C_long /*num:int64*/;

partial struct _C_long_long /*num:int64*/;

[global::go.golib.GoInlineLayout(Size = 16, Align = 8), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Timespec {
    [FieldOffset(0)] public int64 Sec;
    [FieldOffset(8)] public int64 Nsec;
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 8), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Timeval {
    [FieldOffset(0)] public int64 Sec;
    [FieldOffset(8)] public int32 Usec;
    [FieldOffset(12)] internal array4<byte> _;
}

partial struct Timeval32 {
    public int32 Sec;
    public int32 Usec;
}

[global::go.golib.GoInlineLayout(Size = 144, Align = 8), StructLayout(LayoutKind.Explicit, Size = 144)] partial struct Rusage {
    [FieldOffset(0)] public Timeval Utime;
    [FieldOffset(16)] public Timeval Stime;
    [FieldOffset(32)] public int64 Maxrss;
    [FieldOffset(40)] public int64 Ixrss;
    [FieldOffset(48)] public int64 Idrss;
    [FieldOffset(56)] public int64 Isrss;
    [FieldOffset(64)] public int64 Minflt;
    [FieldOffset(72)] public int64 Majflt;
    [FieldOffset(80)] public int64 Nswap;
    [FieldOffset(88)] public int64 Inblock;
    [FieldOffset(96)] public int64 Oublock;
    [FieldOffset(104)] public int64 Msgsnd;
    [FieldOffset(112)] public int64 Msgrcv;
    [FieldOffset(120)] public int64 Nsignals;
    [FieldOffset(128)] public int64 Nvcsw;
    [FieldOffset(136)] public int64 Nivcsw;
}

partial struct Rlimit {
    public uint64 Cur;
    public uint64 Max;
}

partial struct _Gid_t /*num:uint32*/;

[global::go.golib.GoInlineLayout(Size = 144, Align = 8), StructLayout(LayoutKind.Explicit, Size = 144)] partial struct Stat_t {
    [FieldOffset(0)] public int32 Dev;
    [FieldOffset(4)] public uint16 Mode;
    [FieldOffset(6)] public uint16 Nlink;
    [FieldOffset(8)] public uint64 Ino;
    [FieldOffset(16)] public uint32 Uid;
    [FieldOffset(20)] public uint32 Gid;
    [FieldOffset(24)] public int32 Rdev;
    [FieldOffset(32)] public Timespec Atim;
    [FieldOffset(48)] public Timespec Mtim;
    [FieldOffset(64)] public Timespec Ctim;
    [FieldOffset(80)] public Timespec Btim;
    [FieldOffset(96)] public int64 Size;
    [FieldOffset(104)] public int64 Blocks;
    [FieldOffset(112)] public int32 Blksize;
    [FieldOffset(116)] public uint32 Flags;
    [FieldOffset(120)] public uint32 Gen;
    [FieldOffset(124)] public int32 Lspare;
    [FieldOffset(128)] public array2<int64> Qspare;
}

[global::go.golib.GoInlineLayout(Size = 2168, Align = 8), StructLayout(LayoutKind.Explicit, Size = 2168)] partial struct Statfs_t {
    [FieldOffset(0)] public uint32 Bsize;
    [FieldOffset(4)] public int32 Iosize;
    [FieldOffset(8)] public uint64 Blocks;
    [FieldOffset(16)] public uint64 Bfree;
    [FieldOffset(24)] public uint64 Bavail;
    [FieldOffset(32)] public uint64 Files;
    [FieldOffset(40)] public uint64 Ffree;
    [FieldOffset(48)] public Fsid Fsid;
    [FieldOffset(56)] public uint32 Owner;
    [FieldOffset(60)] public uint32 Type;
    [FieldOffset(64)] public uint32 Flags;
    [FieldOffset(68)] public uint32 Fssubtype;
    [FieldOffset(72)] public array16<byte> Fstypename;
    [FieldOffset(88)] public array1024<byte> Mntonname;
    [FieldOffset(1112)] public array1024<byte> Mntfromname;
    [FieldOffset(2136)] public uint32 Flags_ext;
    [FieldOffset(2140)] public array7<uint32> Reserved;
}

partial struct Flock_t {
    public int64 Start;
    public int64 Len;
    public int32 Pid;
    public int16 Type;
    public int16 Whence;
}

partial struct Fstore_t {
    public uint32 Flags;
    public int32 Posmode;
    public int64 Offset;
    public int64 Length;
    public int64 Bytesalloc;
}

partial struct Radvisory_t {
    public int64 Offset;
    public int32 Count;
    internal array<byte> _ = new(4);
}

partial struct Fbootstraptransfer_t {
    public int64 Offset;
    public uint64 Length;
    public ж<byte> Buffer;
}

partial struct Log2phys_t {
    public uint32 Flags;
    internal array<byte> _ = new(16);
}

[global::go.golib.GoInlineLayout(Size = 8, Align = 4), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Fsid {
    [FieldOffset(0)] public array2<int32> Val;
}

[global::go.golib.GoInlineLayout(Size = 1048, Align = 8), StructLayout(LayoutKind.Explicit, Size = 1048)] partial struct Dirent {
    [FieldOffset(0)] public uint64 Ino;
    [FieldOffset(8)] public uint64 Seekoff;
    [FieldOffset(16)] public uint16 Reclen;
    [FieldOffset(18)] public uint16 Namlen;
    [FieldOffset(20)] public uint8 Type;
    [FieldOffset(21)] public array1024<int8> Name;
    [FieldOffset(1045)] internal array3<byte> _;
}

partial struct Attrlist {
    public uint16 Bitmapcount;
    public uint16 Reserved;
    public uint32 Commonattr;
    public uint32 Volattr;
    public uint32 Dirattr;
    public uint32 Fileattr;
    public uint32 Forkattr;
}

public static UntypedInt PathMax => 0x400;

[global::go.golib.GoInlineLayout(Size = 16, Align = 2), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct RawSockaddrInet4 {
    [FieldOffset(0)] public uint8 Len;
    [FieldOffset(1)] public uint8 Family;
    [FieldOffset(2)] public uint16 Port;
    [FieldOffset(4)] public array4<byte> Addr;
    [FieldOffset(8)] public array8<int8> Zero;
}

[global::go.golib.GoInlineLayout(Size = 28, Align = 4), StructLayout(LayoutKind.Explicit, Size = 28)] partial struct RawSockaddrInet6 {
    [FieldOffset(0)] public uint8 Len;
    [FieldOffset(1)] public uint8 Family;
    [FieldOffset(2)] public uint16 Port;
    [FieldOffset(4)] public uint32 Flowinfo;
    [FieldOffset(8)] public array16<byte> Addr;
    [FieldOffset(24)] public uint32 Scope_id;
}

[global::go.golib.GoInlineLayout(Size = 106, Align = 1), StructLayout(LayoutKind.Explicit, Size = 106)] partial struct RawSockaddrUnix {
    [FieldOffset(0)] public uint8 Len;
    [FieldOffset(1)] public uint8 Family;
    [FieldOffset(2)] public array104<int8> Path;
}

[global::go.golib.GoInlineLayout(Size = 20, Align = 2), StructLayout(LayoutKind.Explicit, Size = 20)] partial struct RawSockaddrDatalink {
    [FieldOffset(0)] public uint8 Len;
    [FieldOffset(1)] public uint8 Family;
    [FieldOffset(2)] public uint16 Index;
    [FieldOffset(4)] public uint8 Type;
    [FieldOffset(5)] public uint8 Nlen;
    [FieldOffset(6)] public uint8 Alen;
    [FieldOffset(7)] public uint8 Slen;
    [FieldOffset(8)] public array12<int8> Data;
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 1), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct RawSockaddr {
    [FieldOffset(0)] public uint8 Len;
    [FieldOffset(1)] public uint8 Family;
    [FieldOffset(2)] public array14<int8> Data;
}

[global::go.golib.GoInlineLayout(Size = 108, Align = 1), StructLayout(LayoutKind.Explicit, Size = 108)] partial struct RawSockaddrAny {
    [FieldOffset(0)] public RawSockaddr Addr;
    [FieldOffset(16)] public array92<int8> Pad;
}

[global::go.golib.GoInlineLayout(Size = 32, Align = 4), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct RawSockaddrCtl {
    [FieldOffset(0)] public uint8 Sc_len;
    [FieldOffset(1)] public uint8 Sc_family;
    [FieldOffset(2)] public uint16 Ss_sysaddr;
    [FieldOffset(4)] public uint32 Sc_id;
    [FieldOffset(8)] public uint32 Sc_unit;
    [FieldOffset(12)] public array5<uint32> Sc_reserved;
}

partial struct RawSockaddrVM {
    public uint8 Len;
    public uint8 Family;
    public uint16 Reserved1;
    public uint32 Port;
    public uint32 Cid;
}

partial struct XVSockPCB {
    public uint32 Xv_len;
    public uint64 Xv_vsockpp;
    public uint32 Xvp_local_cid;
    public uint32 Xvp_local_port;
    public uint32 Xvp_remote_cid;
    public uint32 Xvp_remote_port;
    public uint32 Xvp_rxcnt;
    public uint32 Xvp_txcnt;
    public uint32 Xvp_peer_rxhiwat;
    public uint32 Xvp_peer_rxcnt;
    public int32 Xvp_last_pid;
    public uint64 Xvp_gencnt;
    public XSocket Xv_socket;
    internal array<byte> _ = new(4);
}

partial struct XSocket {
    public uint32 Xso_len;
    public uint32 Xso_so;
    public int16 So_type;
    public int16 So_options;
    public int16 So_linger;
    public int16 So_state;
    public uint32 So_pcb;
    public int32 Xso_protocol;
    public int32 Xso_family;
    public int16 So_qlen;
    public int16 So_incqlen;
    public int16 So_qlimit;
    public int16 So_timeo;
    public uint16 So_error;
    public int32 So_pgid;
    public uint32 So_oobmark;
    public XSockbuf So_rcv;
    public XSockbuf So_snd;
    public uint32 So_uid;
}

partial struct XSocket64 {
    public uint32 Xso_len;
    internal array<byte> _ = new(8);
    public int16 So_type;
    public int16 So_options;
    public int16 So_linger;
    public int16 So_state;
    internal array<byte> __ = new(8);
    public int32 Xso_protocol;
    public int32 Xso_family;
    public int16 So_qlen;
    public int16 So_incqlen;
    public int16 So_qlimit;
    public int16 So_timeo;
    public uint16 So_error;
    public int32 So_pgid;
    public uint32 So_oobmark;
    public XSockbuf So_rcv;
    public XSockbuf So_snd;
    public uint32 So_uid;
}

partial struct XSockbuf {
    public uint32 Cc;
    public uint32 Hiwat;
    public uint32 Mbcnt;
    public uint32 Mbmax;
    public int32 Lowat;
    public int16 Flags;
    public int16 Timeo;
}

partial struct XVSockPgen {
    public uint32 Len;
    public uint64 Count;
    public uint64 Gen;
    public uint64 Sogen;
}

public partial struct _Socklen /*num:uint32*/;

partial struct SaeAssocID /*num:uint32*/;

partial struct SaeConnID /*num:uint32*/;

partial struct SaEndpoints {
    public uint32 Srcif;
    public ж<RawSockaddr> Srcaddr;
    public uint32 Srcaddrlen;
    public ж<RawSockaddr> Dstaddr;
    public uint32 Dstaddrlen;
    internal array<byte> _ = new(4);
}

[global::go.golib.GoInlineLayout(Size = 76, Align = 4), StructLayout(LayoutKind.Explicit, Size = 76)] partial struct Xucred {
    [FieldOffset(0)] public uint32 Version;
    [FieldOffset(4)] public uint32 Uid;
    [FieldOffset(8)] public int16 Ngroups;
    [FieldOffset(12)] public array16<uint32> Groups;
}

partial struct Linger {
    public int32 Onoff;
    public int32 ΔLinger;
}

partial struct Iovec {
    public ж<byte> Base;
    public uint64 Len;
}

[global::go.golib.GoInlineLayout(Size = 8, Align = 1), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct IPMreq {
    [FieldOffset(0)] public array4<byte> Multiaddr;
    [FieldOffset(4)] public array4<byte> Interface;
}

[global::go.golib.GoInlineLayout(Size = 12, Align = 4), StructLayout(LayoutKind.Explicit, Size = 12)] partial struct IPMreqn {
    [FieldOffset(0)] public array4<byte> Multiaddr;
    [FieldOffset(4)] public array4<byte> Address;
    [FieldOffset(8)] public int32 Ifindex;
}

[global::go.golib.GoInlineLayout(Size = 20, Align = 4), StructLayout(LayoutKind.Explicit, Size = 20)] partial struct IPv6Mreq {
    [FieldOffset(0)] public array16<byte> Multiaddr;
    [FieldOffset(16)] public uint32 Interface;
}

partial struct Msghdr {
    public ж<byte> Name;
    public uint32 Namelen;
    public ж<Iovec> Iov;
    public int32 Iovlen;
    public ж<byte> Control;
    public uint32 Controllen;
    public int32 Flags;
}

partial struct Cmsghdr {
    public uint32 Len;
    public int32 Level;
    public int32 Type;
}

partial struct Inet4Pktinfo {
    public uint32 Ifindex;
    public array<byte> Spec_dst = new(4);
    public array<byte> Addr = new(4);
}

partial struct Inet6Pktinfo {
    public array<byte> Addr = new(16);
    public uint32 Ifindex;
}

[global::go.golib.GoInlineLayout(Size = 32, Align = 4), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct IPv6MTUInfo {
    [FieldOffset(0)] public RawSockaddrInet6 Addr;
    [FieldOffset(28)] public uint32 Mtu;
}

[global::go.golib.GoInlineLayout(Size = 32, Align = 4), StructLayout(LayoutKind.Explicit, Size = 32)] partial struct ICMPv6Filter {
    [FieldOffset(0)] public array8<uint32> Filt;
}

partial struct TCPConnectionInfo {
    public uint8 State;
    public uint8 Snd_wscale;
    public uint8 Rcv_wscale;
    internal uint8 _;
    public uint32 Options;
    public uint32 Flags;
    public uint32 Rto;
    public uint32 Maxseg;
    public uint32 Snd_ssthresh;
    public uint32 Snd_cwnd;
    public uint32 Snd_wnd;
    public uint32 Snd_sbbytes;
    public uint32 Rcv_wnd;
    public uint32 Rttcur;
    public uint32 Srtt;
    public uint32 Rttvar;
    public uint64 Txpackets;
    public uint64 Txbytes;
    public uint64 Txretransmitbytes;
    public uint64 Rxpackets;
    public uint64 Rxbytes;
    public uint64 Rxoutoforderbytes;
    public uint64 Txretransmitpackets;
}

public static UntypedInt SizeofSockaddrInet4 => 0x10;
public static UntypedInt SizeofSockaddrInet6 => 0x1c;
public static UntypedInt SizeofSockaddrAny => 0x6c;
public static UntypedInt SizeofSockaddrUnix => 0x6a;
public static UntypedInt SizeofSockaddrDatalink => 0x14;
public static UntypedInt SizeofSockaddrCtl => 0x20;
public static UntypedInt SizeofSockaddrVM => 0xc;
public static UntypedInt SizeofXvsockpcb => 0xa8;
public static UntypedInt SizeofXSocket => 0x64;
public static UntypedInt SizeofXSockbuf => 0x18;
public static UntypedInt SizeofXVSockPgen => 0x20;
public static UntypedInt SizeofXucred => 0x4c;
public static UntypedInt SizeofLinger => 0x8;
public static UntypedInt SizeofIovec => 0x10;
public static UntypedInt SizeofIPMreq => 0x8;
public static UntypedInt SizeofIPMreqn => 0xc;
public static UntypedInt SizeofIPv6Mreq => 0x14;
public static UntypedInt SizeofMsghdr => 0x30;
public static UntypedInt SizeofCmsghdr => 0xc;
public static UntypedInt SizeofInet4Pktinfo => 0xc;
public static UntypedInt SizeofInet6Pktinfo => 0x14;
public static UntypedInt SizeofIPv6MTUInfo => 0x20;
public static UntypedInt SizeofICMPv6Filter => 0x20;
public static UntypedInt SizeofTCPConnectionInfo => 0x70;

public static UntypedInt PTRACE_TRACEME => 0x0;
public static UntypedInt PTRACE_CONT => 0x7;
public static UntypedInt PTRACE_KILL => 0x8;

partial struct Kevent_t {
    public uint64 Ident;
    public int16 Filter;
    public uint16 Flags;
    public uint32 Fflags;
    public int64 Data;
    public ж<byte> Udata;
}

[global::go.golib.GoInlineLayout(Size = 128, Align = 4), StructLayout(LayoutKind.Explicit, Size = 128)] partial struct FdSet {
    [FieldOffset(0)] public array32<int32> Bits;
}

public static UntypedInt SizeofIfMsghdr => 0x70;
public static UntypedInt SizeofIfMsghdr2 => 0xa0;
public static UntypedInt SizeofIfData => 0x60;
public static UntypedInt SizeofIfData64 => 0x80;
public static UntypedInt SizeofIfaMsghdr => 0x14;
public static UntypedInt SizeofIfmaMsghdr => 0x10;
public static UntypedInt SizeofIfmaMsghdr2 => 0x14;
public static UntypedInt SizeofRtMsghdr => 0x5c;
public static UntypedInt SizeofRtMsghdr2 => 0x5c;
public static UntypedInt SizeofRtMetrics => 0x38;

partial struct IfMsghdr {
    public uint16 Msglen;
    public uint8 Version;
    public uint8 Type;
    public int32 Addrs;
    public int32 Flags;
    public uint16 Index;
    public IfData Data;
}

partial struct IfMsghdr2 {
    public uint16 Msglen;
    public uint8 Version;
    public uint8 Type;
    public int32 Addrs;
    public int32 Flags;
    public uint16 Index;
    public int32 Snd_len;
    public int32 Snd_maxlen;
    public int32 Snd_drops;
    public int32 Timer;
    public IfData64 Data;
}

partial struct IfData {
    public uint8 Type;
    public uint8 Typelen;
    public uint8 Physical;
    public uint8 Addrlen;
    public uint8 Hdrlen;
    public uint8 Recvquota;
    public uint8 Xmitquota;
    public uint8 Unused1;
    public uint32 Mtu;
    public uint32 Metric;
    public uint32 Baudrate;
    public uint32 Ipackets;
    public uint32 Ierrors;
    public uint32 Opackets;
    public uint32 Oerrors;
    public uint32 Collisions;
    public uint32 Ibytes;
    public uint32 Obytes;
    public uint32 Imcasts;
    public uint32 Omcasts;
    public uint32 Iqdrops;
    public uint32 Noproto;
    public uint32 Recvtiming;
    public uint32 Xmittiming;
    public Timeval32 Lastchange;
    public uint32 Unused2;
    public uint32 Hwassist;
    public uint32 Reserved1;
    public uint32 Reserved2;
}

partial struct IfData64 {
    public uint8 Type;
    public uint8 Typelen;
    public uint8 Physical;
    public uint8 Addrlen;
    public uint8 Hdrlen;
    public uint8 Recvquota;
    public uint8 Xmitquota;
    public uint8 Unused1;
    public uint32 Mtu;
    public uint32 Metric;
    public uint64 Baudrate;
    public uint64 Ipackets;
    public uint64 Ierrors;
    public uint64 Opackets;
    public uint64 Oerrors;
    public uint64 Collisions;
    public uint64 Ibytes;
    public uint64 Obytes;
    public uint64 Imcasts;
    public uint64 Omcasts;
    public uint64 Iqdrops;
    public uint64 Noproto;
    public uint32 Recvtiming;
    public uint32 Xmittiming;
    public Timeval32 Lastchange;
}

partial struct IfaMsghdr {
    public uint16 Msglen;
    public uint8 Version;
    public uint8 Type;
    public int32 Addrs;
    public int32 Flags;
    public uint16 Index;
    public int32 Metric;
}

partial struct IfmaMsghdr {
    public uint16 Msglen;
    public uint8 Version;
    public uint8 Type;
    public int32 Addrs;
    public int32 Flags;
    public uint16 Index;
    internal array<byte> _ = new(2);
}

partial struct IfmaMsghdr2 {
    public uint16 Msglen;
    public uint8 Version;
    public uint8 Type;
    public int32 Addrs;
    public int32 Flags;
    public uint16 Index;
    public int32 Refcount;
}

partial struct RtMsghdr {
    public uint16 Msglen;
    public uint8 Version;
    public uint8 Type;
    public uint16 Index;
    public int32 Flags;
    public int32 Addrs;
    public int32 Pid;
    public int32 Seq;
    public int32 Errno;
    public int32 Use;
    public uint32 Inits;
    public RtMetrics Rmx;
}

partial struct RtMsghdr2 {
    public uint16 Msglen;
    public uint8 Version;
    public uint8 Type;
    public uint16 Index;
    public int32 Flags;
    public int32 Addrs;
    public int32 Refcnt;
    public int32 Parentflags;
    public int32 Reserved;
    public int32 Use;
    public uint32 Inits;
    public RtMetrics Rmx;
}

partial struct RtMetrics {
    public uint32 Locks;
    public uint32 Mtu;
    public uint32 Hopcount;
    public int32 Expire;
    public uint32 Recvpipe;
    public uint32 Sendpipe;
    public uint32 Ssthresh;
    public uint32 Rtt;
    public uint32 Rttvar;
    public uint32 Pksent;
    public uint32 State;
    public array<uint32> Filler = new(3);
}

public static UntypedInt SizeofBpfVersion => 0x4;
public static UntypedInt SizeofBpfStat => 0x8;
public static UntypedInt SizeofBpfProgram => 0x10;
public static UntypedInt SizeofBpfInsn => 0x8;
public static UntypedInt SizeofBpfHdr => 0x14;

partial struct BpfVersion {
    public uint16 Major;
    public uint16 Minor;
}

partial struct BpfStat {
    public uint32 Recv;
    public uint32 Drop;
}

partial struct BpfProgram {
    public uint32 Len;
    public ж<BpfInsn> Insns;
}

partial struct BpfInsn {
    public uint16 Code;
    public uint8 Jt;
    public uint8 Jf;
    public uint32 K;
}

partial struct BpfHdr {
    public Timeval32 Tstamp;
    public uint32 Caplen;
    public uint32 Datalen;
    public uint16 Hdrlen;
    internal array<byte> _ = new(2);
}

[global::go.golib.GoInlineLayout(Size = 72, Align = 8), StructLayout(LayoutKind.Explicit, Size = 72)] partial struct Termios {
    [FieldOffset(0)] public uint64 Iflag;
    [FieldOffset(8)] public uint64 Oflag;
    [FieldOffset(16)] public uint64 Cflag;
    [FieldOffset(24)] public uint64 Lflag;
    [FieldOffset(32)] public array20<uint8> Cc;
    [FieldOffset(56)] public uint64 Ispeed;
    [FieldOffset(64)] public uint64 Ospeed;
}

partial struct Winsize {
    public uint16 Row;
    public uint16 Col;
    public uint16 Xpixel;
    public uint16 Ypixel;
}

public static UntypedInt AT_FDCWD => /* -0x2 */ -2;
public static UntypedInt AT_REMOVEDIR => 0x80;
public static UntypedInt AT_SYMLINK_FOLLOW => 0x40;
public static UntypedInt AT_SYMLINK_NOFOLLOW => 0x20;
public static UntypedInt AT_EACCESS => 0x10;

partial struct PollFd {
    public int32 Fd;
    public int16 Events;
    public int16 Revents;
}

public static UntypedInt POLLERR => 0x8;
public static UntypedInt POLLHUP => 0x10;
public static UntypedInt POLLIN => 0x1;
public static UntypedInt POLLNVAL => 0x20;
public static UntypedInt POLLOUT => 0x4;
public static UntypedInt POLLPRI => 0x2;
public static UntypedInt POLLRDBAND => 0x80;
public static UntypedInt POLLRDNORM => 0x40;
public static UntypedInt POLLWRBAND => 0x100;
public static UntypedInt POLLWRNORM => 0x4;

partial struct Utsname {
    public array<byte> Sysname = new(256);
    public array<byte> Nodename = new(256);
    public array<byte> Release = new(256);
    public array<byte> Version = new(256);
    public array<byte> Machine = new(256);
}

public static UntypedInt SizeofClockinfo => 0x14;

partial struct Clockinfo {
    public int32 Hz;
    public int32 Tick;
    public int32 Tickadj;
    public int32 Stathz;
    public int32 Profhz;
}

[global::go.golib.GoInlineLayout(Size = 100, Align = 4), StructLayout(LayoutKind.Explicit, Size = 100)] partial struct CtlInfo {
    [FieldOffset(0)] public uint32 Id;
    [FieldOffset(4)] public array96<byte> Name;
}

public static UntypedInt SizeofKinfoProc => 0x288;

partial struct Eproc {
    public uintptr Paddr;
    public uintptr Sess;
    public Pcred Pcred;
    public Ucred Ucred;
    public Vmspace Vm;
    public int32 Ppid;
    public int32 Pgid;
    public int16 Jobc;
    public int32 Tdev;
    public int32 Tpgid;
    public uintptr Tsess;
    public array<byte> Wmesg = new(8);
    public int32 Xsize;
    public int16 Xrssize;
    public int16 Xccount;
    public int16 Xswrss;
    public int32 Flag;
    public array<byte> Login = new(12);
    public array<int32> Spare = new(4);
    internal array<byte> _ = new(4);
}

partial struct ExternProc {
    public Timeval P_starttime;
    public ж<Vmspace> P_vmspace;
    public uintptr P_sigacts;
    public int32 P_flag;
    public int8 P_stat;
    public int32 P_pid;
    public int32 P_oppid;
    public int32 P_dupfd;
    public ж<int8> User_stack;
    public ж<byte> Exit_thread;
    public int32 P_debugger;
    public int32 Sigwait;
    public uint32 P_estcpu;
    public int32 P_cpticks;
    public uint32 P_pctcpu;
    public ж<byte> P_wchan;
    public ж<int8> P_wmesg;
    public uint32 P_swtime;
    public uint32 P_slptime;
    public Itimerval P_realtimer;
    public Timeval P_rtime;
    public uint64 P_uticks;
    public uint64 P_sticks;
    public uint64 P_iticks;
    public int32 P_traceflag;
    public uintptr P_tracep;
    public int32 P_siglist;
    public uintptr P_textvp;
    public int32 P_holdcnt;
    public uint32 P_sigmask;
    public uint32 P_sigignore;
    public uint32 P_sigcatch;
    public uint8 P_priority;
    public uint8 P_usrpri;
    public int8 P_nice;
    public array<byte> P_comm = new(17);
    public uintptr P_pgrp;
    public uintptr P_addr;
    public uint16 P_xstat;
    public uint16 P_acflag;
    public ж<Rusage> P_ru;
}

partial struct Itimerval {
    public Timeval Interval;
    public Timeval Value;
}

partial struct KinfoProc {
    public ExternProc Proc;
    public Eproc Eproc;
}

partial struct Vmspace {
    public int32 Dummy;
    public ж<int8> Dummy2;
    public array<int32> Dummy3 = new(5);
    public array<ж<int8>> Dummy4 = new(3);
}

partial struct Pcred {
    public array<int8> Pc_lock = new(72);
    public uintptr Pc_ucred;
    public uint32 P_ruid;
    public uint32 P_svuid;
    public uint32 P_rgid;
    public uint32 P_svgid;
    public int32 P_refcnt;
    internal array<byte> _ = new(4);
}

partial struct Ucred {
    public int32 Ref;
    public uint32 Uid;
    public int16 Ngroups;
    public array<uint32> Groups = new(16);
}

[global::go.golib.GoInlineLayout(Size = 24, Align = 4), StructLayout(LayoutKind.Explicit, Size = 24)] partial struct SysvIpcPerm {
    [FieldOffset(0)] public uint32 Uid;
    [FieldOffset(4)] public uint32 Gid;
    [FieldOffset(8)] public uint32 Cuid;
    [FieldOffset(12)] public uint32 Cgid;
    [FieldOffset(16)] public uint16 Mode;
    [FieldOffset(18)] internal uint16 _;
    [FieldOffset(20)] internal int32 __;
}
[global::go.golib.GoInlineLayout(Size = 80, Align = 8), StructLayout(LayoutKind.Explicit, Size = 80)] partial struct SysvShmDesc {
    [FieldOffset(0)] public SysvIpcPerm Perm;
    [FieldOffset(24)] public uint64 Segsz;
    [FieldOffset(32)] public int32 Lpid;
    [FieldOffset(36)] public int32 Cpid;
    [FieldOffset(40)] public uint16 Nattch;
    [FieldOffset(42)] internal array34<byte> _;
}

public static UntypedInt IPC_CREAT => 0x200;
public static UntypedInt IPC_EXCL => 0x400;
public static UntypedInt IPC_NOWAIT => 0x800;
public static UntypedInt IPC_PRIVATE => 0x0;

public static UntypedInt IPC_RMID => 0x0;
public static UntypedInt IPC_SET => 0x1;
public static UntypedInt IPC_STAT => 0x2;

public static UntypedInt SHM_RDONLY => 0x1000;
public static UntypedInt SHM_RND => 0x2000;

} // end unix_package
