// Package sprite builds the inline SVG sprite of a page: the <symbol> of every glyph, injected once into <body>.
//
// It is build-time code: a package's buildassets/svg.go and sitec call it while building the site, and it never ships —
// the page only carries the id of each glyph (svg.Icon). The blank import of webtyp.com/buildassets marks it so: sitec
// refuses a page or edge module that reaches it, naming the chain of imports (BUILD_DESTINATIONS D34).
package sprite

import _ "webtyp.com/buildassets"
