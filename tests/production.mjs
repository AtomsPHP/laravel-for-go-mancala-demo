import assert from 'node:assert/strict';
import { chromium } from 'playwright';
import { tab, until } from './browser.mjs';

const origin = new URL(process.env.MANCALA_ORIGIN || 'https://mancala-go.atomsphp.dev');
const worker = new URL(process.env.MANCALA_WORKER_ORIGIN || 'https://atoms-mancala-go-demo.dabernathy89.workers.dev');
const browser = await chromium.launch({executablePath: process.env.CHROMIUM_PATH || undefined});

try {
  const session = async () => tab(await browser.newContext({baseURL: origin.origin}));
  const first = await session();
  await first.page.goto('/');
  await first.page.getByRole('button', {name: 'Start a new game'}).click();
  await first.page.waitForURL(/\/games\/[a-f0-9]{32}$/);
  const gameURL = new URL(first.page.url());
  const id = gameURL.pathname.split('/').pop();
  assert.equal(gameURL.origin, origin.origin);
  assert.equal((await first.welcome()).seat, 0);
  async function listing() {
    const response = await first.page.request.get('/api/games/in-progress');
    assert.equal(response.status(), 200);
    return (await response.json()).games.find(game => game.id === id);
  }
  assert.equal(await listing(), undefined);

  const second = await session();
  await second.page.goto(gameURL.href);
  assert.equal((await second.welcome()).seat, 1);
  const listed = await until(listing, 'Signed queue job did not add the active game to the lobby', 90000);
  const observer = await session();
  await observer.page.goto(listed.url);
  assert.equal((await observer.welcome()).role, 'observer');
  for (const peer of [first, second, observer]) {
    const socketHost = await peer.page.evaluate(() => new URL(window.testSocket.url).host);
    assert.equal(socketHost, worker.host);
  }

  await first.page.getByRole('button', {name: /Player 1 pit 3,/}).click();
  const move = await first.move(1);
  for (const peer of [second, observer]) assert.deepEqual(await peer.move(1), move);
  await second.page.evaluate(() => window.testSocket.close());
  await until(() => second.frames.filter(frame => frame.kind === 'welcome').length >= 2, 'Second player did not reconnect', 35000);
  const reconnect = await second.welcome();
  assert.equal(reconnect.seat, 1);
  assert.deepEqual(reconnect.state, move.state);
  for (const peer of [first, second, observer]) assert.deepEqual(peer.faults, []);
  console.log(JSON.stringify({game: gameURL.href, worker: worker.host, seats: [0, 1], observer: true, revision: move.state.revision, reconnectedSeat: reconnect.seat, queuedListing: true}));
} finally {
  await browser.close();
}
