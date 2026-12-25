import React, { useState } from "react";
import { createRoot } from "react-dom/client";
import "./style.css";
import logo from "./logo.svg";
enum Color { Red = 1, Green = "g", Blue = Red << 3 }
interface P<T> { items: readonly T[]; onPick?: (t: T) => void }
class Store<T> { #v: T; static n = 0; constructor(v: T) { this.#v = v; Store.n++ } get value() { return this.#v } set value(v) { this.#v = v } }
export const App: React.FC<P<string>> = ({ items, onPick }) => {
  const [n, setN] = useState<number>(0);
  const s = new Store(1_000n ** 2n);
  return <><img src={logo} alt="é &amp; ü" />{items.map((x, i) => <b key={i} onClick={() => { setN(n + 1); onPick?.(x) }}>{x ?? "none"} {n} {String(s.value)} {Color.Blue}</b>)}</>;
};
import("./lazy").then(async m => { for await (const x of m.gen(3)) console.log(x, m.pick({ a: 1, b: 2, c: [3, 4] })) });
createRoot(document.getElementById("root")!).render(<App items={["a", "b"]} />);
