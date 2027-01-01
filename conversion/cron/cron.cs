namespace go.github.com.robfig.cron.v3;

using context = context_package;
using sort = sort_package;
using sync = sync_package;
using time = time_package;
using ꓸꓸꓸOption = variadic<cron_package.Option>;

partial class cron_package {

partial struct Cron {
    internal slice<ж<Entry>> entries;
    internal Chain chain;
    internal channel<EmptyStruct> stop;
    internal channel<ж<Entry>> add;
    internal channel<EntryID> remove;
    internal channel<channel<slice<Entry>>> snapshot;
    internal bool running;
    internal Logger logger;
    internal sync.Mutex runningMu;
    internal ж<time.Location> location;
    internal ScheduleParser parser;
    internal EntryID nextID;
    internal sync.WaitGroup jobWaiter;
}

partial interface ScheduleParser {
    (Schedule, error) Parse(@string spec);
}

partial interface Job {
    void Run();
}

partial interface Schedule {
    time.Time Next(time.Time _);
}

partial struct EntryID /*num:nint*/;

partial struct Entry {
    public EntryID ID;
    public Schedule Schedule;
    public time.Time Next;
    public time.Time Prev;
    public Job WrappedJob;
    public Job Job;
}

internal static bool Valid⁔(/*this*/ Entry e) { return e.ID != 0; }

partial struct byTime /*[]ж<Entry>*/;

internal static nint Len⁔(/*this*/ byTime s) { return len(s); }
internal static void Swap⁔(/*this*/ byTime s, nint i, nint j) { (s[i], s[j]) = (s[j], s[i]); }
internal static bool Less⁔(/*this*/ byTime s, nint i, nint j) {
    if (s[i].Next.IsZero()) {
        return false;
    }
    if (s[j].Next.IsZero()) {
        return true;
    }
    return s[i].Next.Before(s[j].Next);
}

public static ж<Cron> New(params ꓸꓸꓸOption optsʗp) {
    var opts = optsʗp.sslice();

    var c = Ꮡ(new Cron(
        entries: default,
        chain: NewChain(),
        add: new channel<ж<Entry>>(0),
        stop: new channel<EmptyStruct>(0),
        snapshot: new channel<channel<slice<Entry>>>(0),
        remove: new channel<EntryID>(0),
        running: false,
        runningMu: new sync.Mutex(),
        logger: DefaultLogger,
        location: time.Local,
        parser: standardParser
    ));
    foreach (var (_, opt) in range(opts)) {
        opt(c);
    }
    return c;
}

public delegate void FuncJob();

internal static partial void Run⁔(/*this*/ FuncJob f) { f(); }

internal static partial (EntryID, error) AddFunc⁔(/*this*/ ж<Cron> Ꮡc, @string spec, Action cmd) {
    return Ꮡc.AddJob(spec, new FuncJobᴠJob((cmd is {} fnᴛ1 ? new FuncJob(fnᴛ1) : null)));
}

internal static partial (EntryID, error) AddJob⁔(/*this*/ ж<Cron> Ꮡc, @string spec, Job cmd) {
    ref var c = ref Ꮡc.DerefOrNull();

    var (schedule, err) = c.parser.Parse(spec);
    if (err != nil) {
        return (0, err);
    }
    return (Ꮡc.Schedule(schedule, cmd), default);
}

internal static EntryID Schedule⁔(/*this*/ ж<Cron> Ꮡc, Schedule schedule, Job cmd) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.runningMu.Lock();
    /* defer c.runningMu.Unlock() */ ᒐd1 = true;
    c.nextID++;
    var evalᴛ1 = c.chain.Then(cmd);
    var entry = Ꮡ(new Entry(
        ID: c.nextID,
        Schedule: schedule,
        WrappedJob: evalᴛ1,
        Job: cmd
    ));
    if (!c.running) {
        c.entries = append(c.entries, entry);
    } else {
        c.add.ᐸꟷ(entry);
    }
    return entry.ID;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().runningMu.Unlock(); ᒐ.Run(); } }

internal static slice<Entry> Entries⁔(/*this*/ ж<Cron> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.runningMu.Lock();
    /* defer c.runningMu.Unlock() */ ᒐd1 = true;
    if (c.running) {
        var replyChan = new channel<slice<Entry>>(1);
        c.snapshot.ᐸꟷ(replyChan);
        return ᐸꟷ(replyChan);
    }
    return c.entrySnapshot();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().runningMu.Unlock(); ᒐ.Run(); } }

internal static ж<time.Location> Location⁔(/*this*/ ref Cron c) {
    return c.location;
}

internal static Entry Entry⁔(/*this*/ ж<Cron> Ꮡc, EntryID id) {
    foreach (var (_, entry) in range(Ꮡc.Entries())) {
        if (id == entry.ID) {
            return entry;
        }
    }
    return new Entry();
}

internal static void Remove⁔(/*this*/ ж<Cron> Ꮡc, EntryID id) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.runningMu.Lock();
    /* defer c.runningMu.Unlock() */ ᒐd1 = true;
    if (c.running) {
        c.remove.ᐸꟷ(id);
    } else {
        c.removeEntry(id);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡc.DerefOrNull().runningMu.Unlock(); ᒐ.Run(); } }

internal static partial void Start⁔(/*this*/ ж<Cron> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.runningMu.Lock();
    /* defer c.runningMu.Unlock() */ ᒐd1 = true;
    if (c.running) {
        return;
    }
    c.running = true;
    goǃ(Ꮡc.run);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡc.DerefOrNull().runningMu.Unlock(); ᒐ.Run(); } }

internal static void Run⁔(/*this*/ ж<Cron> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.runningMu.Lock();
    if (c.running) {
        c.runningMu.Unlock();
        return;
    }
    c.running = true;
    c.runningMu.Unlock();
    Ꮡc.run();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object nowˢ = (@string)"now"u8;
internal static readonly object entryˢ = (@string)"entry"u8;
internal static readonly object nextˢ = (@string)"next"u8;

internal static void run⁔(/*this*/ ж<Cron> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.logger.Info("start");

    var now = c.now();
    foreach (var (_, entry) in range(c.entries)) {
        entry.Next = entry.Schedule.Next(now);
        c.logger.Info("schedule", nowˢ, now, entryˢ, entry.ID, nextˢ, entry.Next);
    }

    for (;;) {
        sort.Sort((byTime)c.entries);

        ж<time.Timer> timer = default;
        if (len(c.entries) == 0 || c.entries[0].Next.IsZero()) {
            timer = time.NewTimer((time.Duration)(360000000000000000L));
        } else {
            timer = time.NewTimer(c.entries[0].Next.Sub(now));
        }

        for (;;) {
            var selᴛ2 = timer.C;
            var selᴛ3 = c.add;
            var selᴛ4 = c.snapshot;
            var selᴛ5 = c.stop;
            var selᴛ6 = c.remove;
            switch (select(ᐸꟷ(selᴛ2, ꓸꓸꓸ), ᐸꟷ(selᴛ3, ꓸꓸꓸ), ᐸꟷ(selᴛ4, ꓸꓸꓸ), ᐸꟷ(selᴛ5, ꓸꓸꓸ), ᐸꟷ(selᴛ6, ꓸꓸꓸ))) {
            case 0 when selᴛ2.ꟷᐳ(out now): {
                now = now.In(c.location);
                c.logger.Info("wake", nowˢ, now);

                foreach (var (_, e) in range(c.entries)) {
                    if (e.Next.After(now) || e.Next.IsZero()) {
                        break;
                    }
                    Ꮡc.startJob(e.WrappedJob);
                    e.Prev = e.Next;
                    e.Next = e.Schedule.Next(now);
                    c.logger.Info("run", nowˢ, now, entryˢ, e.ID, nextˢ, e.Next);
                }
                break;
            }
            case 1 when selᴛ3.ꟷᐳ(out var newEntry): {
                timer.Stop();
                now = c.now();
                newEntry.Next = newEntry.Schedule.Next(now);
                c.entries = append(c.entries, newEntry);
                c.logger.Info("added", nowˢ, now, entryˢ, newEntry.ID, nextˢ, newEntry.Next);
                break;
            }
            case 2 when selᴛ4.ꟷᐳ(out var replyChan): {
                replyChan.ᐸꟷ(c.entrySnapshot());
                continue;
                break;
            }
            case 3 when selᴛ5.ꟷᐳ(out _): {
                timer.Stop();
                c.logger.Info("stop");
                return;
            }
            case 4 when selᴛ6.ꟷᐳ(out var id): {
                timer.Stop();
                now = c.now();
                c.removeEntry(id);
                c.logger.Info("removed", entryˢ, id);
                break;
            }}

            break;
        }
    }
}

internal static partial void startJob⁔(/*this*/ ж<Cron> Ꮡc, Job j) {
    Ꮡc.ᏑjobWaiter.Add(1);
    goǃ([GoFunc("(*Cron).startJob.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡc.ᏑjobWaiter.Done, ref ᒐ);
        j.Run();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
}

internal static time.Time now⁔(/*this*/ ref Cron c) {
    return time.Now().In(c.location);
}

internal static partial context.Context Stop⁔(/*this*/ ж<Cron> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.runningMu.Lock();
    /* defer c.runningMu.Unlock() */ ᒐd1 = true;
    if (c.running) {
        c.stop.ᐸꟷ(new EmptyStruct());
        c.running = false;
    }
    var (ctx, cancel) = context.WithCancel(context.Background());
    var cancelʗ1 = cancel;
    goǃ([GoFunc("(*Cron).Stop.func1")] () => {
        Ꮡc.ᏑjobWaiter.Wait();
        cancelʗ1();
    });
    return ctx;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().runningMu.Unlock(); ᒐ.Run(); } }

internal static slice<Entry> entrySnapshot⁔(/*this*/ ref Cron c) {
    slice<Entry> entries = new slice<Entry>(len(c.entries));
    foreach (var (i, e) in range(c.entries)) {
        entries[i] = e.Value;
    }
    return entries;
}

internal static void removeEntry⁔(/*this*/ ref Cron c, EntryID id) {
    slice<ж<Entry>> entries = default;
    foreach (var (_, e) in range(c.entries)) {
        if (e.ID != id) {
            entries = append(entries, e);
        }
    }
    c.entries = entries;
}

} // end cron_package
