/*! Open RGS SDK. Copyright (C) 2026 Ilya Vyalkov and contributors.
 * SPDX-License-Identifier: AGPL-3.0-only
 * Distributed without warranty. See the accompanying LICENSE.
 */
export function connect(origin, token, game, storage = localStorage, transport = fetch, onExit) {
    const base = new URL(origin);
    if (base.origin !== origin || (base.protocol !== 'https:' && base.hostname !== '127.0.0.1'))
        throw Error('Invalid API origin');
    let owner = '';
    let active = null;
    let busy = false;
    let authenticated = false;
    let closed = false;
    async function send(path, body = {}, key = '', id = 0) {
        const headers = new Headers({ 'Content-Type': 'application/json' });
        if (key)
            headers.set('Idempotency-Key', key);
        if (id)
            headers.set('X-Bet-ID', String(id));
        for (let attempt = 0;; attempt++) {
            if (closed)
                throw Error('CLOSED');
            const res = await transport(origin + path, { method: 'POST', headers, redirect: 'error',
                signal: AbortSignal.timeout(8000), body: JSON.stringify({ ...body, sessionID: token }) });
            const data = await res.json();
            if (res.status === 202) {
                if (attempt >= 2)
                    throw Error('PENDING');
                await new Promise(resolve => setTimeout(resolve, Math.min(5, Math.max(1, Number(res.headers.get('Retry-After')) || 2)) * 1000));
                continue;
            }
            if (!res.ok) {
                if (key && (data.code === 'ERR_IPB' || data.code === 'REFUNDED' || res.status === 400 && data.code === 'ERR_VAL')) {
                    if (JSON.parse(storage.getItem(owner) || 'null')?.key === key)
                        storage.removeItem(owner);
                }
                if (res.status === 409)
                    throw Error(data.code === 'REFUNDED' ? 'REFUNDED' : 'IDEMPOTENCY_CONFLICT');
                throw Error(data.code || 'UNAVAILABLE');
            }
            return data;
        }
    }
    async function authenticate(replacement = token) {
        if (busy)
            throw Error('BUSY');
        authenticated = false;
        token = replacement;
        const state = await send('/wallet/authenticate');
        owner = JSON.stringify(['rgs-v1', origin, game, state.config.user.id, state.balance.currency]);
        active = state.round || null;
        authenticated = true;
        return state;
    }
    async function execute(command = null) {
        if (closed)
            throw Error('CLOSED');
        if (!authenticated || busy)
            throw Error('AUTH_OR_BUSY');
        busy = true;
        try {
            const saved = JSON.parse(storage.getItem(owner) || 'null');
            if (command && saved)
                throw Error('RESUME_REQUIRED');
            const next = saved || command;
            if (!next)
                return null;
            if (!saved)
                storage.setItem(owner, JSON.stringify(next));
            const result = await send(next.path, next.body, next.key, next.id);
            if (next.path === '/wallet/play')
                active = result.round.active ? result.round : null;
            else
                active = null;
            if (JSON.parse(storage.getItem(owner) || 'null')?.key === next.key)
                storage.removeItem(owner);
            return result;
        }
        finally {
            busy = false;
        }
    }
    return {
        exit() {
            if (closed)
                return;
            closed = true;
            if (onExit)
                onExit();
            else if (typeof window !== 'undefined')
                window.location.replace(origin + '/');
        },
        authenticate,
        resume: () => execute(),
        balance: () => send('/wallet/balance'),
        async play(mode, amount) {
            if (active)
                throw Error('END_REQUIRED');
            const result = await execute({ key: crypto.randomUUID(), path: '/wallet/play', body: { mode, amount }, id: 0 });
            if (!result.round)
                throw Error('INVALID_RECEIPT');
            return { ...result, round: result.round };
        },
        event(event) {
            if (!active)
                throw Error('NO_OPEN_ROUND');
            return send('/bet/event', { event }, '', active.betID);
        },
        end() {
            if (!active)
                throw Error('NO_OPEN_ROUND');
            return execute({ key: crypto.randomUUID(), path: '/wallet/end-round', body: {}, id: active.betID });
        },
        async replay(link) {
            if (closed)
                throw Error('CLOSED');
            const url = new URL(link);
            if (url.origin !== origin || !url.pathname.startsWith('/bet/replay/'))
                throw Error('INVALID_LINK');
            const result = await transport(url.href, { redirect: 'error', referrerPolicy: 'no-referrer' });
            if (!result.ok)
                throw Error('REPLAY_UNAVAILABLE');
            return result.json();
        }
    };
}
