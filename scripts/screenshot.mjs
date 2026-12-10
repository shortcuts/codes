// Full-page screenshot at a given viewport width through the Chrome DevTools Protocol.
// Headless Chrome cannot open a window narrower than ~500px, so phone widths need device emulation.
// Usage: node scripts/screenshot.mjs <url> <width> <out.png> [dark|light]
// Set HOVER=<css selector> to place the mouse over that element before the capture.
import { spawn } from 'node:child_process';
import { mkdtempSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const [url, width = '390', out = 'screenshot.png', scheme = 'dark'] = process.argv.slice(2);
if (!url) {
  console.error('usage: node scripts/screenshot.mjs <url> <width> <out.png> [dark|light]');
  process.exit(1);
}

const chrome = process.env.CHROME ?? '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const proc = spawn(chrome, [
  '--headless=new',
  '--disable-gpu',
  '--hide-scrollbars',
  '--remote-debugging-port=0',
  `--user-data-dir=${mkdtempSync(join(tmpdir(), 'shot-'))}`,
  'about:blank',
]);

const wsURL = await new Promise((resolve, reject) => {
  proc.stderr.on('data', (d) => {
    const m = /ws:\/\/\S+/.exec(d.toString());
    if (m) resolve(m[0]);
  });
  proc.on('exit', () => reject(new Error('chrome exited before DevTools started')));
});

const browser = new WebSocket(wsURL);
await new Promise((r) => browser.addEventListener('open', r, { once: true }));

let id = 0;
const pending = new Map();
browser.addEventListener('message', (e) => {
  const msg = JSON.parse(e.data);
  if (pending.has(msg.id)) {
    pending.get(msg.id)(msg);
    pending.delete(msg.id);
  }
});
const send = (method, params = {}, sessionId) =>
  new Promise((resolve, reject) => {
    const msgID = ++id;
    pending.set(msgID, (m) => (m.error ? reject(new Error(`${method}: ${m.error.message}`)) : resolve(m.result)));
    browser.send(JSON.stringify({ id: msgID, method, params, sessionId }));
  });

try {
  const { targetId } = await send('Target.createTarget', { url: 'about:blank' });
  const { sessionId } = await send('Target.attachToTarget', { targetId, flatten: true });
  const w = Number(width);

  await send('Emulation.setDeviceMetricsOverride', { width: w, height: 800, deviceScaleFactor: 1, mobile: w < 600 }, sessionId);
  await send('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-color-scheme', value: scheme }] }, sessionId);
  await send('Page.enable', {}, sessionId);
  await send('Page.navigate', { url }, sessionId);
  await new Promise((r) => setTimeout(r, 1500));

  if (process.env.HOVER) {
    const { result } = await send(
      'Runtime.evaluate',
      {
        expression: `(() => { const r = document.querySelector(${JSON.stringify(process.env.HOVER)}).getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2 + scrollY]; })()`,
        returnByValue: true,
      },
      sessionId,
    );
    const [x, y] = result.value;
    await send('Emulation.setDeviceMetricsOverride', { width: w, height: Math.ceil(y + 400), deviceScaleFactor: 1, mobile: w < 600 }, sessionId);
    await send('Input.dispatchMouseEvent', { type: 'mouseMoved', x, y }, sessionId);
    await new Promise((r) => setTimeout(r, 300));
  }

  const { cssContentSize } = await send('Page.getLayoutMetrics', {}, sessionId);
  if (cssContentSize.width > w) {
    console.error(`horizontal overflow: content is ${cssContentSize.width}px wide, viewport is ${w}px`);
    process.exitCode = 2;
  }

  const { data } = await send(
    'Page.captureScreenshot',
    { format: 'png', captureBeyondViewport: true, clip: { x: 0, y: 0, width: w, height: cssContentSize.height, scale: 1 } },
    sessionId,
  );
  writeFileSync(out, Buffer.from(data, 'base64'));
} finally {
  browser.close();
  proc.kill();
}
