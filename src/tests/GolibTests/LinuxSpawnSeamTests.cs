using System;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using syscall = go.syscall_package;
using errors = go.errors_package;

namespace GolibTests;

[TestClass]
public class LinuxSpawnSeamTests
{
    // The exec-wall implementation's two measured gates (design §5.1 and OQ-2, ratified
    // 2026-08-22). Both drive the CONVERTED surface — syscall.StartProcess/Wait4 — because the
    // seam under test is the posix_spawn hand-own behind forkExec, not a P/Invoke in isolation.
    // Linux-only by construction (the seam is the linux flavor); on Windows both report
    // Inconclusive rather than vacuous green.

    // §5.1: glibc reports child-setup and exec failures SYNCHRONOUSLY from posix_spawn — the
    // property that lets the hand-own delete Go's status-pipe protocol. A missing binary must
    // fail HERE, as ENOENT from Start, never as a child that exits 127.
    [TestMethod]
    public void SpawnFailureIsSynchronous()
    {
        if (!RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
        {
            Assert.Inconclusive("the posix_spawn seam is the linux flavor");
            return;
        }

        var attr = new go.syscall_package.ProcAttr
        {
            Files = new slice<uintptr>(new uintptr[] { 0, 1, 2 }),
        };

        var (pid, _, err) = syscall.StartProcess(
            "/nonexistent-go2cs-spawn-gate"u8,
            new slice<@string>(new @string[] { "/nonexistent-go2cs-spawn-gate"u8 }),
            new StandardBox<go.syscall_package.ProcAttr>(attr));

        Assert.AreEqual((nint)0, pid, "a failed spawn must not report a pid");
        Assert.IsNotNull(err, "spawning a missing binary must fail synchronously");

        // The corpus's own errno-comparison idiom: the error interface carries a boxed Errno, and
        // AreEqual is what converted Go uses for `err == ENOENT`. Asserting the VALUE (not a
        // rendered message) is both stronger and rendering-independent.
        Assert.IsTrue(AreEqual(err, syscall.ENOENT),
            $"expected ENOENT from the spawn call itself, got: {err}");
    }

    // OQ-2: the CLR installs its own SIGCHLD handling for System.Diagnostics.Process; the gate
    // proves its reaper is pid-targeted and does NOT steal children this seam spawns. The child
    // exits UNOBSERVED (well before the wait), GC pressure runs meanwhile, and a delayed Wait4
    // must still return the pid with its exit status — ECHILD here would mean the runtime reaped
    // our child out from under Go's wait protocol, the failure mode the design refuses to assume
    // away (the Mono precedent).
    [TestMethod]
    public void UnobservedChildSurvivesUntilWait()
    {
        if (!RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
        {
            Assert.Inconclusive("the posix_spawn seam is the linux flavor");
            return;
        }

        var attr = new go.syscall_package.ProcAttr
        {
            Files = new slice<uintptr>(new uintptr[] { 0, 1, 2 }),
        };

        var (pid, _, err) = syscall.StartProcess(
            "/bin/true"u8,
            new slice<@string>(new @string[] { "/bin/true"u8 }),
            new StandardBox<go.syscall_package.ProcAttr>(attr));

        Assert.IsNull(err, $"spawning /bin/true failed: {err}");
        Assert.IsTrue(pid > 0, "no pid from a successful spawn");

        // Let the child exit unobserved while the GC churns — the window where a wrong reaper
        // would consume the zombie.
        for (int i = 0; i < 8; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, blocking: true);
            System.Threading.Thread.Sleep(200);
        }

        ref var status = ref heap(new go.syscall_package.WaitStatus(), out var Ꮡstatus);
        var (waited, werr) = syscall.Wait4(pid, Ꮡstatus, 0, nil);

        Assert.IsNull(werr, $"Wait4 failed — ECHILD here means the runtime's reaper stole the child: {werr}");
        Assert.AreEqual(pid, waited, "Wait4 returned a different pid");
        Assert.IsTrue(status.Exited(), "child status did not decode as exited");
        Assert.AreEqual((nint)0, status.ExitStatus(), "/bin/true must exit 0");
    }

    // A CHILD THE HOST MOVES KEEPS A PWD NAMING WHERE IT STARTS (seat #8 (b); cfile's TestIssue59563).
    // os/exec sets PWD to cmd.Dir, and the test host's childDirectoryComposer moves a toolchain child that
    // starts in the staged ancestry to the real GOROOT directory. Where the staged directory is a link to
    // that same directory, the old PWD still named the child's cwd by the staged spelling, so the child's
    // os.Getwd answered it and cmd/go read the staged go.mod as a module named std. The child here is
    // printenv, which reports PWD verbatim; a shell would recompute it and hide both halves.
    [TestMethod]
    public void AMovedChildsPwdNamesTheDirectoryItStartsIn()
    {
        if (!RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
        {
            Assert.Inconclusive("the posix_spawn seam is the linux flavor");
            return;
        }

        const string printenv = "/usr/bin/printenv";
        string root = System.IO.Path.Combine(System.IO.Path.GetTempPath(), "c1-spawn-pwd-" + Guid.NewGuid().ToString("N"));
        string real = System.IO.Path.Combine(root, "real");
        string link = System.IO.Path.Combine(root, "link");
        string other = System.IO.Path.Combine(root, "other");
        System.Reflection.FieldInfo seam = typeof(go.syscall_package).GetField("childDirectoryComposer",
            System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.Static)!;

        try
        {
            System.IO.Directory.CreateDirectory(real);
            System.IO.Directory.CreateDirectory(other);
            System.IO.Directory.CreateSymbolicLink(link, real);

            // The host's composer reduced to this case: printenv started in the link starts in the real directory.
            seam.SetValue(null, (Func<string, string, string?>)((executable, directory) =>
                executable == printenv && directory == link ? real : null));

            Assert.AreEqual(real, ChildPwd(printenv, root, link, link),
                "a moved child's PWD named its directory by the link's spelling; it must name the directory it starts in");
            Assert.AreEqual(other, ChildPwd(printenv, root, link, other),
                "a PWD naming another directory is the caller's own and must pass through unchanged");
        }
        finally
        {
            seam.SetValue(null, null);

            try
            {
                System.IO.Directory.Delete(root, recursive: true);
            }
            catch (System.IO.IOException)
            {
            }
        }
    }

    // A FIELD posix_spawn HAS NO ACTION FOR IS CARRIED OUT, NOT REFUSED. Cloneflags was one of the fields
    // the seam answered with ENOTSUP; now the child is made as Go makes it (exec_child_linux_impl.cs). The
    // child here reads the name of its own user namespace, which differs from the parent's only if the flag
    // reached the kernel. A machine may forbid user namespaces: then the kernel's own errno must come back.
    // The other fields are measured against Go by the behavioral test ChildProcessAttributes.
    [TestMethod]
    public void ACloneFlagReachesTheKernel()
    {
        if (!RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
        {
            Assert.Inconclusive("Cloneflags is a field of Linux");
            return;
        }

        const string own = "/proc/self/ns/user";
        var fds = new slice<nint>(new nint[2]);
        error perr = syscall.Pipe2(fds, (nint)syscall.O_CLOEXEC);
        Assert.IsNull(perr, $"pipe: {perr}");
        bool writeEndOpen = true;

        try
        {
            var sys = new go.syscall_package.SysProcAttr
            {
                Cloneflags = (uintptr)go.syscall_package.CLONE_NEWUSER,
            };

            var attr = new go.syscall_package.ProcAttr
            {
                Files = new slice<uintptr>(new uintptr[] { 0, (uintptr)fds[1], 2 }),
                Sys = new StandardBox<go.syscall_package.SysProcAttr>(sys),
            };

            var (pid, _, err) = syscall.StartProcess(
                "/usr/bin/readlink"u8,
                new slice<@string>(new @string[] { "readlink"u8, own }),
                new StandardBox<go.syscall_package.ProcAttr>(attr));

            if (err != null)
            {
                Assert.AreEqual((nint)0, pid, "a start that failed must not report a pid");
                Assert.IsFalse(errors.Is(err, errors.ErrUnsupported), $"Cloneflags must not be refused as unsupported; got: {err.Error()}");
                Assert.Inconclusive($"this machine allows no user namespace: {err.Error()}");
                return;
            }

            syscall.Close(fds[1]);
            writeEndOpen = false;

            var buffer = new slice<byte>(new byte[256]);
            var (n, rerr) = syscall.Read(fds[0], buffer);
            Assert.IsNull(rerr, $"read: {rerr}");

            ref var status = ref heap(new go.syscall_package.WaitStatus(), out var Ꮡstatus);
            var (waited, werr) = syscall.Wait4(pid, Ꮡstatus, 0, nil);
            Assert.IsNull(werr, $"Wait4 failed: {werr}");
            Assert.AreEqual(pid, waited, "Wait4 returned a different pid");
            Assert.AreEqual((nint)0, status.ExitStatus(), "readlink must exit 0");

            string childs = System.Text.Encoding.UTF8.GetString(buffer.ToArray(), 0, (int)n).Trim();
            string parents = new System.IO.FileInfo(own).LinkTarget!;
            StringAssert.StartsWith(childs, "user:[", "the child did not name its user namespace");
            Assert.AreNotEqual(parents, childs, "the child is in the parent's user namespace: the flag was dropped");
        }
        finally
        {
            syscall.Close(fds[0]);

            if (writeEndOpen)
                syscall.Close(fds[1]);
        }
    }

    // ---- SysProcAttr.Foreground through the seam (Q15 half 2, 2026-09-04) ----
    // Go's child performs setpgid + ioctl(Ctty, TIOCSPGRP) between fork and exec with every signal
    // blocked; posix_spawn has no such action, so the seam maps it to SETPGROUP plus a parent-side
    // TIOCSPGRP after the spawn returns, SIGTTOU blocked on the calling thread (DESIGN-linux-exec.md
    // section 3.3 as ruled). Two arms: the ioctl is REACHED with the caller's Ctty -- a pipe answers
    // ENOTTY from the ioctl, where the old wall answered ENOTSUP before any spawn -- and, where this
    // process has a controlling terminal, the transfer itself: the child's group is its own pid and
    // the terminal's foreground group. The second arm is measured under a pty (util-linux `script`,
    // which makes the child a session leader with a controlling terminal); without one it is
    // Inconclusive BY NAME, never green by vacuity. Both were skip/skip on every fleet sweep because
    // the detached driver has no terminal -- Go skips them too -- which is why the divergence was
    // invisible until a run under a pty (Go: pass/pass; converted: fail / infrastructure-error).

    [DllImport("libc", SetLastError = true)]
    private static extern int ioctl(int fd, ulong request, ref int arg);

    [DllImport("libc")] private static extern int sigemptyset(IntPtr set);
    [DllImport("libc")] private static extern int sigaddset(IntPtr set, int signum);
    [DllImport("libc")] private static extern int pthread_sigmask(int how, IntPtr set, IntPtr oldset);

    private const ulong TIOCGPGRP = 0x540f;
    private const ulong TIOCSPGRP = 0x5410;

    private static int Tcgetpgrp(int fd)
    {
        int pgrp = 0;
        return ioctl(fd, TIOCGPGRP, ref pgrp) == 0 ? pgrp : -1;
    }

    // tcsetpgrp from a process that may no longer be the foreground group: SIGTTOU blocked on this
    // thread for the call, as Go's TestForeground ignores it for the restore.
    private static void TcsetpgrpBlockingTtou(int fd, int pgrp)
    {
        IntPtr set = Marshal.AllocHGlobal(128), old = Marshal.AllocHGlobal(128);
        try
        {
            sigemptyset(set);
            sigaddset(set, 22 /* SIGTTOU */);
            pthread_sigmask(0 /* SIG_BLOCK */, set, old);
            int arg = pgrp;
            ioctl(fd, TIOCSPGRP, ref arg);
            pthread_sigmask(2 /* SIG_SETMASK */, old, IntPtr.Zero);
        }
        finally
        {
            Marshal.FreeHGlobal(set);
            Marshal.FreeHGlobal(old);
        }
    }

    [TestMethod]
    public void ForegroundReachesTheTerminalIoctl()
    {
        if (!RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
        {
            Assert.Inconclusive("the posix_spawn seam is the linux flavor");
            return;
        }

        // A pipe is not a terminal: TIOCSPGRP on it is ENOTTY, and only a seam that reached the
        // ioctl can answer that -- the old wall refused Foreground as ENOTSUP before any spawn.
        // O_CLOEXEC on every descriptor the guard opens: raw syscall.Pipe is Pipe2(p, 0) in Go too, and a
        // child that inherits the write end of its own stdin pipe never sees EOF (measured: the first
        // form of the terminal arm hung in Wait4 behind a `cat` holding both pipe ends and /dev/tty).
        var fds = new slice<nint>(new nint[2]);
        error perr = syscall.Pipe2(fds, (nint)syscall.O_CLOEXEC);
        Assert.IsNull(perr, $"pipe: {perr}");

        try
        {
            var sys = new go.syscall_package.SysProcAttr { Foreground = true, Ctty = fds[0] };
            var attr = new go.syscall_package.ProcAttr
            {
                Files = new slice<uintptr>(new uintptr[] { 0, 1, 2 }),
                Sys = new StandardBox<go.syscall_package.SysProcAttr>(sys),
            };

            var (pid, _, err) = syscall.StartProcess(
                "/bin/true"u8,
                new slice<@string>(new @string[] { "/bin/true"u8 }),
                new StandardBox<go.syscall_package.ProcAttr>(attr));

            Assert.AreEqual((nint)0, pid, "a spawn whose foreground transfer failed must not report a pid -- the seam reaps the child it had already spawned");
            Assert.IsNotNull(err, "TIOCSPGRP on a pipe must fail");
            Assert.IsTrue(errors.Is(err, syscall.ENOTTY),
                $"the seam must reach TIOCSPGRP on the given Ctty and surface ITS errno (ENOTTY for a pipe); got: {err.Error()}");
            Assert.IsFalse(errors.Is(err, errors.ErrUnsupported), "Foreground must no longer be refused as unsupported");
        }
        finally
        {
            syscall.Close(fds[0]);
            syscall.Close(fds[1]);
        }
    }

    [TestMethod]
    public void ForegroundPlacesTheChildsGroupInTheTerminalsForeground()
    {
        if (!RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
        {
            Assert.Inconclusive("the posix_spawn seam is the linux flavor");
            return;
        }

        var (tty, oerr) = syscall.Open("/dev/tty"u8, (nint)(syscall.O_RDWR | syscall.O_CLOEXEC), 0);

        if (oerr != null)
        {
            Assert.Inconclusive("no controlling terminal: run under a pty (util-linux `script -qfc`) to measure the transfer");
            return;
        }

        int fpgrp = Tcgetpgrp((int)tty);
        Assert.IsTrue(fpgrp > 0, "TIOCGPGRP reported no foreground group on the controlling terminal");

        var stdin = new slice<nint>(new nint[2]);
        Assert.IsNull(syscall.Pipe2(stdin, (nint)syscall.O_CLOEXEC), "pipe");

        nint pid = 0;

        try
        {
            var sys = new go.syscall_package.SysProcAttr { Foreground = true, Ctty = tty };
            var attr = new go.syscall_package.ProcAttr
            {
                Files = new slice<uintptr>(new uintptr[] { (uintptr)stdin[0], 1, 2 }),
                Sys = new StandardBox<go.syscall_package.SysProcAttr>(sys),
            };

            error err;
            (pid, _, err) = syscall.StartProcess(
                "/bin/cat"u8,
                new slice<@string>(new @string[] { "/bin/cat"u8 }),
                new StandardBox<go.syscall_package.ProcAttr>(attr));

            Assert.IsNull(err, $"spawn with Foreground under a controlling terminal failed: {err}");

            var (cpgrp, gerr) = syscall.Getpgid(pid);
            Assert.IsNull(gerr, $"Getpgid: {gerr}");
            Assert.AreEqual(pid, cpgrp, "the child's process group must be the child's own pid (Pgid 0)");
            Assert.AreEqual((int)pid, Tcgetpgrp((int)tty), "the child's group must be the terminal's foreground group after the transfer");
        }
        finally
        {
            syscall.Close(stdin[1]); // EOF: cat exits

            if (pid != 0)
            {
                ref var status = ref heap(new go.syscall_package.WaitStatus(), out var Ꮡstatus);
                syscall.Wait4(pid, Ꮡstatus, 0, nil);
            }

            TcsetpgrpBlockingTtou((int)tty, fpgrp); // restore the foreground group, as Go's test does
            syscall.Close(stdin[0]);
            syscall.Close(tty);
        }
    }
    // The Foreground FAILURE path owes a reap, and until this guard it did not perform one.
    //
    // The seam spawns the child, then transfers the terminal's foreground group from the PARENT;
    // when that ioctl fails it SIGKILLs the child it just created and returns the errno. Go's
    // parent, on its own child-setup failure, Wait4s the pid in an EINTR retry loop first -- "to
    // make sure the zombies don't accumulate" (exec_unix.go:234-239) -- and the comment on this
    // path CLAIMED that reap while the code only killed. Nothing else absorbs the child:
    // StartProcess returns pid 0 here, so no os.Process is ever built and the caller has no Wait
    // that could reach it. The zombie would live as long as this process does.
    //
    // Found by C2 in the darwin twin of this seam, 2026-09-05.
    //
    // The gate needs NO controlling terminal, which is what lets it run on every linux host where
    // the sibling Foreground transfer test goes Inconclusive: a NON-tty Ctty (/dev/null) makes the
    // kernel answer ENOTTY, and that IS the failure path.
    //
    // Vacuity: asserting ENOTTY is what proves a child existed to be reaped. That errno can only
    // come from the ioctl, which runs only after posix_spawn has RETURNED A CHILD -- so a spawn
    // that failed earlier (a missing binary, a refused SysProcAttr) cannot satisfy this test with
    // no child in play. Without that assertion the whole gate would be green on an empty path.
    [TestMethod]
    public void AChildKilledOnTheForegroundFailurePathIsReaped()
    {
        if (!RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
        {
            Assert.Inconclusive("the posix_spawn seam is the linux flavor");
            return;
        }

        var (devnull, oerr) = syscall.Open("/dev/null"u8, (nint)(syscall.O_RDWR | syscall.O_CLOEXEC), 0);
        Assert.IsNull(oerr, $"opening /dev/null: {oerr}");

        try
        {
            // Only children this call creates may be blamed, so the ones already ours are excluded.
            System.Collections.Generic.HashSet<int> before = OwnChildPids();

            var sys = new go.syscall_package.SysProcAttr { Foreground = true, Ctty = devnull };
            var attr = new go.syscall_package.ProcAttr
            {
                Files = new slice<uintptr>(new uintptr[] { 0, 1, 2 }),
                Sys = new StandardBox<go.syscall_package.SysProcAttr>(sys),
            };

            // A child that STAYS ALIVE until it is killed: if it exited on its own the reap would
            // be untested, because a self-exited child is still a zombie nobody waited for.
            var (pid, _, err) = syscall.StartProcess(
                "/bin/sleep"u8,
                new slice<@string>(new @string[] { "/bin/sleep"u8, "30"u8 }),
                new StandardBox<go.syscall_package.ProcAttr>(attr));

            Assert.AreEqual((nint)0, pid, "the failure path must not report a pid");
            Assert.IsNotNull(err, "a non-tty Ctty under Foreground must fail");
            Assert.IsTrue(AreEqual(err, syscall.ENOTTY),
                $"expected ENOTTY from the TIOCSPGRP transfer (which proves a child was spawned), got: {err}");

            // The reap is synchronous inside StartProcess, so this is true on the first look with
            // the wait in place. Polling is for the neutered direction: without it the SIGKILLed
            // child is a zombie that NEVER leaves, and no amount of waiting clears it.
            System.Collections.Generic.HashSet<int> leaked = new();

            for (int i = 0; i < 100; i++)
            {
                leaked = OwnChildPids();
                leaked.ExceptWith(before);

                if (leaked.Count == 0)
                    break;

                System.Threading.Thread.Sleep(50);
            }

            Assert.AreEqual(0, leaked.Count,
                "the killed child was never reaped -- still our child(ren): " +
                string.Join(", ", System.Linq.Enumerable.Select(leaked, k => $"{k} (state {ProcState(k)})")));
        }
        finally
        {
            syscall.Close(devnull);
        }
    }

    // Every pid whose PPID is this process. /proc/<pid>/stat's second field is the comm in
    // parentheses and CAN contain spaces and parentheses, so the fields are read after the LAST
    // ')' -- state first, PPID second. A pid that exits between the enumeration and the read is
    // simply not ours to count.
    private static System.Collections.Generic.HashSet<int> OwnChildPids()
    {
        int self = Environment.ProcessId;
        System.Collections.Generic.HashSet<int> kids = new();

        foreach (string dir in System.IO.Directory.EnumerateDirectories("/proc"))
        {
            if (!int.TryParse(System.IO.Path.GetFileName(dir), out int pid))
                continue;

            string[] fields = StatFieldsAfterComm(pid);

            if (fields.Length > 1 && int.TryParse(fields[1], out int ppid) && ppid == self)
                kids.Add(pid);
        }

        return kids;
    }

    // Spawns `printenv PWD` through the converted surface in dir, with PWD as its only environment entry, and
    // answers what it printed.
    // The start of a child of a program that ignores a signal this process has a handler for, where the system grants no
    // executable memory for the list of calls (exec_child_linux_impl.cs): posix_spawn starts it, while this process ignores the
    // signal too. The child starts with it ignored, and the handler is back afterwards.
    [TestMethod]
    public void ASpawnedChildInheritsASignalOnlyTheProgramIgnores()
    {
        if (!RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
        {
            Assert.Inconclusive("the posix_spawn seam is the linux flavor");
            return;
        }

        const int SIGUSR2 = 12;
        const ulong bit = 1UL << (SIGUSR2 - 1);
        using PosixSignalRegistration handler = PosixSignalRegistration.Create((PosixSignal)SIGUSR2, static context => context.Cancel = true);
        Assert.AreNotEqual(0UL, SignalSet("SigCgt", System.IO.File.ReadAllText("/proc/self/status")) & bit, "the handler is not installed");

        var fds = new slice<nint>(new nint[2]);
        error perr = syscall.Pipe2(fds, (nint)syscall.O_CLOEXEC);
        Assert.IsNull(perr, $"pipe: {perr}");
        object?[] arguments =
        [
            (@string)"/bin/cat", new slice<@string>(new @string[] { "cat"u8, "/proc/self/status"u8 }),
            new go.syscall_package.ProcAttr { Files = new slice<uintptr>(new uintptr[] { 0, (uintptr)fds[1], 2 }) },
            new go.syscall_package.SysProcAttr(), 0UL, bit
        ];

        System.Reflection.MethodInfo spawn = typeof(go.syscall_package).GetMethod("posixSpawnForkExec",
            System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.Static)!;
        var (pid, err) = ((nint, error))spawn.Invoke(null, arguments)!;
        syscall.Close(fds[1]);

        string status = "";

        try
        {
            Assert.IsNull(err, $"spawning cat failed: {err}");
            var buffer = new slice<byte>(new byte[4096]);

            while (syscall.Read(fds[0], buffer) is var (n, _) && n > 0)
                status += System.Text.Encoding.UTF8.GetString(buffer.ToArray(), 0, (int)n);

            ref var exit = ref heap(new go.syscall_package.WaitStatus(), out var Ꮡexit);
            var (waited, werr) = syscall.Wait4(pid, Ꮡexit, 0, nil);
            Assert.IsNull(werr, $"Wait4 failed: {werr}");
            Assert.AreEqual(pid, waited, "Wait4 returned a different pid");
        }
        finally
        {
            syscall.Close(fds[0]);
        }

        Assert.AreEqual(bit, SignalSet("SigIgn", status) & bit, "the child must start with the signal ignored");
        Assert.AreEqual(bit, SignalSet("SigCgt", System.IO.File.ReadAllText("/proc/self/status")) & bit, "the handler must be back");
    }

    // The same start from several goroutines at once: the first to end must not put the handler back before another's child
    // exists, and whoever compares this process's signals with Go's meanwhile (childSignals) must not take the ignore of the
    // moment for the program's.
    [TestMethod]
    public void StartsAtOnceDoNotDisturbASignalOnlyTheProgramIgnores()
    {
        if (!RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
        {
            Assert.Inconclusive("the posix_spawn seam is the linux flavor");
            return;
        }

        const int SIGUSR2 = 12;
        const ulong bit = 1UL << (SIGUSR2 - 1);
        using PosixSignalRegistration handler = PosixSignalRegistration.Create((PosixSignal)SIGUSR2, static context => context.Cancel = true);
        System.Reflection.BindingFlags hidden = System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.Static;
        System.Reflection.MethodInfo spawn = typeof(go.syscall_package).GetMethod("posixSpawnForkExec", hidden)!;
        System.Reflection.MethodInfo compare = typeof(go.syscall_package).GetMethod("childSignals", hidden)!;
        // sh ends with 0 where the signal is ignored: SIGUSR2 is bit 11 of the set.
        @string script = "while read name set; do [ $name = SigIgn: ] && exit $(( (0x$set >> 11 & 1) ^ 1 )); done < /proc/self/status"u8;
        int notIgnored = 0, misread = 0, running = 4;

        System.Threading.Thread[] starts = Array.ConvertAll(new int[running], _ => new System.Threading.Thread(() =>
        {
            for (int i = 0; i < 500; i++)
            {
                var (pid, err) = ((nint, error))spawn.Invoke(null,
                [
                    (@string)"/bin/sh", new slice<@string>(new @string[] { "sh"u8, "-c"u8, script }),
                    new go.syscall_package.ProcAttr { Files = new slice<uintptr>(new uintptr[] { 0, 1, 2 }) },
                    new go.syscall_package.SysProcAttr(), 0UL, bit
                ])!;
                ref var exit = ref heap(new go.syscall_package.WaitStatus(), out var Ꮡexit);

                if (err is not null || syscall.Wait4(pid, Ꮡexit, 0, nil).Item1 != pid || exit.ExitStatus() != 0)
                    System.Threading.Interlocked.Increment(ref notIgnored);
            }

            System.Threading.Interlocked.Decrement(ref running);
        }));

        Array.ForEach(starts, start => start.Start());

        while (System.Threading.Volatile.Read(ref running) > 0)
        {
            var (_, onlyIgnoredHere, _) = ((uint64, uint64, uint64))compare.Invoke(null, null)!;

            if ((onlyIgnoredHere & bit) != 0)
                misread++;
        }

        Assert.AreEqual("0 and 0", $"{notIgnored} and {misread}", "children of 2,000 that started with the signal not ignored, and comparisons that took the ignore of a start for the process's own");
        Assert.AreEqual(bit, SignalSet("SigCgt", System.IO.File.ReadAllText("/proc/self/status")) & bit, "the handler must be back");
    }

    // One of the signal sets of a /proc/PID/status text; a signal's bit is its number less one.
    private static ulong SignalSet(string name, string status)
    {
        string line = Array.Find(status.Split('\n'), line => line.StartsWith(name + ":", StringComparison.Ordinal)) ?? "";
        Assert.AreNotEqual("", line, $"no {name} in {status}");
        return Convert.ToUInt64(line[(name.Length + 1)..].Trim(), 16);
    }

    private static string ChildPwd(string printenv, string root, string dir, string pwd)
    {
        string output = System.IO.Path.Combine(root, "pwd-" + Guid.NewGuid().ToString("N"));
        var (fd, oerr) = syscall.Open(output, (nint)(syscall.O_WRONLY | syscall.O_CREAT | syscall.O_TRUNC | syscall.O_CLOEXEC), 0x1a4);

        Assert.IsNull(oerr, $"opening {output} failed: {oerr}");

        try
        {
            var attr = new go.syscall_package.ProcAttr
            {
                Dir = dir,
                Env = new slice<@string>(new @string[] { "PWD=" + pwd }),
                Files = new slice<uintptr>(new uintptr[] { 0, (uintptr)fd, 2 }),
            };

            var (pid, _, err) = syscall.StartProcess(
                printenv,
                new slice<@string>(new @string[] { printenv, "PWD"u8 }),
                new StandardBox<go.syscall_package.ProcAttr>(attr));

            Assert.IsNull(err, $"spawning {printenv} failed: {err}");

            ref var status = ref heap(new go.syscall_package.WaitStatus(), out var Ꮡstatus);
            var (waited, werr) = syscall.Wait4(pid, Ꮡstatus, 0, nil);

            Assert.IsNull(werr, $"Wait4 failed: {werr}");
            Assert.AreEqual(pid, waited, "Wait4 returned a different pid");
            Assert.AreEqual((nint)0, status.ExitStatus(), $"{printenv} PWD must exit 0");
        }
        finally
        {
            syscall.Close(fd);
        }

        return System.IO.File.ReadAllText(output).TrimEnd('\n');
    }

    private static string ProcState(int pid)
    {
        string[] fields = StatFieldsAfterComm(pid);
        return fields.Length > 0 ? fields[0] : "gone";
    }

    private static string[] StatFieldsAfterComm(int pid)
    {
        string stat;

        try
        {
            stat = System.IO.File.ReadAllText($"/proc/{pid}/stat");
        }
        catch
        {
            return Array.Empty<string>();
        }

        int close = stat.LastIndexOf(')');

        return close < 0
            ? Array.Empty<string>()
            : stat[(close + 1)..].Split(' ', StringSplitOptions.RemoveEmptyEntries);
    }
}
