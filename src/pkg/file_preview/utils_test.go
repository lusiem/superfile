package filepreview

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetCellSize(t *testing.T) {
	tc := NewTerminalCapabilities()

	assert.True(t, tc.SetCellSize(16, 32), "a reported size replaces the default")
	assert.Equal(t, TerminalCellSize{PixelsPerColumn: 16, PixelsPerRow: 32}, tc.GetTerminalCellSize())

	assert.False(t, tc.SetCellSize(16, 32), "the same size again changes nothing")
	assert.True(t, tc.SetCellSize(10, 20), "a different size is taken")
	assert.Equal(t, TerminalCellSize{PixelsPerColumn: 10, PixelsPerRow: 20}, tc.GetTerminalCellSize())
}

func TestSetCellSizeIgnoresEmptyReports(t *testing.T) {
	tc := NewTerminalCapabilities()
	require.True(t, tc.SetCellSize(16, 32))

	for _, size := range [][2]int{{0, 32}, {16, 0}, {0, 0}, {-8, -16}} {
		assert.False(t, tc.SetCellSize(size[0], size[1]), "size %v is not a measurement", size)
	}
	assert.Equal(t, TerminalCellSize{PixelsPerColumn: 16, PixelsPerRow: 32}, tc.GetTerminalCellSize(),
		"an empty report leaves the known size alone")
}

// A reported size must survive the lazy ioctl detection that
// GetTerminalCellSize would otherwise run afterwards.
func TestSetCellSizeWinsOverDetection(t *testing.T) {
	tc := NewTerminalCapabilities()
	require.True(t, tc.SetCellSize(7, 15))

	assert.Equal(t, TerminalCellSize{PixelsPerColumn: 7, PixelsPerRow: 15}, tc.GetTerminalCellSize())
	tc.InitTerminalCapabilities()
	assert.Equal(t, TerminalCellSize{PixelsPerColumn: 7, PixelsPerRow: 15}, tc.GetTerminalCellSize())
}

func TestSetTerminalCellSizeClearsCaches(t *testing.T) {
	p := NewImagePreviewer()
	p.cache.Set("render", "cached render")
	p.sixelCache.Set("image", &SixelImage{Cols: 1, Rows: 1})

	assert.True(t, p.SetTerminalCellSize(16, 32))

	_, renderFound := p.cache.Get("render")
	assert.False(t, renderFound, "renders encoded for the old cell size are dropped")
	_, sixelFound := p.sixelCache.Get("image")
	assert.False(t, sixelFound, "images encoded for the old cell size are dropped")
}

func TestSetTerminalCellSizeKeepsCachesWhenUnchanged(t *testing.T) {
	p := NewImagePreviewer()
	require.True(t, p.SetTerminalCellSize(16, 32))
	p.cache.Set("render", "cached render")

	assert.False(t, p.SetTerminalCellSize(16, 32))

	render, found := p.cache.Get("render")
	assert.True(t, found, "nothing changed, so nothing is re-encoded")
	assert.Equal(t, "cached render", render)
}
