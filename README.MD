# ascii-art-stylize

## Description

ascii-art-stylize is a small web server written in Go that turns text into
ASCII art. You type some text in a web page, choose a banner (`standard`,
`shadow` or `thinkertoy`), and the server answers with the text drawn as ASCII
art.

It is based on ascii-art-web: the server and the ASCII art logic are the same,
and the work of this project is the **design** of the site, made only with
HTML and CSS (no CSS framework).

## Overall style

The site uses a **midnight neon** look: a near-black background, soft glowing
light in two corners, and three bright accent colors (cyan, violet and hot
pink) that stand out against the dark base. The goal is a page that feels
modern and alive, while the text stays easy to read at all times.

- **Appealing:** a dark base with neon accents, a gradient title and a glowing
  background.
- **Intuitive:** one centered column, with the text box first, then the
  banner choice and the button, then the result below.
- **Interactive:** every field and button reacts to the mouse and the keyboard.
- **User friendly:** clear feedback when something goes wrong, and the user's
  text and banner are kept in the form after each request.

## Authors

- Khadija KEMMOU

## Usage

Requirements: Go. Only the standard library is used.

From the project root, run:

```
go run .
```

Then open http://localhost:8080 in a browser. Type your text (press Enter for a
new line), pick a banner and click **Generate**. Stop the server with Ctrl+C.

To run the tests:

```
go test ./...
```

The server reads files by relative path, so run it from the project root and
keep these folders together with it: `banner/`, `templates/` and `static/`.

## Design details

All the styling is in `static/style.css`, linked from `templates/index.html`.

### Color palette

The whole palette is defined once, as CSS variables in `:root`, and every rule
uses `var(--name)`. Changing a color in one place changes it everywhere, which
keeps the design consistent.

| Variable | Color | Used for |
|---|---|---|
| `--bg` | `#0a0a14` | page background (near black) |
| `--panel` | `#12121f` | fields and result box |
| `--text` | `#f0f0ff` | main text (almost white) |
| `--accent` | `#22d3ee` | cyan: art text, focus glow, button |
| `--accent-2` | `#8b7bff` | violet: thin borders, title gradient |
| `--accent-3` | `#ff3dac` | hot pink: button hover, title gradient |
| `--error` | `#ff8fa3` | error message |
| `--dark-text` | `#0b0a1f` | text on the bright button |

`color-scheme: dark` is also set, so the parts drawn by the browser itself
(scrollbars, the dropdown list) follow the dark theme.

### Background and title

- The page background is a dark base with two soft radial glows (pink at the
  top left, cyan at the bottom right). It is fixed, so the glows stay in place
  while scrolling.
- The title is `inline-block` so its box fits the text, with a cyan, violet
  and pink gradient painted through the letters using `background-clip: text`.

### Typography

- The interface uses a clean sans-serif font stack (`Segoe UI`, `system-ui`,
  `sans-serif`).
- The ASCII art uses a monospace font and a tight line height, inside a `<pre>`
  element, so every letter stays aligned.

### Form

- The text box, the banner list and the button share one rule, so they have
  the same background, border, rounded corners and font.
- The dropdown options have their own background and text color, so the list
  is readable in every browser.
- The main button is bright cyan with dark text, and turns pink on hover.

### Result and error

- The art appears in its own panel. Wide art scrolls **inside** that panel
  (`overflow-x: auto`), so the page itself never scrolls sideways.
- Errors are shown above the form in soft red, with a tinted background and a
  colored bar on the left, so they cannot be missed.

### Interactivity and animations

The animations are short (0.2s to 0.5s) and only move or fade elements:

| Element | Effect |
|---|---|
| Text box and banner list | the cyan border and glow fade in on focus |
| Button | on hover it changes color and lifts 2px; when pressed it goes back down |
| Result panel | fades in while sliding up |
| Error message | shakes once from left to right |

If the user's system asks for reduced motion (`prefers-reduced-motion`), all
animations and transitions are turned off.

### Readability

- Every text and background pair has strong contrast: near-white text on a
  near-black base, cyan art on a dark panel, soft red errors on a dark tinted
  background and dark text on the bright button.
- Fields show a visible glow on focus, so keyboard users always know where
  they are.

### Responsive design

- The page is a single centered column with `max-width: 56rem`, so it shrinks
  on small screens and does not stretch on large ones.
- The text box takes the full width of its container.
- The banner list and the button sit side by side, and `flex-wrap: wrap`
  moves the button to the next line when there is not enough room (for
  example on a phone or at a high zoom level).
- The viewport meta tag makes phones use their real width.
- The design was checked in Chrome and Firefox.