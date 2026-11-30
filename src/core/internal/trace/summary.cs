// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal;

using cmp = cmp_package;
using slices = slices_package;
using strings = strings_package;
using time = time_package;
using iter = iter_package;

partial class trace_package {

// Summary is the analysis result produced by the summarizer.
partial struct Summary {
    public map<GoID, ж<GoroutineSummary>> Goroutines;
    public map<TaskID, ж<UserTaskSummary>> Tasks;
}

// GoroutineSummary contains statistics and execution details of a single goroutine.
// (For v2 traces.)
partial struct GoroutineSummary {
    public GoID ID;
    public @string Name;      // A non-unique human-friendly identifier for the goroutine.
    public uint64 PC;         // The first PC we saw for the entry function of the goroutine
    public Time CreationTime; // Timestamp of the first appearance in the trace.
    public Time StartTime;    // Timestamp of the first time it started running. 0 if the goroutine never ran.
    public Time EndTime;      // Timestamp of when the goroutine exited. 0 if the goroutine never exited.
    // List of regions in the goroutine, sorted based on the start time.
    public slice<ж<UserRegionSummary>> Regions;
    // Statistics of execution time during the goroutine execution.
    /*embed*/ public GoroutineExecStats GoroutineExecStats;
    // goroutineSummary is state used just for computing this structure.
    // It's dropped before being returned to the caller.
    //
    // More specifically, if it's nil, it indicates that this summary has
    // already been finalized.
    /*embed*/ internal ж<goroutineSummary> goroutineSummary;
}

// UserTaskSummary represents a task in the trace.
partial struct UserTaskSummary {
    public TaskID ID;
    public @string Name;
    public ж<UserTaskSummary> Parent; // nil if the parent is unknown.
    public slice<ж<UserTaskSummary>> Children;
    // Task begin event. An EventTaskBegin event or nil.
    public ж<Event> Start;
    // End end event. Normally EventTaskEnd event or nil.
    public ж<Event> End;
    // Logs is a list of EventLog events associated with the task.
    public slice<ж<Event>> Logs;
    // List of regions in the task, sorted based on the start time.
    public slice<ж<UserRegionSummary>> Regions;
    // Goroutines is the set of goroutines associated with this task.
    public map<GoID, ж<GoroutineSummary>> Goroutines;
}

// Complete returns true if we have complete information about the task
// from the trace: both a start and an end.
internal static bool Complete⁔(/*this*/ ref UserTaskSummary s) {
    return s.Start != nil && s.End != nil;
}

// Descendents returns a slice consisting of itself (always the first task returned),
// and the transitive closure of all of its children.
internal static slice<ж<UserTaskSummary>> Descendents⁔(/*this*/ ж<UserTaskSummary> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    var descendents = slice<ж<UserTaskSummary>>([Ꮡs]);
    foreach (var (_, child) in range(s.Children)) {
        descendents = appendꓸꓸꓸ(descendents, child.Descendents());
    }
    return descendents;
}

// UserRegionSummary represents a region and goroutine execution stats
// while the region was active. (For v2 traces.)
partial struct UserRegionSummary {
    public TaskID TaskID;
    public @string Name;
    // Region start event. Normally EventRegionBegin event or nil,
    // but can be a state transition event from NotExist or Undetermined
    // if the region is a synthetic region representing task inheritance
    // from the parent goroutine.
    public ж<Event> Start;
    // Region end event. Normally EventRegionEnd event or nil,
    // but can be a state transition event to NotExist if the goroutine
    // terminated without explicitly ending the region.
    public ж<Event> End;
    /*embed*/ public GoroutineExecStats GoroutineExecStats;
}

// GoroutineExecStats contains statistics about a goroutine's execution
// during a period of time.
partial struct GoroutineExecStats {
    // These stats are all non-overlapping.
    public time.Duration ExecTime;
    public time.Duration SchedWaitTime;
    public map<@string, time.Duration> BlockTimeByReason;
    public time.Duration SyscallTime;
    public time.Duration SyscallBlockTime;
    // TotalTime is the duration of the goroutine's presence in the trace.
    // Necessarily overlaps with other stats.
    public time.Duration TotalTime;
    // Total time the goroutine spent in certain ranges; may overlap
    // with other stats.
    public map<@string, time.Duration> RangeTime;
}

internal static map<@string, time.Duration> NonOverlappingStats⁔(/*this*/ GoroutineExecStats s) {
    var stats = new map<@string, time.Duration>{
        ["Execution time"] = s.ExecTime,
        ["Sched wait time"] = s.SchedWaitTime,
        ["Syscall execution time"] = s.SyscallTime,
        ["Block time (syscall)"] = s.SyscallBlockTime,
        ["Unknown time"] = s.UnknownTime()
    };
    foreach (var (reason, dt) in s.BlockTimeByReason) {
        stats["Block time ("u8 + reason + ")"u8] += dt;
    }
    // N.B. Don't include RangeTime or TotalTime; they overlap with these other
    // stats.
    return stats;
}

// UnknownTime returns whatever isn't accounted for in TotalTime.
internal static time.Duration UnknownTime⁔(/*this*/ GoroutineExecStats s) {
    var sum = s.ExecTime + s.SchedWaitTime + s.SyscallTime + s.SyscallBlockTime;
    foreach (var (_, dt) in s.BlockTimeByReason) {
        sum += dt;
    }
    // N.B. Don't include range time. Ranges overlap with
    // other stats, whereas these stats are non-overlapping.
    if (sum < s.TotalTime) {
        return s.TotalTime - sum;
    }
    return 0;
}

// sub returns the stats v-s.
internal static GoroutineExecStats /*r*/ sub⁔(/*this*/ GoroutineExecStats s, GoroutineExecStats v) {
    GoroutineExecStats r = default;

    r = s.clone();
    r.ExecTime -= v.ExecTime;
    r.SchedWaitTime -= v.SchedWaitTime;
    foreach (var (reason, _) in s.BlockTimeByReason) {
        r.BlockTimeByReason[reason] -= v.BlockTimeByReason[reason];
    }
    r.SyscallTime -= v.SyscallTime;
    r.SyscallBlockTime -= v.SyscallBlockTime;
    r.TotalTime -= v.TotalTime;
    foreach (var (name, _) in s.RangeTime) {
        r.RangeTime[name] -= v.RangeTime[name];
    }
    return r;
}

internal static GoroutineExecStats /*r*/ clone⁔(/*this*/ GoroutineExecStats s) {
    GoroutineExecStats r = default;

    r = s;
    r.BlockTimeByReason = new map<@string, time.Duration>();
    foreach (var (reason, dt) in s.BlockTimeByReason) {
        r.BlockTimeByReason[reason] = dt;
    }
    r.RangeTime = new map<@string, time.Duration>();
    foreach (var (name, dt) in s.RangeTime) {
        r.RangeTime[name] = dt;
    }
    return r;
}

// snapshotStat returns the snapshot of the goroutine execution statistics.
// This is called as we process the ordered trace event stream. lastTs is used
// to process pending statistics if this is called before any goroutine end event.
internal static GoroutineExecStats /*ret*/ snapshotStat⁔(/*this*/ ref GoroutineSummary g, Time lastTs) {
    GoroutineExecStats ret = default;

    ret = g.GoroutineExecStats.clone();

    if (g.goroutineSummary == nil) {
        return ret; // Already finalized; no pending state.
    }

    // Set the total time if necessary.
    if (g.TotalTime == 0) {
        ret.TotalTime = lastTs.Sub(g.CreationTime);
    }

    // Add in time since lastTs.
    if (g.lastStartTime != 0) {
        ret.ExecTime += lastTs.Sub(g.lastStartTime);
    }
    if (g.lastRunnableTime != 0) {
        ret.SchedWaitTime += lastTs.Sub(g.lastRunnableTime);
    }
    if (g.lastBlockTime != 0) {
        var evalᴛ1 = lastTs.Sub(g.lastBlockTime);
        ret.BlockTimeByReason[g.lastBlockReason] += evalᴛ1;
    }
    if (g.lastSyscallTime != 0) {
        ret.SyscallTime += lastTs.Sub(g.lastSyscallTime);
    }
    if (g.lastSyscallBlockTime != 0) {
        ret.SchedWaitTime += lastTs.Sub(g.lastSyscallBlockTime);
    }
    foreach (var (name, ts) in g.lastRangeTime) {
        var evalᴛ2 = lastTs.Sub(ts);
        ret.RangeTime[name] += evalᴛ2;
    }
    return ret;
}

// finalize is called when processing a goroutine end event or at
// the end of trace processing. This finalizes the execution stat
// and any active regions in the goroutine, in which case trigger is nil.
internal static void finalize⁔(/*this*/ ref GoroutineSummary g, Time lastTs, ж<Event> trigger) {
    if (trigger != nil) {
        g.EndTime = trigger.Time();
    }
    var finalStat = g.snapshotStat(lastTs);

    g.GoroutineExecStats = finalStat;

    // System goroutines are never part of regions, even though they
    // "inherit" a task due to creation (EvGoCreate) from within a region.
    // This may happen e.g. if the first GC is triggered within a region,
    // starting the GC worker goroutines.
    if (!IsSystemGoroutine(g.Name)) {
        foreach (var (_, s) in range(g.activeRegions)) {
            s.End = trigger;
            s.GoroutineExecStats = finalStat.sub(s.GoroutineExecStats);
            g.Regions = append(g.Regions, s);
        }
    }
    (g.goroutineSummary).Value = new goroutineSummary();
}

// goroutineSummary is a private part of GoroutineSummary that is required only during analysis.
partial struct goroutineSummary {
    internal Time lastStartTime;
    internal Time lastRunnableTime;
    internal Time lastBlockTime;
    internal @string lastBlockReason;
    internal Time lastSyscallTime;
    internal Time lastSyscallBlockTime;
    internal map<@string, Time> lastRangeTime;
    internal slice<ж<UserRegionSummary>> activeRegions; // stack of active regions
}

// Summarizer constructs per-goroutine time statistics for v2 traces.
partial struct Summarizer {
    // gs contains the map of goroutine summaries we're building up to return to the caller.
    internal map<GoID, ж<GoroutineSummary>> gs;
    // tasks contains the map of task summaries we're building up to return to the caller.
    internal map<TaskID, ж<UserTaskSummary>> tasks;
    // syscallingP and syscallingG represent a binding between a P and G in a syscall.
    // Used to correctly identify and clean up after syscalls (blocking or otherwise).
    internal map<ProcID, GoID> syscallingP;
    internal map<GoID, ProcID> syscallingG;
    // rangesP is used for optimistic tracking of P-based ranges for goroutines.
    //
    // It's a best-effort mapping of an active range on a P to the goroutine we think
    // is associated with it.
    internal map<rangeP, GoID> rangesP;
    internal Time lastTs; // timestamp of the last event processed.
    internal Time syncTs; // timestamp of the last sync event processed (or the first timestamp in the trace).
}

// NewSummarizer creates a new struct to build goroutine stats from a trace.
public static ж<Summarizer> NewSummarizer() {
    return Ꮡ(new Summarizer(
        gs: new map<GoID, ж<GoroutineSummary>>(),
        tasks: new map<TaskID, ж<UserTaskSummary>>(),
        syscallingP: new map<ProcID, GoID>(),
        syscallingG: new map<GoID, ProcID>(),
        rangesP: new map<rangeP, GoID>()
    ));
}

partial struct rangeP {
    internal ProcID id;
    internal @string name;
}

// Event feeds a single event into the stats summarizer.
internal static void Event⁔(/*this*/ ref Summarizer s, ж<Event> ev) {
    if (s.syncTs == 0) {
        s.syncTs = ev.Time();
    }
    s.lastTs = ev.Time();

    switch (ev.Kind()) {
    // Record sync time for the RangeActive events.
    case var ᴛ when ᴛ == EventSync: {
        s.syncTs = ev.Time();
        break;
    }
    // Handle state transitions.
    case var ᴛ when ᴛ == EventStateTransition: {
        var st = ev.StateTransition();
        switch (st.Resource.Kind) {
        // Handle goroutine transitions, which are the meat of this computation.
        case var ᴛ2 when ᴛ2 == ResourceGoroutine: {
            ref var id = ref heap<GoID>(st.Resource.Goroutine(), out var Ꮡid);
            var (old, @new) = st.Goroutine();
            if (old == @new) {
                // Skip these events; they're not telling us anything new.
                break;
            }

            // Handle transition out.
            var g = s.gs[id];
            switch (old) {
            case var ᴛ3 when ᴛ3 == GoUndetermined: {
                g = Ꮡ(new GoroutineSummary(ID: id, goroutineSummary: Ꮡ(new goroutineSummary())));

                // The goroutine is being named for the first time.
                // If we're coming out of GoUndetermined, then the creation time is the
                // time of the last sync.
                g.CreationTime = s.syncTs;
                g.lastRangeTime = new map<@string, Time>();
                g.BlockTimeByReason = new map<@string, time.Duration>();
                g.RangeTime = new map<@string, time.Duration>();

                // Accumulate all the time we spent in new as if it was old.
                //
                // Note that we still handle "new" again below because the time until
                // the *next* event still needs to be accumulated (even though it's
                // probably going to come immediately after this event).
                var stateTime = ev.Time().Sub(s.syncTs);
                switch (@new) {
                case var ᴛ4 when ᴛ4 == GoRunning: {
                    g.ExecTime += stateTime;
                    break;
                }
                case var ᴛ4 when ᴛ4 == GoWaiting: {
                    g.BlockTimeByReason[st.Reason] += stateTime;
                    break;
                }
                case var ᴛ4 when ᴛ4 == GoRunnable: {
                    g.SchedWaitTime += stateTime;
                    break;
                }
                case var ᴛ4 when ᴛ4 == GoSyscall: {
                    // For a syscall, we're not going to be 'naming' this P from afar.
                    // It's "executing" somewhere. If we've got a P, then that means
                    // we've had that P since the start, so this is regular syscall time.
                    // Otherwise, this is syscall block time (no P).
                    if (ev.Proc() == NoProc) {
                        g.SyscallBlockTime += stateTime;
                    } else {
                        g.SyscallTime += stateTime;
                    }
                    break;
                }}
                s.gs[g.ID] = g;
                break;
            }
            case var ᴛ3 when ᴛ3 == GoNotExist: {
                g = Ꮡ(new GoroutineSummary(ID: id, goroutineSummary: Ꮡ(new goroutineSummary())));

                // The goroutine is being created.
                var evalᴛ1 = ev.Time();
                g.CreationTime = evalᴛ1;
                g.lastRangeTime = new map<@string, Time>();
                g.BlockTimeByReason = new map<@string, time.Duration>();
                g.RangeTime = new map<@string, time.Duration>();

                // When a goroutine is newly created, inherit the task
                // of the active region. For ease handling of this
                // case, we create a fake region description with the
                // task id. This isn't strictly necessary as this
                // goroutine may not be associated with the task, but
                // it can be convenient to see all children created
                // during a region.
                //
                // N.B. ev.Goroutine() will always be NoGoroutine for the
                // Undetermined case, so this is will simply not fire.
                var evalᴛ2 = ev.Goroutine();
                var creatorG = s.gs[evalᴛ2]; if (creatorG != nil && len(creatorG.activeRegions) > 0) {
                    var regions = creatorG.activeRegions;
                    var sΔ8 = regions[len(regions) - 1];
                    g.activeRegions = [Ꮡ(new UserRegionSummary(TaskID: sΔ8.TaskID, Start: ev))];
                }
                s.gs[g.ID] = g;
                break;
            }
            case var ᴛ3 when ᴛ3 == GoRunning: {
                // Record execution time as we transition out of running
                var evalᴛ3 = ev.Time();
                var evalᴛ4 = evalᴛ3.Sub(g.lastStartTime);
                g.ExecTime += evalᴛ4;
                g.lastStartTime = 0;
                break;
            }
            case var ᴛ3 when ᴛ3 == GoWaiting: {
                // Record block time as we transition out of waiting.
                if (g.lastBlockTime != 0) {
                    var evalᴛ5 = ev.Time();
                    var evalᴛ6 = evalᴛ5.Sub(g.lastBlockTime);
                    g.BlockTimeByReason[g.lastBlockReason] += evalᴛ6;
                    g.lastBlockTime = 0;
                }
                break;
            }
            case var ᴛ3 when ᴛ3 == GoRunnable: {
                // Record sched latency time as we transition out of runnable.
                if (g.lastRunnableTime != 0) {
                    var evalᴛ7 = ev.Time();
                    var evalᴛ8 = evalᴛ7.Sub(g.lastRunnableTime);
                    g.SchedWaitTime += evalᴛ8;
                    g.lastRunnableTime = 0;
                }
                break;
            }
            case var ᴛ3 when ᴛ3 == GoSyscall: {
                // Record syscall execution time and syscall block time as we transition out of syscall.
                if (g.lastSyscallTime != 0) {
                    if (g.lastSyscallBlockTime != 0) {
                        var evalᴛ9 = ev.Time();
                        var evalᴛ10 = evalᴛ9.Sub(g.lastSyscallBlockTime);
                        g.SyscallBlockTime += evalᴛ10;
                        var evalᴛ11 = g.lastSyscallBlockTime.Sub(g.lastSyscallTime);
                        g.SyscallTime += evalᴛ11;
                    } else {
                        var evalᴛ12 = ev.Time();
                        var evalᴛ13 = evalᴛ12.Sub(g.lastSyscallTime);
                        g.SyscallTime += evalᴛ13;
                    }
                    g.lastSyscallTime = 0;
                    g.lastSyscallBlockTime = 0;

                    // Clear the syscall map.
                    delete(s.syscallingP, s.syscallingG[id]);
                    delete(s.syscallingG, id);
                }
                break;
            }}

            // The goroutine hasn't been identified yet. Take the transition stack
            // and identify the goroutine by the root frame of that stack.
            // This root frame will be identical for all transitions on this
            // goroutine, because it represents its immutable start point.
            if (g.Name == ""u8) {
                // for frame := range st.Stack.Frames()
                var seqᴛ1 = st.Stack.Frames();
                var rangeᴛ1 = new golib.RangeFuncState();
                var gʗ1 = g;
                seqᴛ1([GoFunc("(*Summarizer).Event-range1")] (StackFrame frame) => {
                    rangeᴛ1.Enter();
                    // NB: this PC won't actually be consistent for
                    // goroutines which existed at the start of the
                    // trace. The UI doesn't use it directly; this
                    // mainly serves as an indication that we
                    // actually saw a call stack for the goroutine
                    gʗ1.PC = frame.PC;
                    gʗ1.Name = frame.Func;
                    return rangeᴛ1.Continue();
                });
                rangeᴛ1.Exit();
            }

            // Handle transition in.
            var matchᴛ1 = false;
            if (@new == GoRunning) { matchᴛ1 = true;
                // We started running. Record it.
                var evalᴛ14 = ev.Time();
                g.lastStartTime = evalᴛ14;
                if (g.StartTime == 0) {
                    var evalᴛ15 = ev.Time();
                    g.StartTime = evalᴛ15;
                }
            }
            else if (@new == GoRunnable) { matchᴛ1 = true;
                var evalᴛ16 = ev.Time();
                g.lastRunnableTime = evalᴛ16;
            }
            else if (@new == GoWaiting) { matchᴛ1 = true;
                do {
                    if (st.Reason != "forever"u8) {
                        var evalᴛ17 = ev.Time();
                        g.lastBlockTime = evalᴛ17;
                        g.lastBlockReason = st.Reason;
                        break;
                    }
                    // "Forever" is like goroutine death.
                    fallthrough = true;
                } while (false);
            }
            if (fallthrough || !matchᴛ1 && @new == GoNotExist) {
                var evalᴛ18 = ev.Time();
                g.finalize(evalᴛ18, ev);
            }
            else if (@new == GoSyscall) { matchᴛ1 = true;
                var evalᴛ19 = ev.Proc();
                s.syscallingP[evalᴛ19] = id;
                var evalᴛ20 = ev.Proc();
                s.syscallingG[id] = evalᴛ20;
                var evalᴛ21 = ev.Time();
                g.lastSyscallTime = evalᴛ21;
            }
            break;
        }
        // Handle procs to detect syscall blocking, which si identifiable as a
        // proc going idle while the goroutine it was attached to is in a syscall.
        case var ᴛ2 when ᴛ2 == ResourceProc: {
            var id = st.Resource.Proc();
            var (old, @new) = st.Proc();
            if (old != @new && @new == ProcIdle) {
                var (goid, ok) = s.syscallingP[id, ꟷ]; if (ok) {
                    var g = s.gs[goid];
                    g.lastSyscallBlockTime = ev.Time();
                    delete(s.syscallingP, id);
                }
            }
            break;
        }}
        break;
    }
    // Handle ranges of all kinds.
    case var ᴛ when ᴛ == EventRangeBegin || ᴛ == EventRangeActive: {
        var r = ev.Range();
        ж<GoroutineSummary> g = default;
        switch (r.Scope.Kind) {
        case var ᴛ2 when ᴛ2 == ResourceGoroutine: {
            // Simple goroutine range. We attribute the entire range regardless of
            // goroutine stats. Lots of situations are still identifiable, e.g. a
            // goroutine blocked often in mark assist will have both high mark assist
            // and high block times. Those interested in a deeper view can look at the
            // trace viewer.
            var evalᴛ22 = r.Scope.Goroutine();
            g = s.gs[evalᴛ22];
            break;
        }
        case var ᴛ2 when ᴛ2 == ResourceProc: {
            // N.B. These ranges are not actually bound to the goroutine, they're
            // bound to the P. But if we happen to be on the P the whole time, let's
            // try to attribute it to the goroutine. (e.g. GC sweeps are here.)
            var evalᴛ23 = ev.Goroutine();
            g = s.gs[evalᴛ23];
            if (g != nil) {
                var evalᴛ24 = r.Scope.Proc();
                var evalᴛ25 = ev.Goroutine();
                s.rangesP[new rangeP(id: evalᴛ24, name: r.Name)] = evalᴛ25;
            }
            break;
        }}
        if (g == nil) {
            break;
        }
        if (ev.Kind() == EventRangeActive) {
            var ts = g.lastRangeTime[r.Name]; if (ts != 0) {
                var evalᴛ26 = s.syncTs.Sub(ts);
                g.RangeTime[r.Name] += evalᴛ26;
            }
            g.lastRangeTime[r.Name] = s.syncTs;
        } else {
            var evalᴛ27 = ev.Time();
            g.lastRangeTime[r.Name] = evalᴛ27;
        }
        break;
    }
    case var ᴛ when ᴛ == EventRangeEnd: {
        var r = ev.Range();
        ж<GoroutineSummary> g = default;
        switch (r.Scope.Kind) {
        case var ᴛ2 when ᴛ2 == ResourceGoroutine: {
            var evalᴛ28 = r.Scope.Goroutine();
            g = s.gs[evalᴛ28];
            break;
        }
        case var ᴛ2 when ᴛ2 == ResourceProc: {
            var rp = new rangeP(id: r.Scope.Proc(), name: r.Name);
            var (goid, ok) = s.rangesP[rp, ꟷ]; if (ok) {
                if (goid == ev.Goroutine()) {
                    // As the comment in the RangeBegin case states, this is only OK
                    // if we finish on the same goroutine we started on.
                    g = s.gs[goid];
                }
                delete(s.rangesP, rp);
            }
            break;
        }}
        if (g == nil) {
            break;
        }
        var ts = g.lastRangeTime[r.Name];
        if (ts == 0) {
            break;
        }
        var evalᴛ29 = ev.Time();
        var evalᴛ30 = evalᴛ29.Sub(ts);
        g.RangeTime[r.Name] += evalᴛ30;
        delete(g.lastRangeTime, r.Name);
        break;
    }
    // Handle user-defined regions.
    case var ᴛ when ᴛ == EventRegionBegin: {
        var evalᴛ31 = ev.Goroutine();
        var g = s.gs[evalᴛ31];
        var r = ev.Region();
        var region = Ꮡ(new UserRegionSummary(
            Name: r.Type,
            TaskID: r.Task,
            Start: ev,
            GoroutineExecStats: g.snapshotStat(ev.Time())
        ));
        g.activeRegions = append(g.activeRegions, region);
        // Associate the region and current goroutine to the task.
        var task = s.getOrAddTask(r.Task);
        task.Regions = append(task.Regions, region);
        task.Goroutines[g.ID] = g;
        break;
    }
    case var ᴛ when ᴛ == EventRegionEnd: {
        var evalᴛ32 = ev.Goroutine();
        var g = s.gs[evalᴛ32];
        var r = ev.Region();
        ж<UserRegionSummary> sd = default;
        var regionStk = g.activeRegions; if (len(regionStk) > 0) {
            // Pop the top region from the stack since that's what must have ended.
            nint n = len(regionStk);
            sd = regionStk[n - 1];
            regionStk = regionStk.slice(0, n - 1);
            g.activeRegions = regionStk;
            // N.B. No need to add the region to a task; the EventRegionBegin already handled it.
        } else {
            // This is an "end" without a start. Just fabricate the region now.
            sd = Ꮡ(new UserRegionSummary(Name: r.Type, TaskID: r.Task));
            // Associate the region and current goroutine to the task.
            var task = s.getOrAddTask(r.Task);
            task.Goroutines[g.ID] = g;
            task.Regions = append(task.Regions, sd);
        }
        sd.GoroutineExecStats = g.snapshotStat(ev.Time()).sub(sd.GoroutineExecStats);
        sd.End = ev;
        g.Regions = append(g.Regions, sd);
        break;
    }
    // Handle tasks and logs.
    case var ᴛ when ᴛ == EventTaskBegin || ᴛ == EventTaskEnd: {
        // Initialize the task.
        var t = ev.Task();
        var task = s.getOrAddTask(t.ID);
        task.Name = t.Type;
        var evalᴛ33 = ev.Goroutine();
        var evalᴛ34 = ev.Goroutine();
        task.Goroutines[evalᴛ33] = s.gs[evalᴛ34];
        if (ev.Kind() == EventTaskBegin) {
            task.Start = ev;
        } else {
            task.End = ev;
        }
        // Initialize the parent, if one exists and it hasn't been done yet.
        // We need to avoid doing it twice, otherwise we could appear twice
        // in the parent's Children list.
        if (t.Parent != NoTask && task.Parent == nil) {
            var parent = s.getOrAddTask(t.Parent);
            task.Parent = parent;
            parent.Children = append(parent.Children, task);
        }
        break;
    }
    case var ᴛ when ᴛ == EventLog: {
        var log = ev.Log();
        // Just add the log to the task. We'll create the task if it
        // doesn't exist (it's just been mentioned now).
        var task = s.getOrAddTask(log.Task);
        var evalᴛ35 = ev.Goroutine();
        var evalᴛ36 = ev.Goroutine();
        task.Goroutines[evalᴛ35] = s.gs[evalᴛ36];
        task.Logs = append(task.Logs, ev);
        break;
    }}
}

internal static ж<UserTaskSummary> getOrAddTask⁔(/*this*/ ref Summarizer s, TaskID id) {
    var task = s.tasks[id];
    if (task == nil) {
        task = Ꮡ(new UserTaskSummary(ID: id, Goroutines: new map<GoID, ж<GoroutineSummary>>()));
        s.tasks[id] = task;
    }
    return task;
}

// Finalize indicates to the summarizer that we're done processing the trace.
// It cleans up any remaining state and returns the full summary.
internal static ж<Summary> ΔFinalize⁔(/*this*/ ref Summarizer s) {
    foreach (var (_, g) in s.gs) {
        g.finalize(s.lastTs, nil);

        // Sort based on region start time.
        slices.SortFunc(g.Regions, [GoFunc("(*Summarizer).Finalize.func1")] (ж<UserRegionSummary> a, ж<UserRegionSummary> b) => {
            var x = a.Start;
            var y = b.Start;
            if (x == nil) {
                if (y == nil) {
                    return 0;
                }
                return -1;
            }
            if (y == nil) {
                return +1;
            }
            return cmp.Compare(x.Time(), y.Time());
        });
        g.goroutineSummary = default;
    }
    return Ꮡ(new Summary(
        Goroutines: s.gs,
        Tasks: s.tasks
    ));
}

// Process all the events, looking for transitions of goroutines
// out of GoWaiting. If there was an active goroutine when this
// happened, then we know that active goroutine unblocked another.
// Scribble all these down so we can process them.
internal partial struct RelatedGoroutinesV2_unblockEdge /*dyn*/ {
    internal GoID @operator;
    internal GoID operand;
}

// RelatedGoroutinesV2 finds a set of goroutines related to goroutine goid for v2 traces.
// The association is based on whether they have synchronized with each other in the Go
// scheduler (one has unblocked another).
public static map<GoID, EmptyStruct> RelatedGoroutinesV2(slice<Event> events, GoID goid) {
    var unblockEdgesᴷ = new stackAppend<RelatedGoroutinesV2_unblockEdge>();

    slice<RelatedGoroutinesV2_unblockEdge> unblockEdges = default;
    foreach (var (_, vᴛ1) in range(events)) {
        var ev = vᴛ1.ΔClone();

        if (ev.Goroutine() == NoGoroutine) {
            continue;
        }
        if (ev.Kind() != EventStateTransition) {
            continue;
        }
        var st = ev.StateTransition();
        if (st.Resource.Kind != ResourceGoroutine) {
            continue;
        }
        var id = st.Resource.Goroutine();
        var (old, @new) = st.Goroutine();
        if (old == @new || old != GoWaiting) {
            continue;
        }
        unblockEdges = append(unblockEdgesᴷ, unblockEdges, new RelatedGoroutinesV2_unblockEdge(
            @operator: ev.Goroutine(),
            operand: id
        ));
    }
    // Compute the transitive closure of depth 2 of goroutines that have unblocked each other
    // (starting from goid).
    var gmap = new map<GoID, EmptyStruct>();
    gmap[goid] = new EmptyStruct();
    for (nint i = 0; i < 2; i++) {
        // Copy the map.
        var gmap1 = new map<GoID, EmptyStruct>();
        foreach (var (g, _) in gmap) {
            gmap1[g] = new EmptyStruct();
        }
        foreach (var (_, edge) in range(unblockEdges)) {
            var (_, ok) = gmap[edge.operand, ꟷ]; if (ok) {
                gmap1[edge.@operator] = new EmptyStruct();
            }
        }
        gmap = gmap1;
    }
    return gmap;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string runtimeˢ => ref runtimeˢᵇ;
private static readonly @string runtimeˢᵇ = "runtime."u8;

public static bool IsSystemGoroutine(@string entryFn) {
    // This mimics runtime.isSystemGoroutine as closely as
    // possible.
    // Also, locked g in extra M (with empty entryFn) is system goroutine.
    return entryFn == ""u8 || entryFn != "runtime.main"u8 && strings.HasPrefix(entryFn, runtimeˢ);
}

} // end trace_package
