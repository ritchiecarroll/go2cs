// The playground's page. It follows the Tour of go2cs (src/tour/web/app.js): the same stages, states and words.
//
// An example needs no server. Its file (examples/<name>.json) holds the C# and a run of both programs, which plays
// back with the times it had. Only an edited program asks the server: Convert prepares it, and Run starts both
// programs at once, preparing first if that is still to do. Nothing polls: an open page costs nothing.
(() => {
  "use strict";

  const $ = selector => document.querySelector(selector);
  const workspace = $("#workspace");
  const divider = $("#column-divider");
  const editor = $("#go-source");
  const editorView = $("#go-view code");
  const gutter = $("#gutter");
  const exampleSelect = $("#example-select");
  const convertButton = $("#convert-button");
  const runButton = $("#run-button");
  const goRunButton = $("#go-run-button");
  const syncRun = $("#sync-run");
  const conversionStatus = $("#conversion-status");
  const goStatus = $("#go-status");
  const outputTabs = $("#output-tabs");
  const twins = $("#twins");
  const goTab = $("#go-output-tabs [data-output]");
  // Where the server is: beside the page, or at the address site.sh wrote into it.
  const server = $("meta[name=playground-server]").content;
  const outputStdout = "stdout";
  const outputStderr = "stderr";
  const outputSystem = "system";

  const refusals = {
    day: "Today's computing time is used up. The examples still run, and tomorrow (UTC) your own programs will too.",
    visitor: "You have used this hour's share of computing time. The examples still run.",
    busy: "The playground is busy. Try again in a moment."
  };
  const noServer = "The playground does not answer. The examples still run.";
  const sourceChanged = "Go source changed";
  const outdated = "The Go program has changed. Press Convert, or Run on the Go side.";

  let example = null;        // the example on show: { name, title, source, prepare, run }
  let prepared = "";         // the source the .NET side was made from, once it is built
  let shown = "";            // the source the C# on show belongs to
  let statusBefore = "";     // what the C# side's status said before the source changed
  let converting = null;     // { controller } of a Convert under way
  let running = null;        // { controller, sides } of a run under way
  let activeOutput = "transpile";
  let awake = false;
  let closed = "";           // why the server takes no program, once it has said so or did not answer
  let generatedScroll = 0;   // where the tree of generated files was left

  const stages = {
    go: idle("Press Run to see what the program prints."),
    transpile: idle(""),
    build: idle(""),
    cs: idle("")
  };

  function idle(message) {
    return { status: "idle", segments: [{ kind: outputStdout, text: message }], millis: 0 };
  }

  function tagged(status, kind, text, millis = 0) {
    return { status, segments: [{ kind, text }], millis };
  }

  // ---- Source ------------------------------------------------------------------------------------------------

  const stale = () => editor.value !== shown;

  function setSource(text) {
    editor.value = text;
    drawSource();
  }

  function drawSource() {
    // The last line needs a character, or the text would be one line shorter than the field.
    editorView.innerHTML = highlightGo(editor.value) + "\n";
    const lines = editor.value.split("\n").length;
    if (gutter.childElementCount || gutter.dataset.lines !== String(lines)) {
      gutter.dataset.lines = lines;
      gutter.textContent = Array.from({ length: lines }, (_, i) => i + 1).join("\n");
    }
  }

  async function loadExamples() {
    try {
      const list = await (await fetch("examples/index.json")).json();
      exampleSelect.replaceChildren(...list.map(entry => new Option(entry.title, entry.name)));
      const wanted = decodeURIComponent(location.hash.slice(1));
      if (list.some(entry => entry.name === wanted)) exampleSelect.value = wanted;
      await loadExample(exampleSelect.value);
    } catch {
      conversionStatus.textContent = "The examples did not load. Reload the page to try again.";
    }
  }

  async function loadExample(name) {
    stop();
    const loaded = await fetchExample(name);
    if (exampleSelect.value !== name) return;
    example = loaded;
    history.replaceState(null, "", `#${name}`);
    setSource(example.source);
    $("#editor").scrollTo(0, 0);
    selectSourceView("code");
    showExample();
    offerTwins();
  }

  // An example has one file for each way its goroutines can run.
  async function fetchExample(name) {
    return (await fetch(`examples/${name}${twins.checked ? "-twins" : ""}.json`)).json();
  }

  // The same program built the other way: an example has that in its file, an edited one is built again.
  async function switchTwins() {
    stop();
    updateButtons();
    const name = exampleSelect.value;
    const wanted = twins.checked;
    const loaded = await fetchExample(name);
    if (exampleSelect.value !== name || twins.checked !== wanted) return;
    const edited = editor.value !== example.source;
    example = loaded;
    if (!edited) {
      showExample();
    } else if (shown) {
      shown = prepared = "\0";
      convert();
    }
  }

  // The example's own C# and builds, as its file has them.
  function showExample() {
    goStatus.textContent = "Edit it, or press Run";
    stages.go = idle("Press Run to see what the program prints.");
    for (const event of example.prepare) receive(event);
    settle(example.source);
  }

  function changed() {
    drawSource();
    wake();
    if (running) stop();
    if (converting) stop();
    if (example && editor.value === example.source) {
      showExample();
    } else if (stale()) {
      if (conversionStatus.textContent !== sourceChanged) statusBefore = conversionStatus.textContent;
      conversionStatus.textContent = sourceChanged;
    } else if (conversionStatus.textContent === sourceChanged) {
      conversionStatus.textContent = statusBefore;
    }
    updateButtons();
    render();
  }

  // The server may be asleep, and the first change to a program says that it will be needed soon.
  async function wake() {
    if (awake) return;
    awake = true;
    setConnection("", "Waking the playground...");
    try {
      const health = await (await fetch(`${server}api/health`)).json();
      if (health.open) setConnection("online", `Playground connected: go2cs ${health.release}, Go ${health.go}`);
      else setConnection("offline", refusals.day);
    } catch {
      awake = false;
      setConnection("offline", noServer);
    }
  }

  function setConnection(state, text) {
    if (state) closed = state === "offline" && text !== refusals.busy ? text : "";
    render();
    $("#connection-dot").className = state;
    $("#connection-label").textContent = text;
  }

  // ---- The server's events, live or from a record ---------------------------------------------------------------

  function receive(event) {
    switch (event.type) {
    case "gobuild":
      if (!event.ok) {
        stages.go = tagged("failed", outputStderr, event.text, event.millis);
        stages.go.segments.unshift({ kind: outputSystem, text: missingPackages(event.text) }, commandOf(event));
        goStatus.textContent = "Go does not build this program";
        stages.transpile = tagged("skipped", outputSystem, "Not converted: the Go program does not build.");
        stages.build = tagged("skipped", outputSystem, "Nothing to build.");
        stages.cs = tagged("skipped", outputSystem, "Nothing to run.");
        conversionStatus.textContent = "Not converted";
        selectOutput("transpile");
      }
      break;
    case "converted":
      stages.transpile = tagged(event.ok ? "passed" : "failed", event.ok ? outputStdout : outputStderr, event.text || "", event.millis);
      stages.transpile.segments.unshift(commandOf(event));
      if (event.ok) {
        $("#code-view code").innerHTML = highlightCSharp(event.csharp);
        $("#package-info-view code").innerHTML = highlightCSharp(event.packageInfo || "");
        $("#project-view code").innerHTML = highlightXML(event.project || "");
        stages.build = tagged("running", outputStdout, "Building generated .NET project...");
        conversionStatus.textContent = "Converted";
        follow("transpile", "build");
      } else {
        conversionStatus.textContent = "Transpile failed";
        stages.build = tagged("skipped", outputSystem, "Nothing to build.");
        stages.cs = tagged("skipped", outputSystem, "Nothing to run.");
        selectOutput("transpile");
      }
      break;
    case "built":
      stages.build = tagged(event.ok ? "passed" : "failed", event.ok ? outputStdout : outputStderr,
        event.ok ? builtText(event) : event.text, event.millis);
      stages.build.segments.unshift(commandOf(event), { kind: outputStdout, text: event.inputs ? `  ${event.inputs}\n` : "" });
      drawGenerated(event.generated || []);
      if (!event.ok && twins.checked) {
        stages.build.segments.push({ kind: outputSystem, text: "\n\nAsync twins are experimental, and not every program builds with them. Untick Async twins to run this one." });
      }
      if (event.ok) {
        stages.cs = idle("Built and ready: press Run to see the .NET output.");
        follow("build", "cs");
      } else {
        conversionStatus.textContent = "Build failed";
        stages.cs = tagged("skipped", outputSystem, "Run was not started because the build failed.");
        selectOutput("build");
      }
      break;
    case "out":
      append(stages[event.side], event.kind, event.text);
      break;
    case "exit":
      exited(event);
      break;
    case "failed": {
      const text = refusals[event.error] || event.error;
      for (const id of ["transpile", "build", "cs", "go"]) {
        if (stages[id].status === "running") stages[id] = tagged("failed", outputSystem, text);
      }
      conversionStatus.textContent = event.error in refusals ? "The playground is at a limit" : "Conversion failed";
      if (event.error in refusals) setConnection("offline", text);
      break;
    }
    }
    render();
  }

  // The command behind an output, as a terminal would show it. A server older than this page does not say it.
  function commandOf(event) {
    return { kind: outputSystem, text: event.command ? `$ ${event.command}\n` : "" };
  }

  // The C# compiler prints warnings and errors, and nothing if there are none.
  function builtText(event) {
    const files = event.generated?.length || 0;
    const printed = event.text ? `${event.text}\n` : "";
    const warnings = new Set(printed.match(/^.*\bwarning [A-Z]+\d+: .*$/gm)).size;
    return (files ? `  ${files} file${files === 1 ? "" : "s"} from go2cs's source generators (Generated Code)\n` : "") +
      `${printed}\nBuild succeeded${twins.checked ? ", with async twins" : ""}.\n    ${warnings} Warning(s)\n    0 Error(s)\n\n` +
      "To save time, the playground calls the C# compiler directly. On your computer, run dotnet build in the project's folder.";
  }

  // Go names the folder of a standard package it does not have, or has only as an experiment, and says no more.
  // The reason goes above Go's own words, which can be long.
  function missingPackages(text) {
    const others = [...(text || "").matchAll(/no required module provides package ([^\s;]+)/g)];
    if (others.length) {
      const names = [...new Set(others.map(match => match[1]))].join(", ");
      return `The playground has Go's standard library only, not ${names}.\n\n`;
    }
    const missing = [...(text || "").matchAll(/(?:exclude all Go files in |is not in std \()\S*\/go(\d+\.\d+)[^/\s]*\/src\/([^\s)]+)/g)];
    if (!missing.length) return "";
    const names = [...new Set(missing.map(match => match[2]))].join(", ");
    return `The playground runs Go ${missing[0][1]}, which does not include ${names}. A newer version of Go may be needed.\n\n`;
  }

  // Once a source is built, the .NET side is its own until the source changes.
  function settle(source) {
    shown = source;
    prepared = stages.build.status === "passed" ? source : "";
    updateButtons();
    render();
  }

  // Consecutive writes of one stream are one segment, so a picture that arrives in pieces is whole again. The
  // character \f clears the screen, as on Go's playground.
  function append(stage, kind, text) {
    const clear = text.lastIndexOf("\f");
    if (clear >= 0) {
      stage.segments = [];
      text = text.slice(clear + 1);
    }
    const last = stage.segments[stage.segments.length - 1];
    if (last && last.kind === kind) last.text += text;
    else if (text) stage.segments.push({ kind, text });
  }

  function exited(event) {
    const stage = stages[event.side];
    const notice = event.note ? `Program exited: ${event.note}` : event.code ? `Program exited: exit status ${event.code}` : "Program exited.";
    stage.segments.push({ kind: outputSystem, text: (stage.segments.length ? "\n" : "") + notice });
    // A goroutine without twins is a thread, and threads are what runs out first.
    if (event.side === "cs" && !twins.checked && (/of memory/.test(event.note || "") ||
        stage.segments.some(s => s.kind === outputStderr && /OutOfMemoryException[\s\S]*Thread/.test(s.text)))) {
      stage.segments.push({ kind: outputSystem, text: "\n\nIf this program keeps thousands of goroutines waiting, tick Async twins and run it again." });
    }
    stage.status = event.note || event.code ? "failed" : "passed";
    stage.millis = event.at || 0;
    const how = event.note ? "stopped" : event.code ? `ended with exit status ${event.code}` : "completed";
    if (event.side === "go") goStatus.textContent = `Go run ${how}`;
    else conversionStatus.textContent = `.NET run ${how}`;
    if (running?.sides.length === 2 && running.sides.every(side => stages[side].status !== "running") && sameOutput()) {
      conversionStatus.textContent += " -- same output as Go";
    }
  }

  // A panic ends with a trace of files and addresses, which no two programs share.
  function sameOutput() {
    const text = id => ["stdout", "stderr"].map(kind =>
      stages[id].segments.filter(s => s.kind === kind).map(s => s.text).join("").split(/^goroutine \d+ \[/m)[0]).join("\0");
    return stages.go.status === stages.cs.status && text("go") === text("cs");
  }

  // ---- Convert and Run -----------------------------------------------------------------------------------------

  // Asks the server and hands on its events. A record starts with "saved": its programs play back.
  async function ask(path, source, controller) {
    const wasClosed = closed;
    closed = "";
    const query = new URLSearchParams(twins.checked ? { twins: "1" } : {});
    if (running?.sides.length === 1) query.set("side", running.sides[0]);
    const response = await fetch(`${server}${path}?${query}`, { method: "POST", body: source, signal: controller.signal });
    if (!(response.headers.get("Content-Type") || "").includes("ndjson")) throw new Error(noServer);
    const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
    const run = [];
    let saved = false;
    let rest = "";
    for (;;) {
      const { done, value } = await reader.read();
      const lines = (rest + (value || "")).split("\n");
      rest = lines.pop();
      for (const line of lines) {
        if (!line) continue;
        const event = JSON.parse(line);
        if (event.type === "saved") saved = true;
        else if (saved && event.at !== undefined) run.push(event);
        else receive(event);
      }
      if (done) break;
    }
    if (wasClosed && !closed) {
      awake = false;
      wake();
    }
    if (saved) await play(run, controller);
  }

  function play(events, controller) {
    return new Promise((resolve, reject) => {
      const start = performance.now();
      let next = 0;
      let timer = 0;
      const step = () => {
        while (next < events.length && (events[next].at || 0) <= performance.now() - start) receive(events[next++]);
        if (next === events.length) resolve();
        else timer = setTimeout(step, events[next].at - (performance.now() - start));
      };
      controller.signal.addEventListener("abort", () => {
        clearTimeout(timer);
        reject(new DOMException("Stopped", "AbortError"));
      }, { once: true });
      step();
    });
  }

  function beginConversion() {
    stages.transpile = tagged("running", outputStdout, "Transpiling Go to C#...");
    stages.build = idle("");
    stages.cs = idle("");
    drawGenerated(null);
    conversionStatus.textContent = "Converting...";
    selectOutput("transpile");
  }

  async function convert() {
    if (converting || running || !stale()) return;
    const work = converting = { controller: new AbortController() };
    const source = editor.value;
    stages.go = idle("Press Run to see what the program prints.");
    goStatus.textContent = "Edited";
    beginConversion();
    updateButtons();
    await attempt(work, () => ask("api/prepare", source, work.controller));
    if (converting !== work) return;
    converting = null;
    settle(source);
  }

  async function run(sides) {
    if (running || converting) return;
    const source = editor.value;
    const fresh = prepared === source;
    const work = running = { controller: new AbortController(), sides };
    if (!fresh) beginConversion();
    for (const side of sides) stages[side] = { status: "running", segments: [], millis: 0 };
    if (sides.includes("go")) goStatus.textContent = fresh ? "Running Go..." : "Building...";
    if (sides.includes("cs") && fresh) {
      conversionStatus.textContent = "Running .NET...";
      selectOutput("cs");
    }
    updateButtons();
    render();
    await attempt(work, () => {
      if (example && source === example.source) return play(example.run.filter(e => sides.includes(e.side)), work.controller);
      return ask("api/run", source, work.controller);
    });
    if (running !== work) return;
    running = null;
    settle(source);
  }

  // Runs one request. What was still going when it ends early is marked killed, or failed with the reason.
  async function attempt(work, request) {
    try {
      await request();
    } catch (error) {
      if (work !== running && work !== converting) return;
      const killed = error.name === "AbortError";
      for (const stage of Object.values(stages)) {
        if (stage.status !== "running") continue;
        stage.status = killed ? "killed" : "failed";
        stage.segments.push({ kind: outputSystem, text: (stage.segments.length ? "\n" : "") + (killed ? "Program exited: signal: killed" : noServer) });
      }
      if (!killed) {
        setConnection("offline", noServer);
        if (work.sides?.includes("go")) goStatus.textContent = "Not run";
        conversionStatus.textContent = "The playground does not answer";
      } else {
        if (work.sides?.includes("go")) goStatus.textContent = "Go process killed";
        conversionStatus.textContent = work.sides?.includes("cs") ? ".NET process killed" : conversionStatus.textContent;
      }
    }
    // A program that was to run and never started: its build failed, and the events have said why.
    for (const side of work.sides || []) {
      if (stages[side].status === "running") stages[side] = tagged("skipped", outputSystem, "Run was not started.");
    }
  }

  const kill = () => running?.controller.abort();

  // Leaves what is under way without a word: the program on show is another one now.
  function stop() {
    const work = running || converting;
    running = converting = null;
    work?.controller.abort();
    if (work) shown = prepared = "\0";
    if (stages.go.status === "running") {
      stages.go.status = "killed";
      goStatus.textContent = "Go process killed";
    }
  }

  async function formatSource() {
    try {
      const response = await fetch(`${server}api/format`, { method: "POST", body: editor.value });
      const text = await response.text();
      if (response.ok) {
        if (text !== editor.value) replaceAll(text);
        return;
      }
      stages.go = tagged("failed", outputStderr, text);
    } catch {
      stages.go = tagged("failed", outputSystem, noServer);
    }
    render();
  }

  // Goes through the editor's own undo history.
  function replaceAll(text) {
    editor.focus();
    editor.select();
    if (!document.execCommand("insertText", false, text)) setSource(text);
    editor.setSelectionRange(0, 0);
    changed();
  }

  // ---- Drawing -------------------------------------------------------------------------------------------------

  function updateButtons() {
    const busy = Boolean(running || converting);
    convertButton.disabled = busy || !stale();
    convertButton.textContent = converting ? "Converting..." : "Convert";
    for (const [button, side] of [[goRunButton, "go"], [runButton, "cs"]]) {
      const killing = Boolean(running?.sides.includes(side));
      button.disabled = !killing && (busy || !editor.value.trim() || (side === "cs" && prepared !== editor.value));
      button.textContent = killing ? "Kill" : "Run";
      button.classList.toggle("kill", killing);
    }
    const edited = Boolean(example) && editor.value !== example.source;
    $("#reset-button").disabled = !edited;
    if (example) $("#example-label").textContent = example.title + (edited ? " (edited)" : "");
  }

  function selectOutput(id) {
    activeOutput = id;
    render();
  }

  // The page moves on with the work, unless the reader has picked another tab.
  function follow(from, to) {
    if (activeOutput === from || running?.sides.includes("cs")) activeOutput = to;
    if (to === "build" || !running?.sides.includes("cs")) return;
    stages.cs = { status: "running", segments: [], millis: 0 };
    conversionStatus.textContent = "Running .NET...";
  }

  // What a side shows while the program is not the one its output belongs to: first that it has changed, or that
  // the server takes no program, and then the old output, without its mark.
  function asShown(stage) {
    if (!shown || !stale() || running || converting || (stage === stages.go && !closed)) return stage;
    const text = closed ? `${closed} Press Reset for this example's own program.` : outdated;
    const done = !["idle", "running"].includes(stage.status) && stage.segments.at(-1)?.text.trim() !== closed;
    const old = done ? [{ kind: outputSystem, text: "\n\n" }, ...stage.segments] : [];
    return { status: "idle", segments: [{ kind: outputSystem, text }, ...old], millis: stage.millis };
  }

  let drawing = 0;
  function render() {
    if (!drawing) drawing = requestAnimationFrame(draw);
  }

  function draw() {
    drawing = 0;
    for (const button of outputTabs.querySelectorAll("[data-output]")) {
      button.className = asShown(stages[button.dataset.output]).status;
      button.setAttribute("aria-selected", String(button.dataset.output === activeOutput));
    }
    goTab.className = asShown(stages.go).status;
    drawStage(stages.go, $("#go-output"), $("#go-timing"), $("#go-scroll"));
    drawStage(stages[activeOutput], $("#output-view"), $("#output-timing"), $("#output-scroll"));
  }

  // Output is shown from its first line, on both sides, as in the Tour of go2cs. A reader who scrolls to the end
  // stays at the end while the program writes more.
  const inView = new Map();
  function drawStage(stage, view, timing, scroll) {
    const atEnd = scroll.scrollTop > 0 && scroll.scrollTop + scroll.clientHeight >= scroll.scrollHeight - 4;
    const now = asShown(stage);
    view.replaceChildren(...now.segments.map((segment, i) => {
      const span = document.createElement("span");
      span.className = `output-${segment.kind}`;
      const open = now.status === "running" && i === now.segments.length - 1;
      if (segment.kind === outputStdout) appendProgramOutput(span, segment.text, open);
      else span.textContent = segment.text;
      return span;
    }));
    timing.textContent = stage.millis ? seconds(stage) : "";
    explainTiming(timing, stage);
    const first = now === stage ? stage : stage.segments;   // that the program has changed is said in the first line
    if (inView.get(scroll) !== first) scroll.scrollTo(0, 0);
    else if (atEnd) scroll.scrollTop = scroll.scrollHeight;
    inView.set(scroll, first);
  }

  const seconds = stage => `${(stage.millis / 1000).toFixed(2)}s`;

  // ---- Notes on hover, focus or a tap: what a run's time means, what an example is, and what async twins are -----

  const tip = $("#tip");
  const tipLink = $("#tip-link");
  const twinsBox = $("#twins-box");
  const exampleWord = $("#example-word");
  let tipFor = null;
  let tipLeaves = 0;

  const aboutTiming = {
    go: "Go is usually faster than the converted C#. Much of Go's runtime and core library is emulated in C#, and for now matching Go's behavior has priority over speed.",
    cs: "Matching Go's speed is not a current goal of go2cs. Matching its behavior comes first, while keeping the C# visually close to the original Go."
  };

  // Only a finished run's time is explained: the Transpile and Build tabs show theirs in the same place.
  function explainTiming(timing, stage) {
    const explained = stage.millis > 0 && stage === stages[timing.dataset.side];
    timing.classList.toggle("explained", explained);
    timing.classList.toggle("faster", explained && faster() === timing.dataset.side);
    if (explained) {
      timing.tabIndex = 0;
      timing.setAttribute("aria-describedby", "tip-text");
    } else {
      timing.removeAttribute("tabindex");
      timing.removeAttribute("aria-describedby");
      if (tipFor === timing) hideTip();
    }
    if (tipFor === timing) showTimingTip(timing);
  }

  // Compares the two times as the page shows them, and only if both programs ran to their end.
  function faster() {
    const { go, cs } = stages;
    if (go.status !== "passed" || cs.status !== "passed" || !go.millis || !cs.millis) return "";
    const lead = parseFloat(seconds(cs)) - parseFloat(seconds(go));
    return lead > 0 ? "go" : lead < 0 ? "cs" : "";
  }

  function showTimingTip(timing) {
    if (!timing.classList.contains("explained")) return;
    showTip(timing, aboutTiming[timing.dataset.side] + (faster() === "cs" ? "\n\nFor this particular program, C# happens to be faster." : ""));
  }

  function showTwinsTip() {
    hideHint();
    const about = twinsBox.querySelector("a");
    showTip(twinsBox, $("#twins-about").textContent, { text: "Read about async twins", href: about.href });
  }

  function showExampleTip() {
    showTip(exampleWord, $("#examples-about").textContent, { text: "Read about the limits", href: "about.html" });
  }

  // A time's note is above it. One with a link is below, where the box has room.
  function showTip(anchor, text, link) {
    clearTimeout(tipLeaves);
    tipFor = anchor;
    $("#tip-text").textContent = text;
    tip.classList.toggle("with-link", Boolean(link));
    tipLink.hidden = !link;
    if (link) {
      tipLink.textContent = link.text;
      tipLink.href = link.href;
    }
    tip.hidden = false;
    const at = anchor.getBoundingClientRect();
    placeInWindow(tip, at.left + at.width / 2 - tip.offsetWidth / 2, link ? at.bottom + 8 : at.top - tip.offsetHeight - 8);
  }

  function placeInWindow(box, left, top) {
    box.style.left = `${Math.max(8, Math.min(left, document.documentElement.clientWidth - box.offsetWidth - 8))}px`;
    box.style.top = `${Math.max(8, top)}px`;
  }

  function hideTip() {
    clearTimeout(tipLeaves);
    tipFor = null;
    tip.hidden = true;
  }

  // A mouse that leaves has a moment to reach the note, which may have a link.
  function leaveTip(event) {
    if (event.pointerType !== "mouse") return;
    if (!tip.classList.contains("with-link")) return hideTip();
    clearTimeout(tipLeaves);
    tipLeaves = setTimeout(hideTip, 300);
  }

  for (const timing of document.querySelectorAll(".output-timing")) {
    timing.addEventListener("pointerenter", () => showTimingTip(timing));
    timing.addEventListener("pointerleave", leaveTip);
    timing.addEventListener("click", () => showTimingTip(timing));
    timing.addEventListener("focus", () => showTimingTip(timing));
    timing.addEventListener("blur", hideTip);
  }
  twinsBox.addEventListener("pointerenter", showTwinsTip);
  twinsBox.addEventListener("pointerleave", leaveTip);
  twinsBox.addEventListener("focusin", event => { if (event.target.matches(":focus-visible")) showTwinsTip(); });
  twinsBox.addEventListener("focusout", event => { if (!tip.contains(event.relatedTarget)) hideTip(); });
  exampleWord.addEventListener("pointerenter", showExampleTip);
  exampleWord.addEventListener("pointerleave", leaveTip);
  exampleWord.addEventListener("click", showExampleTip);
  $("#example-select").addEventListener("change", hideTip);
  tip.addEventListener("pointerenter", () => clearTimeout(tipLeaves));
  tip.addEventListener("pointerleave", leaveTip);
  document.addEventListener("pointerdown", event => { if (!event.target.closest(".output-timing, #example-word, #twins-box, #tip")) hideTip(); });
  document.addEventListener("keydown", event => { if (event.key === "Escape") hideTip(); });
  window.addEventListener("resize", hideTip);
  window.addEventListener("scroll", hideTip);

  // ---- A hint for the examples that async twins make faster ------------------------------------------------------

  const hint = $("#twins-hint");
  const hints = { pi: "This program starts 5,000 goroutines. Tick Async twins to run its C# much faster." };
  let hintEnds = 0;
  // On a phone the box may be further down the page, so the hint waits until it can be seen.
  const boxSeen = new IntersectionObserver(entries => { if (entries.at(-1).isIntersecting) showHint(); }, { threshold: 1 });

  function offerTwins() {
    hideHint();
    if (hints[example.name] && !twins.checked) boxSeen.observe(twins);
  }

  function showHint() {
    boxSeen.disconnect();
    hint.querySelector("span").textContent = hints[example.name];
    hint.hidden = false;
    placeHint();
    hintEnds = setTimeout(hideHint, 20000);
  }

  // The arrow ends at the box, and leaves the hint near its middle.
  function placeHint() {
    if (hint.hidden) return;
    const arrow = hint.querySelector("svg");
    const at = twins.getBoundingClientRect();
    const end = at.left + at.width / 2;
    placeInWindow(hint, end - hint.offsetWidth / 2 - 30, Math.round(at.bottom + 42));
    arrow.style.left = `${end - 35 - hint.clientLeft - hint.getBoundingClientRect().left}px`;
  }

  function hideHint() {
    clearTimeout(hintEnds);
    boxSeen.disconnect();
    hint.hidden = true;
  }

  window.addEventListener("resize", placeHint);
  window.addEventListener("scroll", placeHint);

  // golang.org/x/tour/pic writes a picture as a single base64 PNG line prefixed
  // with IMAGE:, which the Tour renders as a picture rather than as text.
  // Everything the program prints around such a line stays ordinary output.
  // The line's own newline goes with it, as the Tour drops that whole write.
  // While the program runs, a line that may still become a picture is held back: open says so.
  function appendProgramOutput(target, text, open) {
    if (open) text = text.replace(/^IMAGE:[A-Za-z0-9+/=]*$(?![\s\S])/m, "");
    const imageLine = /^IMAGE:([A-Za-z0-9+/]+={0,2})[^\S\n]*\n?/gm;
    let index = 0;
    for (const match of text.matchAll(imageLine)) {
      const image = programImage(match[1]);
      if (!image) continue;
      target.append(document.createTextNode(text.slice(index, match.index)), image);
      index = match.index + match[0].length;
    }
    target.append(document.createTextNode(text.slice(index)));
  }

  function programImage(payload) {
    let decoded;
    try {
      decoded = atob(payload);
    } catch {
      // A line the program wrote itself, not a picture. Leave it readable.
      return null;
    }
    // Only a complete PNG becomes a picture, so an unrelated or partial payload
    // stays readable as text rather than rendering as a broken image.
    if (!decoded.startsWith("\x89PNG\r\n\x1a\n") || !decoded.endsWith("IEND\xae\x42\x60\x82")) return null;
    const image = document.createElement("img");
    image.src = `data:image/png;base64,${payload}`;
    image.alt = "Picture written by the program";
    return image;
  }

  function highlightCSharp(source) {
    const keywords = new Set([
      "abstract", "as", "base", "bool", "break", "byte", "case", "catch", "char", "class",
      "const", "continue", "decimal", "default", "delegate", "do", "double", "else", "enum",
      "event", "explicit", "extern", "false", "finally", "fixed", "float", "for", "foreach",
      "goto", "if", "implicit", "in", "int", "interface", "internal", "is", "lock", "long",
      "namespace", "new", "null", "object", "operator", "out", "override", "params", "partial",
      "private", "protected", "public", "readonly", "ref", "return", "sbyte", "sealed", "short",
      "sizeof", "stackalloc", "static", "string", "struct", "switch", "this", "throw", "true",
      "try", "typeof", "uint", "ulong", "unchecked", "unsafe", "ushort", "using", "var", "virtual",
      "void", "volatile", "while"
    ]);
    // Keep CR out of line-comment tokens so highlighted CRLF remains one
    // line break when HTML normalizes text across span boundaries.
    const token = /\/\/[^\r\n]*|\/\*[\s\S]*?\*\/|@"(?:""|[^"])*"|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])+'|\b0[xX]\w+|\b\d(?:[eE][+-](?=\d)|\w|\.(?=\d))*|\b[A-Za-z_@][A-Za-z0-9_@]*\b/g;
    let result = "";
    let index = 0;
    for (const match of source.matchAll(token)) {
      result += escapeHTML(source.slice(index, match.index));
      const value = match[0];
      let kind = "";
      if (value.startsWith("//") || value.startsWith("/*")) kind = "comment";
      else if (value.startsWith('"') || value.startsWith('@"') || value.startsWith("'")) kind = "string";
      else if (/^\d/.test(value)) kind = "number";
      else if (keywords.has(value)) kind = "keyword";
      else if (/^[A-Z]/.test(value)) kind = "type";
      result += kind ? `<span class="tok-${kind}">${escapeHTML(value)}</span>` : escapeHTML(value);
      index = match.index + value.length;
    }
    return result + escapeHTML(source.slice(index));
  }

  function highlightXML(source) {
    const token = /<!--[\s\S]*?-->|<\/?[A-Za-z][^>]*>/g;
    let result = "";
    let index = 0;
    for (const match of source.matchAll(token)) {
      result += escapeHTML(source.slice(index, match.index));
      const kind = match[0].startsWith("<!--") ? "comment" : "xml";
      result += `<span class="tok-${kind}">${escapeHTML(match[0])}</span>`;
      index = match.index + match[0].length;
    }
    return result + escapeHTML(source.slice(index));
  }

  function escapeHTML(value) {
    return value.replace(/[&<>"']/g, character => ({
      "&": "&amp;",
      "<": "&lt;",
      ">": "&gt;",
      '"': "&quot;",
      "'": "&#39;"
    })[character]);
  }

  // ---- Generated Code tab ----------------------------------------------------------------------------------------
  // As in the tour: the whole folder as one tree, and a viewer that a file opens in, whose Back returns to the tree.

  function drawGenerated(files) {
    generatedScroll = 0;
    if (!files) return showGenerated("The generated code appears here when the conversion's build finishes.");
    if (!files.length) return showGenerated("This conversion's build wrote no generated C#.");
    const root = [];
    for (const file of [...files].sort((a, b) => (a.path < b.path ? -1 : 1))) {
      let level = root;
      const names = file.path.split("/");
      const name = names.pop();
      names.forEach((folder, i) => {
        let entry = level.find(e => e.kind === "dir" && e.name === folder);
        if (!entry) level.push(entry = { kind: "dir", name: folder, path: names.slice(0, i + 1).join("/"), children: [] });
        level = entry.children;
      });
      level.push({ kind: "file", name, path: file.path, text: file.text, size: new Blob([file.text]).size });
    }
    renderGeneratedTree(root);
    showGenerated();
  }

  function openGeneratedFile(entry) {
    generatedScroll = $("#generated-list").scrollTop;
    $("#generated-file code").innerHTML = highlightCSharp(entry.text);
    showGenerated("", entry.path);
    $("#generated-file").scrollTo(0, 0);
  }

  // Shows a message, or the open file, or the tree.
  function showGenerated(message = "", path = "") {
    const folders = path.split("/");
    $("#generated-path").textContent = path ? folders.pop() : "Generated code";
    $("#generated-path").title = path;
    $("#generated-folder").textContent = path ? folders.join(" / ") : "";
    $("#generated-back").disabled = !path;
    $("#generated-message").textContent = message;
    $("#generated-message").hidden = !message;
    $("#generated-file").hidden = !path;
    $("#generated-list").hidden = Boolean(message || path);
    if (!message && !path) $("#generated-list").scrollTop = generatedScroll;
  }

  // One tree, drawn once per conversion: a folder is a label, never a link, and a chain of folders that each hold
  // only one folder is drawn as one row ("go2cs-gen / go2cs.RecvGenerator"), so the depth shows without being
  // walked. Each file is a link to the viewer.
  function renderGeneratedTree(entries) {
    $("#generated-list").replaceChildren(...entries.map(generatedTreeItem));
  }

  function generatedTreeItem(entry) {
    const item = document.createElement("li");
    if (entry.kind === "dir") {
      const names = [entry.label || entry.name];
      let folder = entry;
      while (folder.children?.length === 1 && folder.children[0].kind === "dir") {
        folder = folder.children[0];
        names.push(folder.name);
      }
      const row = document.createElement("div");
      row.className = "generated-entry generated-entry-dir";
      row.title = folder.path;
      const name = document.createElement("span");
      name.className = "generated-entry-name";
      name.textContent = names.join(" / ");
      row.append(name);
      const children = document.createElement("ul");
      children.className = "generated-tree";
      children.replaceChildren(...(folder.children || []).map(generatedTreeItem));
      item.append(row, children);
      return item;
    }
    const button = document.createElement("button");
    button.type = "button";
    button.className = "generated-entry generated-entry-file";
    button.title = entry.path;
    const name = document.createElement("span");
    name.className = "generated-entry-name";
    name.textContent = entry.name;
    const detail = document.createElement("span");
    detail.className = "generated-entry-detail";
    detail.textContent = formatBytes(entry.size || 0);
    button.append(name, detail);
    button.addEventListener("click", () => openGeneratedFile(entry));
    item.append(button);
    return item;
  }

  function formatBytes(size) {
    return size < 1024 ? `${size} B` : `${(size / 1024).toFixed(1)} KB`;
  }

  function highlightGo(source) {
    const keywords = new Set(("any bool break byte case chan comparable complex128 complex64 const continue default defer else error " +
      "fallthrough false float32 float64 for func go goto if import int int16 int32 int64 int8 interface iota map nil package range " +
      "return rune select string struct switch true type uint uint16 uint32 uint64 uint8 uintptr var").split(" "));
    const token = /\/\/[^\n]*|\/\*[\s\S]*?(?:\*\/|$)|`[^`]*(?:`|$)|"(?:\\.|[^"\\\n])*"?|'(?:\\.|[^'\\\n])+'|\b\d[\w.]*|[\p{L}_][\p{L}\p{N}_]*/gu;
    let result = "";
    let index = 0;
    for (const match of source.matchAll(token)) {
      result += escapeHTML(source.slice(index, match.index));
      const value = match[0];
      let kind = "";
      if (value.startsWith("//") || value.startsWith("/*")) kind = "comment";
      else if (/^["'`]/.test(value)) kind = "string";
      else if (/^\d/.test(value)) kind = "number";
      else if (keywords.has(value)) kind = "keyword";
      result += kind ? `<span class="tok-${kind}">${escapeHTML(value)}</span>` : escapeHTML(value);
      index = match.index + value.length;
    }
    return result + escapeHTML(source.slice(index));
  }

  function selectSourceView(name) {
    for (const button of $("#source-tabs").querySelectorAll("[data-view]")) {
      const selected = button.dataset.view === name;
      button.setAttribute("aria-selected", String(selected));
      $(`#${button.dataset.view}-view`).hidden = !selected;
    }
  }

  function setDivider(percent) {
    const width = workspace.getBoundingClientRect().width;
    if (width < 900) return;
    const actual = Math.max(25, Math.min(75, percent));
    workspace.style.setProperty("--left-width", `calc(${actual}% - 4px)`);
    divider.setAttribute("aria-valuenow", String(Math.round(actual)));
  }

  // ---- Events --------------------------------------------------------------------------------------------------

  divider.addEventListener("pointerdown", event => {
    divider.setPointerCapture(event.pointerId);
    divider.classList.add("dragging");
  });
  divider.addEventListener("pointermove", event => {
    if (!divider.hasPointerCapture(event.pointerId)) return;
    const bounds = workspace.getBoundingClientRect();
    setDivider((event.clientX - bounds.left) / bounds.width * 100);
  });
  divider.addEventListener("pointerup", event => {
    divider.releasePointerCapture(event.pointerId);
    divider.classList.remove("dragging");
  });
  divider.addEventListener("keydown", event => {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
    event.preventDefault();
    setDivider(Number(divider.getAttribute("aria-valuenow")) + (event.key === "ArrowRight" ? 2 : -2));
  });

  // Tab writes a tab. After Escape it moves on, so the keyboard can leave the editor.
  let leaving = false;
  editor.addEventListener("keydown", event => {
    if (event.key === "Escape") {
      leaving = true;
    } else if (event.key === "Tab" && !leaving && !event.shiftKey) {
      event.preventDefault();
      document.execCommand("insertText", false, "\t");
    } else if (event.key === "Enter" && !event.shiftKey && !event.ctrlKey && !event.metaKey) {
      event.preventDefault();
      const line = editor.value.slice(0, editor.selectionStart).split("\n").pop();
      const indent = line.match(/^\t*/)[0] + (/[{(:]\s*$/.test(line) ? "\t" : "");
      document.execCommand("insertText", false, "\n" + indent);
    }
  });
  editor.addEventListener("focus", () => { leaving = false; });
  editor.addEventListener("input", changed);
  window.addEventListener("hashchange", () => {
    const name = decodeURIComponent(location.hash.slice(1));
    if (name === exampleSelect.value || ![...exampleSelect.options].some(option => option.value === name)) return;
    exampleSelect.value = name;
    loadExample(name);
  });
  exampleSelect.addEventListener("change", () => loadExample(exampleSelect.value));
  $("#reset-button").addEventListener("click", () => example && replaceAll(example.source));
  $("#format-button").addEventListener("click", formatSource);
  $("#source-tabs").addEventListener("click", event => {
    const button = event.target.closest("[data-view]");
    if (button) selectSourceView(button.dataset.view);
  });
  outputTabs.addEventListener("click", event => {
    const button = event.target.closest("[data-output]");
    if (button) selectOutput(button.dataset.output);
  });
  convertButton.addEventListener("click", convert);
  $("#generated-back").addEventListener("click", () => showGenerated());
  const runGo = () => (running ? kill() : run(syncRun.checked ? ["go", "cs"] : ["go"]));
  goRunButton.addEventListener("click", runGo);
  runButton.addEventListener("click", () => (running ? kill() : run(["cs"])));
  window.addEventListener("keydown", event => {
    if (event.key !== "Enter") return;
    if (event.ctrlKey || event.metaKey) {
      event.preventDefault();
      convert();
    } else if (event.shiftKey) {
      event.preventDefault();
      if (!running) runGo();
    }
  });

  // The theme and Run when Go runs are remembered where the browser allows it.
  const remember = (key, value) => { try { localStorage.setItem(key, value); } catch { /* for this page only */ } };
  const recall = key => { try { return localStorage.getItem(key); } catch { return null; } };
  syncRun.checked = recall("go2cs-run-with-go") !== "false";
  syncRun.addEventListener("change", () => remember("go2cs-run-with-go", String(syncRun.checked)));
  document.documentElement.dataset.theme = recall("go2cs-theme") === "light" ? "light" : "dark";
  $("#theme-button").addEventListener("click", () => {
    const theme = document.documentElement.dataset.theme === "light" ? "dark" : "light";
    document.documentElement.dataset.theme = theme;
    remember("go2cs-theme", theme);
  });

  twins.checked = recall("go2cs-async-twins") === "true";
  twins.addEventListener("change", () => {
    remember("go2cs-async-twins", String(twins.checked));
    hideHint();
    switchTwins();
  });

  updateButtons();
  loadExamples();
})();
