import { setTimeout as delay } from 'node:timers/promises';

export async function until(check, message, timeout = 9000) {
  const start = Date.now();
  do {
    const result = await check();
    if (result) return result;
    await delay(50);
  } while (Date.now() - start < timeout);
  throw new Error(message);
}

export async function tab(context) {
  const page = await context.newPage();
  const frames = [];
  const faults = [];
  page.on('pageerror', e => faults.push(e.message));
  page.on('websocket', socket => {
    socket.on('framereceived', ({payload}) => {
      const frame = JSON.parse(payload);
      frames.push(frame.kind === 'broadcast' ? frame.payload : frame);
    });
  });
  // Retain a reference to the real browser socket so the test can close it,
  // submit stale moves and observe how the unmodified app reconnects.
  await page.addInitScript(() => {
    const Native = window.WebSocket;
    window.WebSocket = class extends Native {
      constructor(...args) {super(...args); window.testSocket = this;}
    };
  });
  return {
    page, frames, faults,
    welcome: () => until(() => frames.findLast(f=>f.kind==='welcome'), 'No welcome'),
    move: rev => until(() => frames.find(f=>f.kind==='moved' && f.state.revision===rev), 'No revision ' + rev),
    error: code => until(() => frames.find(f=>f.kind==='error' && f.code===code), 'No error ' + code),
    send: frame => page.evaluate(f=>window.testSocket.send(JSON.stringify(f)), frame),
  };
}
