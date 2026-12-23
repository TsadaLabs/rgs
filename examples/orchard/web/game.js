'use strict';
const byId = id => document.getElementById(id);
const mode = byId('mode'), stake = byId('stake'), spin = byId('spin');
const reels = document.querySelector('.reels');
const api = location.hostname==='play.tsadargs.com'?'https://tsadargs.com':'http://127.0.0.1:18089';
const params = new URLSearchParams(location.search);
history.replaceState(null, '', '/');

if (params.has('sessionID') && params.get('rgs_url') === new URL(api).host) {
  sessionStorage.setItem('orchard', JSON.stringify({
    sessionID: params.get('sessionID'), demo: params.get('demo') === 'true'
  }));
}
const session = JSON.parse(sessionStorage.getItem('orchard') || '{}');
const save = () => sessionStorage.setItem('orchard', JSON.stringify(session));
const usd = amount => '$' + (amount / 1000000).toFixed(2);
const statusText = text => { byId('message').textContent = text; };
const balance = value => { byId('balance').textContent = usd(value.amount); };
const wait = ms => new Promise(resolve => setTimeout(resolve, ms));
let config;
byId('profile').textContent = session.demo ? 'Demo wallet' : 'Operator simulator';
byId('info').onclick = () => document.querySelector('dialog').showModal();

async function call(path, body = {}, key, betID) {
  const headers = {'Content-Type': 'application/json'};
  if (key) headers['Idempotency-Key'] = key;
  if (betID) headers['X-Bet-ID'] = String(betID);
  const response = await fetch(api + path, {
    method: 'POST', headers, redirect: 'error', signal: AbortSignal.timeout(8000),
    body: JSON.stringify({sessionID: session.sessionID, ...body})
  });
  const result = await response.json();
  if (response.status === 202) throw new Error('Awaiting wallet confirmation');
  if (response.status === 400 && result.code === 'ERR_IPB') {
    delete session.command;
    save();
    throw new Error('Insufficient test funds');
  }
  if (!response.ok) throw new Error('Request unavailable');
  return result;
}

function updateCost() {
  const selected = config.gameModes.find(item => item.mode === mode.value);
  byId('cost').textContent = usd(Number(stake.value) * selected.costMultiplier);
}
mode.onchange = stake.onchange = updateCost;

function controls(busy) {
  mode.disabled = stake.disabled = busy || !!session.command;
  spin.disabled = busy;
  spin.textContent = busy ? 'Playing…' : session.command ? 'Retry' : 'Spin';
}

function show(round) {
  const fruits = round.state[0].fruit;
  reels.querySelectorAll('img').forEach((img, i) => {
    img.src = '/' + (fruits[i] === 'orange' ? 'orchard' : fruits[i]) + '.svg';
    img.alt = fruits[i];
  });
  byId('round').textContent = 'Round #' + round.betID;
  byId('win').textContent = usd(round.payout);
}

async function play() {
  controls(true);
  try {
    if (!session.command) {
      session.command = {key: crypto.randomUUID(), body: {mode: mode.value, amount: Number(stake.value)}};
      save();
    }
    const command = session.command;
    if (!command.round) {
      statusText('Spinning…');
      reels.classList.add('rolling');
      const result = await call('/wallet/play', command.body, command.key);
      balance(result.balance);
      command.round = result.round;
      command.endKey = crypto.randomUUID();
      save();
      await wait(750);
    }
    const round = command.round;
    reels.classList.remove('rolling');
    show(round);
    if (round.active) {
      statusText('Settling round…');
      await call('/bet/event', {event: 'revealed'}, null, round.betID).catch(() => {});
      const result = await call('/wallet/end-round', {}, command.endKey, round.betID);
      balance(result.balance);
    }
    delete session.command;
    save();
    statusText(round.payout ? 'Won ' + usd(round.payout) : 'No match this spin');
  } catch (error) {
    statusText(error.message === 'Insufficient test funds' ? error.message : 'Round pending · retry safely');
  } finally {
    reels.classList.remove('rolling');
    controls(false);
  }
}

async function start() {
  const result = await call('/wallet/authenticate');
  balance(result.balance);
  config = result.config;
  for (const m of config.gameModes) mode.add(new Option(m.mode === 'BASE' ? 'Base' : 'Bonus', m.mode));
  for (const n of config.betLevels) stake.add(new Option(usd(n), n));
  if (result.round && !session.command) {
    session.command = {round: result.round, endKey: crypto.randomUUID()};
    save();
  }
  const prior = session.command?.round || session.command?.body;
  if (prior) {
    mode.value = prior.mode;
    stake.value = String(prior.amount);
  }
  updateCost();
  spin.onclick = play;
  controls(false);
  if (session.command) await play();
  else statusText('Match three fruits to win');
}
start().catch(() => statusText('Session unavailable · return to lobby'));
