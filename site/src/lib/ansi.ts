export interface Segment {
  text: string;
  style: string;
}

export type Line = Segment[];

export const GHOSTTY = {
  background: "#282c34",
  foreground: "#ffffff",
  palette: [
    "#1d1f21", "#cc6666", "#b5bd68", "#f0c674", "#81a2be", "#b294bb", "#8abeb7", "#c5c8c6",
    "#666666", "#d54e53", "#b9ca4a", "#e7c547", "#7aa6da", "#c397d8", "#70c0b1", "#eaeaea",
  ],
};

interface State {
  fg?: string;
  bg?: string;
  bold: boolean;
  faint: boolean;
  italic: boolean;
  underline: boolean;
  strike: boolean;
  inverse: boolean;
}

const fresh = (): State => ({
  bold: false,
  faint: false,
  italic: false,
  underline: false,
  strike: false,
  inverse: false,
});

const hex = (n: number) => n.toString(16).padStart(2, "0");

function color256(n: number): string {
  if (n < 16) return GHOSTTY.palette[n];
  if (n < 232) {
    const i = n - 16;
    const level = (v: number) => (v === 0 ? 0 : 55 + v * 40);
    return `#${hex(level(Math.floor(i / 36)))}${hex(level(Math.floor(i / 6) % 6))}${hex(level(i % 6))}`;
  }
  const g = 8 + (n - 232) * 10;
  return `#${hex(g)}${hex(g)}${hex(g)}`;
}

function apply(st: State, raw: string): void {
  const p = raw === "" ? [0] : raw.split(";").map((x) => (x === "" ? 0 : Number(x)));
  for (let i = 0; i < p.length; i++) {
    const c = p[i];
    if (c === 0) Object.assign(st, fresh(), { fg: undefined, bg: undefined });
    else if (c === 1) st.bold = true;
    else if (c === 2) st.faint = true;
    else if (c === 3) st.italic = true;
    else if (c === 4) st.underline = true;
    else if (c === 7) st.inverse = true;
    else if (c === 9) st.strike = true;
    else if (c === 22) st.bold = st.faint = false;
    else if (c === 23) st.italic = false;
    else if (c === 24) st.underline = false;
    else if (c === 27) st.inverse = false;
    else if (c === 29) st.strike = false;
    else if (c >= 30 && c <= 37) st.fg = GHOSTTY.palette[c - 30];
    else if (c === 39) st.fg = undefined;
    else if (c >= 40 && c <= 47) st.bg = GHOSTTY.palette[c - 40];
    else if (c === 49) st.bg = undefined;
    else if (c >= 90 && c <= 97) st.fg = GHOSTTY.palette[c - 90 + 8];
    else if (c >= 100 && c <= 107) st.bg = GHOSTTY.palette[c - 100 + 8];
    else if (c === 38 || c === 48) {
      let value: string | undefined;
      if (p[i + 1] === 5) {
        value = color256(p[i + 2] ?? 0);
        i += 2;
      } else if (p[i + 1] === 2) {
        value = `#${hex(p[i + 2] ?? 0)}${hex(p[i + 3] ?? 0)}${hex(p[i + 4] ?? 0)}`;
        i += 4;
      }
      if (c === 38) st.fg = value;
      else st.bg = value;
    }
  }
}

function css(st: State): string {
  let fg = st.fg;
  let bg = st.bg;
  if (st.inverse) {
    [fg, bg] = [bg ?? GHOSTTY.background, fg ?? GHOSTTY.foreground];
  }
  const out: string[] = [];
  if (fg) out.push(`color:${fg}`);
  if (bg) out.push(`background:${bg};box-shadow:0.6px 0 0 ${bg}`);
  if (st.bold) out.push("font-weight:700");
  if (st.faint) out.push("opacity:.6");
  if (st.italic) out.push("font-style:italic");
  const deco = [st.underline && "underline", st.strike && "line-through"].filter(Boolean);
  if (deco.length) out.push(`text-decoration:${deco.join(" ")}`);
  return out.join(";");
}

const ESCAPE = /\x1b\[([0-9;]*)m|\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)/g;

export function parseAnsi(src: string): Line[] {
  const st = fresh();
  return src
    .replace(/\r/g, "")
    .replace(/\n+$/, "")
    .split("\n")
    .map((raw) => {
      const line: Line = [];
      const push = (text: string) => {
        if (!text) return;
        const style = css(st);
        const prev = line[line.length - 1];
        if (prev && prev.style === style) prev.text += text;
        else line.push({ text, style });
      };
      let last = 0;
      for (const m of raw.matchAll(ESCAPE)) {
        push(raw.slice(last, m.index));
        if (m[1] !== undefined) apply(st, m[1]);
        last = (m.index ?? 0) + m[0].length;
      }
      push(raw.slice(last));
      return line;
    });
}
