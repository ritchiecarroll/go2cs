// Copyright (c) 2016 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

namespace go.go.uber.org.zap.@internal;

using flag = flag_package;
using fmt = fmt_package;
using io = io_package;
using log = log_package;
using os = os_package;
using exec = global::go.os.exec_package;
using sort = sort_package;
using strconv = strconv_package;
using strings = strings_package;
using template = text.template_package;
using time = time_package;
using global::go.os;
using text;

partial class main_package {

[GoLazy] partial class lazyᴛlibraryNameToMarkdownName { internal static map<@string, @string> libraryNameToMarkdownName = new map<@string, @string>{
    ["Zap"] = ":zap: zap",
    ["Zap.Sugar"] = ":zap: zap (sugared)",
    ["stdlib.Println"] = "standard library",
    ["sirupsen/logrus"] = "logrus",
    ["go-kit/kit/log"] = "go-kit",
    ["inconshreveable/log15"] = "log15",
    ["apex/log"] = "apex/log",
    ["rs/zerolog"] = "zerolog",
    ["slog"] = "slog",
    ["slog.LogAttrs"] = "slog (LogAttrs)"
}; }

internal static void main() {
    flag.Parse();
    var err = @do(); if (err != nil) {
        log.Fatal(err);
    }
}

internal static error @do() {
    var (tmplData, err) = getTmplData();
    if (err != nil) {
        return err;
    }
    (var data, err) = io.ReadAll(new os_FileжReader(os.Stdin));
    if (err != nil) {
        return err;
    }
    (var t, err) = template.New("tmpl").Parse((@string)data);
    if (err != nil) {
        return err;
    }
    return t.Execute(new os.FileжWriter(os.Stdout), tmplData.OrTypedNil());
}

internal static (ж<tmplData>, error) getTmplData() {
    var tmplData = Ꮡ(new tmplData());
    var (rows, err) = getBenchmarkRows("BenchmarkAddingFields");
    if (err != nil) {
        return (default, err);
    }
    tmplData.BenchmarkAddingFields = rows;
    (rows, err) = getBenchmarkRows("BenchmarkAccumulatedContext");
    if (err != nil) {
        return (default, err);
    }
    tmplData.BenchmarkAccumulatedContext = rows;
    (rows, err) = getBenchmarkRows("BenchmarkWithoutFields");
    if (err != nil) {
        return (default, err);
    }
    tmplData.BenchmarkWithoutFields = rows;
    return (tmplData, default);
}

internal static (@string, error) getBenchmarkRows(@string benchmarkName) {
    var rowsᴷ = new stackAppend<@string>();

    var (benchmarkOutput, err) = getBenchmarkOutput(benchmarkName);
    if (err != nil) {
        return ("", err);
    }

    (var baseline, err) = getBenchmarkRow(benchmarkOutput, benchmarkName, "Zap", nil);
    if (err != nil) {
        return ("", err);
    }

    slice<ж<benchmarkRow>> benchmarkRows = default;
    foreach (var (libraryName, _) in libraryNameToMarkdownName) {
        var (benchmarkRow, errΔ1) = getBenchmarkRow(
            benchmarkOutput, benchmarkName, libraryName, baseline);
        if (errΔ1 != nil) {
            return ("", errΔ1);
        }
        if (benchmarkRow == nil) {
            continue;
        }
        benchmarkRows = append(benchmarkRows, benchmarkRow);
    }
    sort.Sort((benchmarkRowsByTime)benchmarkRows);
    var rows = slice<@string>([
        "| Package | Time | Time % to zap | Objects Allocated |",
        "| :------ | :--: | :-----------: | :---------------: |"
    ]);
    foreach (var (_, benchmarkRow) in range(benchmarkRows)) {
        rows = append(rowsᴷ, rows, benchmarkRow.String());
    }
    return (strings.Join(rows, "\n"), default);
}

internal static (ж<benchmarkRow>, error) getBenchmarkRow(slice<@string> input, @string benchmarkName, @string libraryName, ж<benchmarkRow> Ꮡbaseline) {
    ref var baseline = ref Ꮡbaseline.DerefOrNull();

    var (line, err) = findUniqueSubstring(input, fmt.Sprintf("%s/%s-"u8, benchmarkName, libraryName));
    if (err != nil) {
        return (default, err);
    }
    if (line == ""u8) {
        return (default, default);
    }
    var split = strings.Split(line, "\t");
    if (len(split) < 5) {
        return (default, fmt.Errorf("unknown benchmark line: %s"u8, line));
    }
    ref var duration = ref heap<time.Duration>(out var Ꮡduration);
    (duration, err) = time.ParseDuration(strings.ReplaceAll(strings.TrimSuffix(strings.TrimSpace(split[2]), "/op"), " ", ""));
    if (err != nil) {
        return (default, err);
    }
    ref var allocatedBytes = ref heap<nint>(out var ᏑallocatedBytes);
    (allocatedBytes, err) = strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(split[3]), " B/op"));
    if (err != nil) {
        return (default, err);
    }
    ref var allocatedObjects = ref heap<nint>(out var ᏑallocatedObjects);
    (allocatedObjects, err) = strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(split[4]), " allocs/op"));
    if (err != nil) {
        return (default, err);
    }
    var r = Ꮡ(new benchmarkRow(
        Name: libraryNameToMarkdownName[libraryName],
        Time: duration,
        AllocatedBytes: allocatedBytes,
        AllocatedObjects: allocatedObjects
    ));

    if (Ꮡbaseline != nil) {
        r.ZapTime = baseline.Time;
        r.ZapAllocatedBytes = baseline.AllocatedBytes;
        r.ZapAllocatedObjects = baseline.AllocatedObjects;
    }

    return (r, default);
}

internal static (@string, error) findUniqueSubstring(slice<@string> input, @string substring) {
    @string output = default;
    foreach (var (_, line) in range(input)) {
        if (strings.Contains(line, substring)) {
            if (output != ""u8) {
                return ("", fmt.Errorf("input has duplicate substring %s"u8, substring));
            }
            output = line;
        }
    }
    return (output, default);
}

internal static (slice<@string>, error) getBenchmarkOutput(@string benchmarkName) {
    var cmd = exec.Command("go", "test", fmt.Sprintf("-bench=%s"u8, benchmarkName), "-benchmem");
    cmd.Dir = "benchmarks";
    var (output, err) = cmd.CombinedOutput();
    if (err != nil) {
        return (default, fmt.Errorf("error running 'go test -bench=%q': %v\n%s"u8, benchmarkName, err, (@string)output));
    }
    return (strings.Split((@string)output, "\n"), default);
}

partial struct tmplData {
    public @string BenchmarkAddingFields;
    public @string BenchmarkAccumulatedContext;
    public @string BenchmarkWithoutFields;
}

partial struct benchmarkRow {
    public @string Name;
    public time.Duration Time;
    public nint AllocatedBytes;
    public nint AllocatedObjects;
    public time.Duration ZapTime;
    public nint ZapAllocatedBytes;
    public nint ZapAllocatedObjects;
}

internal static @string String(this ref benchmarkRow b) {
    [GoFunc("(*benchmarkRow).String.func1")] @string pct(int64 val, int64 baseline) => fmt.Sprintf(
            "%+0.f%%"u8,
            (((float64)val / (float64)baseline) * 100D) - 100D);
    var t = b.Time.Nanoseconds();
    @string tp = pct(t, b.ZapTime.Nanoseconds());

    return fmt.Sprintf(
        "| %s | %d ns/op | %s | %d allocs/op"u8, b.Name,
        t, tp, b.AllocatedObjects);
}

partial struct benchmarkRowsByTime /*[]ж<benchmarkRow>*/;

internal static nint Len(this benchmarkRowsByTime b) { return len(b); }
internal static void Swap(this benchmarkRowsByTime b, nint i, nint j) { (b[i], b[j]) = (b[j], b[i]); }
internal static bool Less(this benchmarkRowsByTime b, nint i, nint j) {
    var (left, right) = (b[i], b[j]);
    var (leftZap, rightZap) = (strings.Contains(left.Name, "zap"), strings.Contains(right.Name, "zap"));

    if (leftZap == rightZap) {
        return left.Time.Nanoseconds() < right.Time.Nanoseconds();
    }
    return leftZap;
}

} // end main_package
