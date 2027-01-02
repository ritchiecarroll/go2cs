// Tests of the page's script (web/app.js) without a browser: TestPageScript runs this file with Node.js. The page's
// elements are small stand-ins, and a test answers the script's requests itself.
"use strict";

const assert = require("assert");
const fs = require("fs");
const path = require("path");
const vm = require("vm");

const script = fs.readFileSync(path.join(__dirname, "..", "web", "app.js"), "utf8");

class Element {
  constructor(tag = "div") {
    Object.assign(this, { tag, children: [], dataset: {}, style: { setProperty() {} }, attributes: {}, listeners: {} });
    Object.assign(this, { hidden: false, disabled: false, checked: false, className: "", value: "", text: "", options: [] });
    Object.assign(this, { scrollTop: 0, scrollLeft: 0, clientHeight: 100, clientWidth: 400, offsetWidth: 100, offsetHeight: 20 });
    const names = () => this.className.split(" ").filter(Boolean);
    this.classList = {
      contains: name => names().includes(name),
      toggle: (name, on) => { this.className = names().filter(n => n !== name).concat(on ? [name] : []).join(" "); },
      add: name => this.classList.toggle(name, true)
    };
  }
  get textContent() { return this.children.length ? this.children.map(child => child.textContent).join("") : this.text; }
  set textContent(value) { this.children = []; this.text = String(value); }
  get innerHTML() { return this.html || ""; }
  set innerHTML(value) { this.html = value; }
  // Every line is 24 pixels high, as on the page.
  get scrollHeight() { return Math.max(this.clientHeight, 24 * elements["#output-view"].textContent.split("\n").length); }
  append(...children) { for (const child of children) { child.parent = this; this.children.push(child); } }
  remove() { this.parent?.children.splice(this.parent.children.indexOf(this), 1); this.parent = null; }
  replaceChildren(...children) { this.children = children; this.text = ""; }
  querySelectorAll(selector) { return selector === "[data-output]" ? tabs : []; }
  setAttribute(name, value) { this.attributes[name] = value; }
  removeAttribute(name) { delete this.attributes[name]; }
  addEventListener(type, listener) { (this.listeners[type] = this.listeners[type] || []).push(listener); }
  dispatch(type, event = {}) { for (const listener of this.listeners[type] || []) listener({ preventDefault() {}, ...event }); }
  getBoundingClientRect() { return { left: 0, top: 0, width: 1200, height: 20 }; }
  contains(other) { return other === this; }
  closest() { return this; }
}

class TextNode {
  constructor(data) { this.data = data; }
  get textContent() { return this.data; }
}
TextNode.prototype.remove = Element.prototype.remove;

let elements, tabs, page, requests;

// A new page, whose server is a test: each request waits in requests until the test answers it.
function open() {
  elements = {};
  requests = [];
  tabs = ["transpile", "build", "run"].map(name => Object.assign(new Element("button"), { dataset: { output: name } }));
  const element = selector => (elements[selector] = elements[selector] || new Element());
  page = new Element();
  page.location = { origin: "http://tour" };
  const document = new Element();
  Object.assign(document, {
    documentElement: new Element(),
    querySelector: element,
    createElement: tag => new Element(tag),
    createTextNode: text => new TextNode(text)
  });
  element("#tour-frame").contentWindow = { postMessage() {} };
  const fetch = (url, options = {}) => new Promise((resolve, reject) => {
    options.signal?.addEventListener("abort", () => reject(Object.assign(new Error("aborted"), { name: "AbortError" })));
    requests.push({ url, options, resolve });
  });
  vm.runInNewContext(script, {
    window: page, document, fetch, localStorage: { getItem: () => "false", setItem() {} }, navigator: { platform: "Linux" },
    setTimeout: (work, wait) => setTimeout(work, Math.min(wait, 1)), clearTimeout, setInterval() {},
    AbortController, URLSearchParams, TextDecoder, TextDecoderStream, atob, console, requestAnimationFrame: work => setTimeout(work, 0), cancelAnimationFrame: clearTimeout
  });
}

const settle = () => new Promise(resolve => setTimeout(resolve, 15));

// Answers the oldest waiting request for url.
async function answer(url, body) {
  await settle();
  const at = requests.findIndex(request => request.url === url);
  assert(at >= 0, `no request for ${url}; waiting: ${requests.map(request => request.url)}`);
  const [request] = requests.splice(at, 1);
  request.resolve({ ok: true, status: 200, json: async () => body });
  await settle();
  return request;
}

// Opens a lesson and converts it. Its build is still running.
async function openLesson() {
  open();
  await answer("/api/health", { tour: true, runtime: "nuget", runtimes: [] });
  page.dispatch("message", { origin: "http://tour", source: elements["#tour-frame"].contentWindow,
    data: { type: "go-tour-source", source: "package main", path: "/tour/1", title: "Lesson", reason: "navigation" } });
  await answer("/api/convert", { successful: true, conversionId: "1", csharp: "class C {}",
    stage: { id: "transpile", status: "passed", output: "line\n".repeat(50), durationMs: 900 } });
}

// Runs the lesson, and plays its program: what it writes, and how it ends.
async function runLesson() {
  await answer("/api/build", built);
  elements["#run-button"].dispatch("click");
  await settle();
  const at = requests.findIndex(request => request.url === "/api/execute");
  const [request] = requests.splice(at, 1);
  let stream;
  const body = new ReadableStream({ start: controller => { stream = controller; } });
  request.options.signal.addEventListener("abort", () => stream.error(Object.assign(new Error("aborted"), { name: "AbortError" })));
  request.resolve({ ok: true, status: 200, body });
  const send = async text => { stream.enqueue(new TextEncoder().encode(text)); await settle(); };
  return {
    send,
    write: (kind, text) => send(JSON.stringify({ kind, text }) + "\n"),
    end: async stage => { await send(JSON.stringify({ stage: { id: "run", label: ".NET Run", ...stage } }) + "\n"); stream.close(); await settle(); },
    lose: async () => { stream.close(); await settle(); }
  };
}

const built = { id: "build", status: "passed", output: "Build succeeded.", durationMs: 1000 };
const shown = () => elements["#output-view"].textContent;
const press = tab => elements[".output-tabs"].dispatch("click", { target: tabs.find(button => button.dataset.output === tab) });

const tests = {
  async "news of another tab leaves the reader where they are"() {
    await openLesson();
    press("transpile");
    elements["#output-scroll"].scrollTop = 300;
    await answer("/api/build", built);
    assert.strictEqual(tabs[1].className, "passed");
    assert.strictEqual(elements["#output-scroll"].scrollTop, 300);
    press("build");
    assert.strictEqual(elements["#output-scroll"].scrollTop, 0, "another tab starts at its first line");
  },

  async "only a run's time has a note"() {
    await openLesson();
    const timing = elements["#output-timing"], tip = elements["#timing-tip"];
    tip.hidden = true;
    press("transpile");
    timing.dispatch("pointerenter");
    assert.strictEqual(timing.textContent, "0.90s");
    assert(tip.hidden, "the time of the conversion has a note");
    const program = await runLesson();
    await program.write("stdout", "hello\n");
    await program.end({ status: "passed", durationMs: 700 });
    assert.strictEqual(timing.textContent, "0.70s");
    timing.dispatch("pointerenter");
    assert(!tip.hidden, "a run's time has no note");
    press("build");
    assert(tip.hidden, "the note stayed on another tab");
  },

  async "output is shown while the program runs"() {
    await openLesson();
    const program = await runLesson();
    assert.strictEqual(shown(), "Running generated .NET program...");
    await program.write("stdout", "tick\n");
    assert.strictEqual(shown(), "tick\n");
    assert.strictEqual(tabs[2].className, "running");
    await program.write("stdout", "no line end yet");
    assert.strictEqual(shown(), "tick\nno line end yet");
    await program.send('{"kind":"stderr","text":"cut ');
    await program.send('in two"}\n');
    await program.write("system", "\nProgram exited.");
    await program.end({ status: "passed", durationMs: 700 });
    assert.strictEqual(shown(), "tick\nno line end yetcut in two\nProgram exited.");
    assert.deepStrictEqual(elements["#output-view"].children.map(span => span.className), ["output-stdout", "output-stderr", "output-system"]);
    assert.strictEqual(tabs[2].className, "passed");
    assert.strictEqual(elements["#conversion-status"].textContent, ".NET run completed");
  },

  async "output written before Kill stays"() {
    await openLesson();
    const program = await runLesson();
    await program.write("stdout", "tick\ntick\n");
    elements["#run-button"].dispatch("click");
    await settle();
    assert.strictEqual(shown(), "tick\ntick\n\nProgram exited: signal: killed");
    assert.strictEqual(tabs[2].className, "killed");
    assert.strictEqual(elements["#run-button"].textContent, "Run");
  },

  async "output written before the time limit, or before the server stopped, stays"() {
    await openLesson();
    let program = await runLesson();
    await program.write("stdout", "tick\n");
    await program.write("system", "\nProgram exited: process took too long.");
    await program.end({ status: "failed", timedOut: true, durationMs: 20000 });
    assert.strictEqual(shown(), "tick\n\nProgram exited: process took too long.");
    assert.strictEqual(tabs[2].className, "failed");

    await openLesson();
    program = await runLesson();
    await program.write("stdout", "tick\n");
    await program.lose();
    assert.strictEqual(shown(), "tick\n\nThe server stopped before the program ended.");
    assert.strictEqual(tabs[2].className, "failed");
  },

  async "a picture that arrives in pieces is shown whole"() {
    await openLesson();
    const program = await runLesson();
    const picture = Buffer.from("\x89PNG\r\n\x1a\n" + "pixels".repeat(20) + "IEND\xae\x42\x60\x82", "latin1").toString("base64");
    await program.write("stdout", "before\nIMAGE:" + picture.slice(0, 50));
    assert.strictEqual(shown(), "before\n", "half a picture is shown as text");
    await program.write("stdout", picture.slice(50, 90));
    assert.strictEqual(shown(), "before\n");
    await program.write("stdout", picture.slice(90) + "\nafter\n");
    const nodes = elements["#output-view"].children[0].children;
    assert.deepStrictEqual(nodes.filter(node => node.tag === "img").map(image => image.src), ["data:image/png;base64," + picture]);
    assert.strictEqual(shown(), "before\nafter\n");
    await program.write("stdout", "IMAGE:no picture");
    await program.end({ status: "passed" });
    assert.strictEqual(shown(), "before\nafter\nIMAGE:no picture");
  },

  async "a reader stays where they are, or at the end, while the program writes"() {
    await openLesson();
    const program = await runLesson(), scroll = elements["#output-scroll"];
    await program.write("stdout", "tick\n".repeat(50));
    assert.strictEqual(scroll.scrollTop, 0);
    scroll.scrollTop = 240;
    await program.write("stdout", "tick\n".repeat(50));
    assert.strictEqual(scroll.scrollTop, 240);
    scroll.scrollTop = scroll.scrollHeight - scroll.clientHeight;
    await program.write("stdout", "tick\n".repeat(50));
    assert(scroll.scrollTop >= scroll.scrollHeight - scroll.clientHeight, "the reader was at the end and is not now");

    press("transpile");
    await program.write("stdout", "late\n");
    await program.end({ status: "passed" });
    assert.strictEqual(elements["#output-view"].textContent, "line\n".repeat(50), "a program's end takes the reader from another tab");
    press("run");
    assert.strictEqual(shown(), "tick\n".repeat(150) + "late\n");
  },

  async "every number is colored, and only the number"() {
    for (const [source, want] of [
      ["0x1F", "[0x1F]"], ["1_000_000", "[1_000_000]"], ["1e9", "[1e9]"], ["10L", "[10L]"], ["1.5e-3", "[1.5e-3]"],
      ["0xE-2", "[0xE]-[2]"], ["s[1..3]", "s[[1]..[3]]"], ["1.ToString()", "[1].ToString()"], ["a1+2", "a1+[2]"]
    ]) {
      open();
      await answer("/api/health", { tour: true, runtime: "nuget", runtimes: [] });
      page.dispatch("message", { origin: "http://tour", source: elements["#tour-frame"].contentWindow,
        data: { type: "go-tour-source", source, path: "/tour/1", reason: "navigation" } });
      await answer("/api/convert", { successful: true, conversionId: "1", csharp: source, stage: { id: "transpile", status: "passed", output: "" } });
      const html = elements["#code-view code"].innerHTML;
      assert.strictEqual(html.replace(/<span class="tok-number">(.*?)<\/span>/g, "[$1]").replace(/<[^>]+>/g, ""), want);
    }
  }
};

(async () => {
  let failed = 0;
  for (const [name, test] of Object.entries(tests)) {
    try {
      await test();
    } catch (error) {
      failed++;
      console.error(`${name}: ${error.message}`);
    }
  }
  console.log(`${Object.keys(tests).length - failed} of ${Object.keys(tests).length} page tests passed`);
  process.exit(failed ? 1 : 0);
})();
