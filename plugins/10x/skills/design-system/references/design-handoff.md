# Design Handoff

For generators that do not load this skill, send the directive verbatim and audit the return.

## Contents

- Protocol
- The directive (copy from here)
- After the handoff

## Protocol

1. Fill only the three PROJECT blocks (tokens/screens/components).
2. Prepend the unchanged directive to the request.
3. On return, check layer order, ≥ 4/4/4 and named dominant action, then apply After the handoff. Acceptance depends on the gate, not claimed compliance.

## The directive (copy from here)

---

Design a server-rendered web UI. These constraints are non-negotiable: the deliverable is mechanically audited and rejected on any failure.

**Stack.** SSR templates + HTMX partial swaps. Hand-written CSS only: no Tailwind, CSS-in-JS, Node build, CDN assets, or third-party web fonts. JS only as progressive enhancement for UI concerns.

**CSS architecture (CUBE + Every Layout), files in this order:**

1. `tokens.css`: custom properties only, under `:root` and theme scopes.
2. `composition.css`: pure layout primitives (stack, cluster, switcher, sidebar, grid, cover); no color, typography, or borders.
3. `blocks/<name>.css`: one block per file, filename = block class. Flat selectors (`.block`, `.block__element`, `.block--modifier`); a block never styles another block's selector.
4. `utilities.css`: single-responsibility classes, no descendant selectors.

**Tokens.** Every color, spacing, radius, font, duration, and z-index is a custom property; zero literals outside `tokens.css`. Use exactly these names, no parallel vocabulary:

- Surfaces: `--bg-base`, `--bg-surface`, `--bg-elevated`; borders `--border-subtle`, `--border-strong`
- Text: `--text-primary`, `--text-secondary`, `--text-muted`, `--text-inverse`
- Intent: `--accent`, `--accent-hover`, `--accent-soft`, `--on-accent`, `--ok`, `--warn`, `--danger` (each with `-soft`)
- Spacing: `--space-3xs` to `--space-2xl` (4px grid)
- Shape: `--radius`, `--radius-lg`, `--radius-pill`; depth `--shadow-1`, `--shadow-2`
- Motion: `--dur-fast`, `--dur-base`, `--dur-slow`, `--ease-standard`
- Focus and touch: `--focus-ring`, `--tap-min` (≥ 44px on the smaller axis of every interactive element)
- Layers: `--z-dropdown`, `--z-sticky`, `--z-modal`, `--z-toast`

Name by intent, never hue (no `--amber`, `--green`).

**Breakpoints.** Only 640px, 880px, 1180px, as desktop-down `max-width`. Prefer no media query: switcher, grid `auto-fit`, `clamp()` first.

**Theming.** Server-injected `<html data-theme>`. A theme scope overrides tokens (chrome and voice: color, background, border, radius, font, motion), never structure (display, position, padding, width, collapse). An override changing `background` also redeclares `color`. Every component renders correctly with no theme attribute.

**Interaction and accessibility.**

- Every interactive element ships `:hover`, `:focus-visible`, `:active`, `:disabled`.
- Active/selected state via ARIA (`aria-pressed`, `aria-current`), never a CSS class.
- WCAG 2.1 AA contrast; comment the measured ratio next to each token pair.
- No `animation-fill-mode: both`; no `overflow: hidden` on a modal body. One surface owner per region (never two nested containers each with background + padding + border).
- No hardcoded visible string in markup: all through the project's i18n mechanism.

**Quality bar.** Before delivering, score each screen 1 to 5 on Readability (understood in 5 seconds?), Action (one dominant action, named), Relief (reduces mental load?). Deliver only at ≥ 4/4/4; state the scores and dominant action with the deliverable.

**PROJECT TOKENS** (values for the vocabulary above; if empty, propose values flagged as proposals):

```
<paste the project's tokens.css, or leave empty>
```

**PROJECT SCREENS** (route, dominant action, tension relieved, per screen in scope):

```
<paste the relevant rows of docs/ux.md>
```

**PROJECT COMPONENTS** (existing blocks to reuse before creating new ones):

```
<paste the component registry, or `ls blocks/`>
```

Deliverable: the CSS files in the layer layout above, the templates, per-screen quality-grid scores, and every new token introduced with a one-line justification.

---

## After the handoff

- Run `audit-ui.sh all <css-dir>`; return failures with output.
- Reject parallel token dialects even if audits pass.
- New blocks get their own `blocks/` files.
- Add `docs/ux.md` rows for new screens in the same change; run `verify-ux.sh`.
