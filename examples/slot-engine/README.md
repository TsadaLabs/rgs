# Tsada Slot Engine

Shared client modules for Tsada RGS, the open-source remote game server for slots and instant games. The first client is [Gates of Meowlympus](../storm-of-aether/README.md). Run `make test-storm` at the repository root.

- `webgl.js` builds a PixiJS stage with reusable sprite textures, a light shader and an additive particle pool. Pass a canvas, cell count and tile drawing function to `createStage`. The stage uses 720 × 600 logical units. Call `resize` with physical pixel dimensions, update cells and particles, then call `render`. Keep the original Canvas renderer available if loading fails or a WebGL context is lost.
- `motion.js` provides column transforms, individual relic poses and a hierarchical shoulder, elbow and feather animation. `motion.test.mjs` checks falling tile origins for every constellation.
- `audio.js` coordinates two music loops and a pool of sound effects. Playback requires the player's sound toggle.
- `build.mjs` bundles PixiJS locally with its no-eval implementation and embeds license notices. Sharp converts original PNGs to WebP during packaging. The original source assets remain unchanged. The framed client requires no external scripts, fonts or CDN.
