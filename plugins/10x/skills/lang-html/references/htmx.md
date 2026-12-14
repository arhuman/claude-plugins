# HTMX Reference

Targets **htmx 2.x**. Source: https://htmx.org/docs

## Contents

- Core Attributes
- Swap Strategies
- Common Patterns
- Request Headers HTMX Sends
- Response Headers Server Can Send
- MUST DO
- MUST NOT

## Core Attributes

- `hx-get` / `hx-post` / `hx-put` / `hx-delete` / `hx-patch`: HTTP verb + URL
- `hx-target`: selector of element to update (default: triggering element)
- `hx-swap`: swap strategy (below)
- `hx-trigger`: event firing the request (default: `click` for buttons, `submit` for forms)
- `hx-boost`: turn subtree `<a>`/`<form>` into AJAX
- `hx-push-url`: update browser URL
- `hx-indicator`: selector of element shown during request
- `hx-select`: selector picking a response fragment
- `hx-include`: add other elements' values
- `hx-vals`: add JSON values

## Swap Strategies

```
innerHTML  : replace inner HTML of target (default)
outerHTML  : replace target itself
beforebegin: insert before target
afterbegin : prepend inside target
beforeend  : append inside target
afterend   : insert after target
delete     : delete target, ignore response
none       : no DOM change (side-effect requests)
```

## Common Patterns

### Lazy-load a section

Fragment URL, `hx-trigger="load"`, `hx-swap="innerHTML"`, existing polite loading region.

### Infinite scroll

Next-page row: `hx-trigger="revealed"`, `hx-swap="afterend"`, `hx-target="this"` requesting the next page; announce loading.

### Active search

Input `name="q"`, `hx-get="/search"`, `hx-trigger="input changed delay:300ms, search"`, `hx-target="#results"`, `aria-controls="results"`; existing results region `aria-live="polite"`.

### Form with validation feedback

`hx-post` on the form, targeting existing assertive feedback region; labeled controls, native constraints + server validation. Linked errors/focus: `accessibility.md`.

### Optimistic UI with `hx-swap-oob`

Return secondary fragments (matching IDs, `hx-swap-oob="innerHTML"`) with the primary one.

### Loading indicator

Point `hx-indicator` at an `aria-hidden="true"` spinner with class `htmx-indicator`:

```css
.htmx-indicator { display: none; }
.htmx-request .htmx-indicator,
.htmx-request.htmx-indicator { display: inline; }
```

## Request Headers HTMX Sends

- `HX-Request`: `"true"`
- `HX-Trigger`: triggering element ID
- `HX-Target`: target element ID
- `HX-Current-URL`: current browser URL
- `HX-Boosted`: `"true"` if boosted

## Response Headers Server Can Send

- `HX-Redirect`: redirect browser to URL
- `HX-Refresh`: force full page refresh
- `HX-Retarget`: override `hx-target`
- `HX-Reswap`: override `hx-swap`
- `HX-Push-Url`: push URL to history
- `HX-Trigger`: fire client-side events after swap

## MUST DO

- Apply `accessibility.md` for existing live regions, busy state and post-swap focus
- Use `hx-boost="true"` on `<main>` or `<nav>` before adding per-element `hx-get`
- Return only the fragment for HTMX requests (`HX-Request` header), the full page otherwise
- Use `hx-indicator` for requests over 200ms
- Prefer `hx-trigger="submit"` on `<form>` over `hx-post` on the submit button
- Use `hx-push-url="true"` for navigations deserving a bookmark/back-button entry

## MUST NOT

- Use `hx-swap="outerHTML"` on the element issuing the request: it deletes itself before the swap completes
- Embed business logic in `hx-vals`: keep it server-side
- Rely on HTMX for form validation: use native HTML5 constraints + server-side
- Poll with `hx-trigger="every 1s"` without a stop condition (`hx-trigger="every 5s [document.hasFocus()]"`)
- Skip the no-JS fallback for critical interactions: `<a href="/page">` degrades gracefully, `<div hx-get="/page">` does not
