# Headgate brand assets

The mark is a split ring whose halves sit 4 units out of line: input from outside does not fit on its own. The teal diamond in the center is the trusted origin, or the signed approval, that brings the action back into line.

Source of truth: the Figma file "Headgate Brand" (page "Marca": construction grid, variants, palette, clear space and incorrect uses).

| File | Use |
|---|---|
| `headgate-symbol.svg`, `headgate-symbol-512.png` | Symbol, color, on dark backgrounds |
| `headgate-symbol-light.svg`, `headgate-symbol-light-512.png` | Symbol, color, on light backgrounds |
| `headgate-symbol-mono-white.svg` / `-mono-black.svg` (+ `-512.png`) | One-color use |
| `headgate-horizontal-dark.svg` / `.png` | Symbol + wordmark on dark backgrounds |
| `headgate-horizontal-light.svg` / `.png` | Symbol + wordmark on light backgrounds |
| `headgate-horizontal-mono-white.svg` / `-mono-black.svg` | One-color lockup |
| `headgate-avatar.svg`, `headgate-avatar-512.png` | Square avatar (GitHub org, social profiles) |
| `favicon.svg`, `favicon-32.png`, `favicon-16.png` | Favicon; heavier variant tuned for small sizes |
| `headgate-social-1280x640.png` | GitHub social preview |
| `headgate-readme.svg` | Animated hero card for the repository README: the mark as the gate between a trusted and an untrusted reference; text outlined from Geist and Geist Mono (SIL OFL 1.1). Respects `prefers-reduced-motion` |

## Construction

48-unit grid. Outer radius 18, inner radius 11. Half centers at (24, 20) and (24, 28), split on x = 24. Diamond 10 x 10 centered at (24, 24), 2 units clear of each half. Favicon variant: radii 20 / 11, offset 3.

## Palette

| Role | Hex |
|---|---|
| Obsidian (background) | `#07090E` |
| Brand (structure on dark) | `#7AA2F7` |
| Trusted (origin verified, approval) | `#2DD4BF` |
| Brand deep (structure on light) | `#3D63C9` |
| Trusted deep (trusted on light) | `#0E9384` |
| Mist (text on dark) | `#E6EAF2` |

Teal is semantic: it means trusted or approved. Never use it for structure or as a background.

Wordmark: Geist SemiBold, tracking -2.5 %, outlined in the SVG files.

## Do not

Rotate the mark, stretch it, recolor it, line the two halves up, remove the diamond, or add glows, shadows or gradients. Keep clear space equal to the diamond height around the logo.
