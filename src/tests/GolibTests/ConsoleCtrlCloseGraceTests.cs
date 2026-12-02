using System;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using runtime = go.runtime_package;

namespace GolibTests;

/// <summary>
/// Windows' console control events with signal.Notify on (runtime's console-control routine,
/// signal_windows_impl.cs). Go's ctrlHandler maps CTRL_CLOSE, CTRL_LOGOFF and CTRL_SHUTDOWN to SIGTERM, queues it,
/// and then BLOCKS that thread: Windows ends the process once the handler returns, so blocking is what gives the
/// program's own signal handlers a window before Windows' timeout. The converted block() is gopark, which refuses a
/// thread with no goroutine identity, and Windows' console-control thread is one: the refusal reached the routine's
/// generic catch, which declined the event, and Windows ended the process at once. The cure parks the thread on that
/// exact refusal.
/// <para>
/// The arms call the routine's body through runtime's GoConsoleCtrlRoutine seam on a plain thread, which carries no
/// goroutine identity, as the console-control thread does. A thread that parks stays parked: it is a background thread
/// and holds nothing once sigsend has queued the signal.
/// </para>
/// </summary>
[TestClass]
public class ConsoleCtrlCloseGraceTests
{
    private const uint CtrlCEvent = 0;     // CTRL_C_EVENT
    private const uint CtrlCloseEvent = 2; // CTRL_CLOSE_EVENT

    private const uint SigInt = 0x2;  // Go's _SIGINT on Windows
    private const uint SigTerm = 0xf; // Go's _SIGTERM on Windows

    private static int RunRoutineOnPlainThread(uint ctrlType, int waitMilliseconds, out bool returned)
    {
        int result = -1;
        Thread handler = new(() => result = runtime.GoConsoleCtrlRoutine(ctrlType)) { IsBackground = true };
        handler.Start();
        returned = handler.Join(waitMilliseconds);

        return result;
    }

    private static uint ReceiveSignal()
    {
        uint delivered = 0;
        Thread receiver = new(() => delivered = runtime.signal_recv()) { IsBackground = true };
        receiver.Start();
        Assert.IsTrue(receiver.Join(5000), "signal_recv did not return the queued signal within 5 s");

        return delivered;
    }

    // The cure: SIGTERM notified, a close event queues it and parks the thread, so the routine never returns and
    // Windows keeps the process alive until its own close timeout.
    [TestMethod]
    public void ACloseEventWithSigtermNotifiedParksTheThread()
    {
        runtime.signal_enable(SigTerm);

        try
        {
            int result = RunRoutineOnPlainThread(CtrlCloseEvent, 2000, out bool returned);

            Assert.IsFalse(returned, $"the routine returned {result} instead of parking the thread, so Windows ends the process at once");
            Assert.AreEqual(SigTerm, ReceiveSignal(), "the close event did not queue SIGTERM");
        }
        finally
        {
            runtime.signal_disable(SigTerm);
        }
    }

    // Control: an interrupt is handled and returns at once (Go returns 1 without blocking on the SIGINT arm).
    [TestMethod]
    public void AnInterruptEventIsHandledWithoutParking()
    {
        runtime.signal_enable(SigInt);

        try
        {
            int result = RunRoutineOnPlainThread(CtrlCEvent, 5000, out bool returned);

            Assert.IsTrue(returned, "the routine parked on an interrupt, which Go never blocks on");
            Assert.AreEqual(1, result, "an interrupt with SIGINT notified must be handled");
            Assert.AreEqual(SigInt, ReceiveSignal(), "the interrupt did not queue SIGINT");
        }
        finally
        {
            runtime.signal_disable(SigInt);
        }
    }

    // Control: with nothing notified, sigsend refuses and the event is declined, so Windows' default handler runs.
    [TestMethod]
    public void ACloseEventNobodyNotifiedIsDeclined()
    {
        int result = RunRoutineOnPlainThread(CtrlCloseEvent, 5000, out bool returned);

        Assert.IsTrue(returned, "the routine parked though nothing was notified");
        Assert.AreEqual(0, result, "a close event nobody notified must be declined");
    }
}
