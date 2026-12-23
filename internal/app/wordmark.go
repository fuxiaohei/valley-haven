package app

import (
	_ "embed"

	"github.com/nsgo-dev/nsgo/core"
)

// Hand-drawn Valleyhaven wordmarks. The paths are authored directly for this
// project (no font file): bouncy single-line lettering with a gold offset
// print under the main ink. The light variant sits on the pine title bar.
//
//go:embed wordmark.svg
var wordmarkSVG []byte

//go:embed wordmark-light.svg
var wordmarkLightSVG []byte

// wordmark-title.svg is the large title-screen wordmark redrawn from the
// startup reference: filled cream-gold letter shapes with a thin gold rim,
// dark brown edge, warm drop shadow and mirrored leaf sprays at both sides.
//
//go:embed wordmark-title.svg
var wordmarkTitleSVG []byte

const (
	wordmarkW      = 350.0
	wordmarkH      = 78.0
	titleWordmarkW = 900.0
	titleWordmarkH = 180.0
)

var (
	valleyWordmark      = core.MustParseSVG(wordmarkSVG)
	valleyWordmarkLight = core.MustParseSVG(wordmarkLightSVG)
	titleWordmark       = core.MustParseSVG(wordmarkTitleSVG)
)
