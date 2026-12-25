function log(target: any, key: string, d?: PropertyDescriptor) { console.log(key); return d as any }
export async function* gen(n: number) { for (let i = 0; i < n; i++) { await null; yield i ** 2 } }
export const pick = ({ a, ...rest }: { a: number, b: number, c?: number[] }) => { const { c: [x, ...y] = [], ...z } = rest; return { a, x, y, ...z } };
export class K { @log m() { return `t ${1 + 2} \u{1F600}` } static { K.prototype.toString = () => "K" } accessor q = 5 }
export namespace N { export const v = 1.50e3, w = 0x1F, big = 1e21, small = 0.000001 }
label: for (const k in { x: 1 }) { switch (k) { case "x": break label; default: debugger } }
export const re = /(?<y>\d{4})-\p{L}/u, u = null ?? (pick?.length || 2);
