# Gates of Meowlympus artwork

Original game illustrations made with imagegen for this release. The guardian is a grumpy Persian thunder god with a fish clasp, laurel crown, striped tail and lightning bolt. Touching the cat cycles through four replies and draws floating hearts. Lightning and highlights are drawn on the canvas. In reduced motion mode the replies still work.

## Source art

- `assets/cat.png` contains the transparent 1254 × 1254 guardian. The charge effect tracks the eyes and lightning tip. Portrait mode moves the source of the lightning above the grid.
- `assets/relics.png` is a 1254 × 1254 sheet of nine icons. The rectangles in `art.js` exclude the uneven gutters. Order is yarn, toy mouse, fish, thread, sushi, paw, milk, tuna and crown. Canvas, WebGL and the paytable use the same crops.
- `assets/crest.png` carries the title on a gold and amethyst plaque with cat ears. The build combines it with the thunder cat and the daytime sky to make the lobby JPEG.
- `assets/sky.png` depicts the temples of Meowlympus with cat statues and fish weather vanes. The eclipse scene, two music loops and four sound effects are retained from Storm of Aether. The audio was generated with the Sound plugin.

The slot engine converts the PNGs to WebP when packaging. The cat flap medallions, paw latches, lightning orbs and bonus effects are procedural.

## The vase

The transparent paw and amphora sprites were created with imagegen. The stage in `vase.js` renders a marble cornice and two paw movements, followed by a pivot, a fall and 50 individually rotating fragments cut from the same vessel. The lightning uses the displayed column order. The Sound plugin generated the ceramic impact in `assets/smash.mp3`, trimmed to one second with a short tail fade and a 1.5 dB gain adjustment.
