// Print the real layout heights of a mockup so a fixed frame can be sized exactly.
// Usage: node frontend/design/measure-file.mjs <file.html> <rootSelector> [width]
import { spawn } from 'node:child_process';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const CHROME = 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe';
const PORT = 9253;
const PROFILE = path.join(process.env.TEMP ?? '.', 'financer-measure-cdp');
const file = path.resolve(process.argv[2] ?? '');
const root = process.argv[3] ?? '.frame.desk .body';
const width = Number(process.argv[4] ?? 1440);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const chrome = spawn(
  CHROME,
  [
    '--headless=new',
    '--disable-gpu',
    '--hide-scrollbars',
    '--no-first-run',
    '--remote-allow-origins=*',
    `--remote-debugging-port=${PORT}`,
    `--user-data-dir=${PROFILE}`,
    'about:blank'
  ],
  { stdio: 'ignore', windowsHide: true }
);
for (let i = 0; i < 100; i++) {
  try {
    if ((await fetch(`http://127.0.0.1:${PORT}/json/version`)).ok) break;
  } catch {}
  await sleep(100);
}

const targets = await (await fetch(`http://127.0.0.1:${PORT}/json`)).json();
const ws = new WebSocket(targets.find((t) => t.type === 'page').webSocketDebuggerUrl);
let nextId = 1;
const pending = new Map();
ws.addEventListener('message', (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) {
    const { resolve, reject } = pending.get(msg.id);
    pending.delete(msg.id);
    if (msg.error) reject(new Error(`${msg.error.code}: ${msg.error.message}`));
    else resolve(msg.result);
  }
});
await new Promise((resolve, reject) => {
  ws.addEventListener('open', resolve, { once: true });
  ws.addEventListener('error', reject, { once: true });
});
const send = (method, params = {}) => {
  const id = nextId++;
  return new Promise((resolve, reject) => {
    pending.set(id, { resolve, reject });
    ws.send(JSON.stringify({ id, method, params }));
  });
};

await send('Page.enable');
await send('Runtime.enable');
await send('Emulation.setDeviceMetricsOverride', { width, height: 1000, deviceScaleFactor: 1, mobile: false });
await send('Page.navigate', { url: `${pathToFileURL(file).href}?t=${Date.now()}` });
await sleep(700);

const expr = `(() => {
  const el = document.querySelector(${JSON.stringify(root)});
  if (!el) return { error: 'no root' };
  const cs = getComputedStyle(el);
  const kids = [...el.children].map((c) => {
    const s = getComputedStyle(c);
    return {
      cls: (c.className || c.tagName).toString().slice(0, 40),
      h: Math.round(c.getBoundingClientRect().height),
      mb: s.marginBottom,
      ov: s.overflowY
    };
  });
  return {
    root: ${JSON.stringify(root)},
    clientH: el.clientHeight,
    scrollH: el.scrollHeight,
    overflow: el.scrollHeight - el.clientHeight,
    gap: cs.rowGap,
    padTop: cs.paddingTop,
    padBottom: cs.paddingBottom,
    kids
  };
})()`;

const res = await send('Runtime.evaluate', { expression: expr, returnByValue: true, awaitPromise: true });
if (res.exceptionDetails) throw new Error(JSON.stringify(res.exceptionDetails));
console.log(JSON.stringify(res.result.value, null, 2));

ws.close();
chrome.kill();
