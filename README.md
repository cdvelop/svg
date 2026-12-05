# svg
<img src="docs/img/badges.svg">

SVG icon sprite API for WebTyp — typed, zero-typo icon definitions, split so
only the icon's *name* ever reaches the WASM binary.

## Overview

Two packages, two audiences — plus a third for untrusted files:

- **`webtyp.com/svg`** — the icon **reference**. `type Icon string` +
  `Render()`. Safe to import from ANY file, including one compiled into the
  browser bundle. This package never uses `//go:build` — it has nothing to
  hide from any target.
- **`webtyp.com/svg/sprite`** — the icon **definition** (paths,
  viewBox, `<symbol>` markup, JSON serialization). Build-time code: only your
  package's `buildassets/svg.go` and `sitec` import it; it imports
  `webtyp.com/buildassets`, so `sitec` refuses a page or edge module that reaches it.
  **Sólo para iconos de confianza escritos por desarrolladores del repo.**
- **`webtyp.com/svg/sanitize`** — limpia SVG de terceros (`//go:build !wasm`).
  Lista blanca + rechazos (`<script>`, `on*`, `<foreignObject>`). **Sólo para
  archivos subidos por desconocidos — nunca uses `sprite` para leer un archivo
  de un tercero.**

| Package | Build | Para qué |
|---|---|---|
| `webtyp.com/svg` | — | referencia `Icon` + `Render()` |
| `webtyp.com/svg/sprite` | código de construcción (importa `webtyp.com/buildassets`) | iconos de confianza — `Define`/`Path`/`Sprite` |
| `webtyp.com/svg/sanitize` | `//go:build !wasm` | limpia SVG de terceros — `Clean` |

Why split by package instead of a build tag inside this library: `webtyp/ssr`
and `assetmin` are backend-only programs that need sprite construction at ALL
times — a tag *inside* this library can't express "always needed by this one
backend consumer." So the library stays untagged and minimal; **you, the
consumer, choose what to import and tag your own files accordingly.**
`sanitize` sí lleva `//go:build !wasm` porque con `encoding/xml` dentro
engordaría el binario WASM cientos de KB.

Each project declares its own icons — no central icon package. Icons are
project-specific.

## Usage Pattern

### 1. Declare the reference in shared code — no build tag

This is the part that reaches the WASM binary: just a name.

```go
// mycomponent.go — no build tag, compiles for browser AND backend
package mycomponent

import "webtyp.com/svg"

const IconStar = svg.Icon("mycomponent-star") // just a string; nothing else ships
```

### 2. Draw the icon in YOUR OWN `buildassets/svg.go`

This is the part that never ships: it runs while `sitec` builds the site. No build tag.

```go
package buildassets

import (
	"example.com/mycomponent"
	"webtyp.com/svg/sprite"
)

func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		sprite.Define(mycomponent.IconStar, "0 0 16 16",
			sprite.Path("M8 1l2 5h5l-4 3 1.5 5L8 11l-4.5 3L5 9 1 6h5z"),
		),
	)
}
```

`IconStar` is the constant from step 1, exported by the component's root so its
`buildassets/` can read it — one identifier shared by definition and reference. A typo or rename breaks the
build in both places at once.

You never call `IconSvg()` yourself. The `webtyp` framework does it
automatically as part of its build pipeline: `webtyp/sitec` extracts it during
SSR, merges every component's sprite into one external hashed file
(`sprite.<hash>.svg`), and emits `<meta name="webtyp-sprite" content="...">` so
`Icon.Render` resolves `<use href="/sprite.<hash>.svg#id"/>` under strict CSP.

For how that pipeline runs (dev server, hot-reload, installation), see
[`webtyp/app`](https://github.com/webtyp/app) — that's the framework
entry point, not this library.

### 3. Reference the icon in `Render()` — same shared file as step 1

```go
func (c *MyComponent) Render() *dom.Element {
	return dom.Div().Child(
		IconStar.Render(string(clsIcon)), // <svg aria-hidden focusable=false class=...><use href="#mycomponent-star"/></svg>
	)
}
```

`clsIcon` is a typed `Class` var from `webtyp/css` — converted to `string`
because `Render` accepts `...string`. If `clsIcon` is renamed in CSS, the
compiler warns here too.

## API

### `svg` package

#### `type Icon string`

A typed reference to a sprite symbol. Declare as a package-level `const`.

#### `Icon.Render`

```go
func (i Icon) Render(classes ...string) *dom.Element
```

Emits the `<svg><use>` reference with the correct id and classes. **The only**
public way to build that markup — there is no `Svg()`/`Use()` builder.

### `svg/sprite` package

#### `Define`

```go
func Define(icon svg.Icon, viewBox string, body ...node) Symbol
```

Binds geometry to a shared `svg.Icon` reference. `viewBox` is mandatory (no
dangerous default that clips paths). `body` is one or more nodes (`Path` or
`Raw`).

#### `Path`

```go
func Path(d string) node
```

Renders `<path fill="currentColor" d="<d>"/>`. The fill is hardcoded —
infallible, no one can forget it.

#### `Raw`

```go
func Raw(s string) node
```

Escape hatch for markup that `Path` doesn't express: groups, circles, masks,
gradients, etc. You decide where to use `fill="currentColor"` if you want
theming.

#### `NewSprite`

```go
func NewSprite(symbols ...Symbol) *Sprite
```

Constructs a `*Sprite` from typed definitions. The only way to build a sprite.

#### `AddLayers`

```go
func (s *Sprite) AddLayers(prefix, svgFile string) error
```

Parses an SVG document and adds each top-level layer or variant element with an "id" attribute as an individual `<symbol>` prefixed by `prefix + "-" + id`.

### `svg/sanitize` package — `//go:build !wasm`

Sólo para SVG de terceros. No reutilices `sprite` (búsqueda de strings para
`viewBox`) para leer lo que subió un desconocido: ese camino mezcla confianza
y termina colando `<script>`.

#### `Clean`

```go
func Clean(src []byte) ([]byte, error)
```

Devuelve el SVG sin nada ejecutable ni que salga a la red. Rechaza (`<script>`,
`on*`, `<foreignObject>`) y elimina por lista blanca el resto (`<style>`,
atributos desconocidos, `href` externo, `javascript:`). Idempotente.

## Color: currentColor

`currentColor` **is not a color** — it's a reference to the CSS `color`
property of the consuming element.

The design requires the same icon to be colored differently in different
contexts (e.g., secondary color in the nav, white when active). This works
only with `currentColor` hardcoded in the symbol + color set by CSS at the
use-site:

```go
// In the component's CSS:
Rule(clsNavIcon, Color(tokenColorSecondary))                     // normal
Rule(Selector(".pd-nav-active svg"), Color(tokenColorPrimary))   // active → white
```

The icon definition is **color-agnostic** (always `currentColor`); theming
centralizes in CSS tokens at the use-site. No icon can be "non-themeable."

## `svg/sprite` never ships

`svg/sprite` is build-time code: `sprite/doc.go` imports `webtyp.com/buildassets`
(BUILD_DESTINATIONS D34), so `sitec` refuses a page or edge module that reaches
it and names the chain of imports. Call it only from a package's
`buildassets/svg.go`; the page only carries `svg.Icon` ids.

## Internal

- `Sprite` keeps its internal representation (`iconEntry{id, content,
  viewBox}`) and methods `String()`, `MarshalJSON`/`UnmarshalJSON`
  unchanged — assetmin continues to inject `Sprite.String()` inline in
  `<body>` and serialize by JSON during SSR extraction. `Define` and
  `NewSprite` just construct that same data with compile-time safety.
- `Path(d)` produces exactly `<path fill="currentColor" d="...">` — the
  sprite result is byte-equivalent to manually-written markup.
