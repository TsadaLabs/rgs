# Open RGS TypeScript client

The source, types and generated browser client in this package are licensed
under [GNU AGPL version 3 only](LICENSE) (`AGPL-3.0-only`). Copyright © 2026
Ilya Vyalkov and contributors to the extent of their respective rights.
Distributed without warranty. There is no separate permissive SDK exception.

Keep the license and notices with redistributed copies. Review how your game
uses the SDK and provide the corresponding source where required. The
package is marked private to prevent accidental npm publication.

The Open RGS source tree includes the game contracts, compatibility matrix,
client tests, original games and a distribution checklist in `docs/licensing.md`.

### Leaving a game

The hosted player provides Lobby even when the game cannot authenticate. A game can also call `client.exit()` from its own exit button. Exit is terminal for that client. The host removes the game, which stops further autoplay. It keeps commands with uncertain outcomes available for the next authenticated client to resume. Never call `end()` or issue a refund just because the user left.

Direct SDK integrations can supply an exit callback as the sixth argument to `connect(origin, token, game, storage, transport, onExit)`. Without a callback, the browser goes to the API origin's lobby. The hosted player handles the registered casino destination and iframe messaging itself.

### Player controls

In a framed game, import `./sdk.js` as a module. Keep rules and settings accessible inside the game. Casino embeds have no player toolbar at any screen size. Standalone launches include a toolbar with Lobby and full screen. The toolbar's rules shortcut uses the game's `#info` button or a native `details > summary`. The settings menu mirrors `#sound` (or `#audio`) and `#fast` buttons. Set `aria-pressed` to reflect their current state and `disabled` when unavailable. The player hides unsupported actions. Include these controls in the initial document so the bridge can discover them when the module loads.
