package main

import (
	"testing"

	"github.com/gdamore/tcell/v2/views"
	"github.com/viktomas/godu/interactive"
)

func TestBlankPaneHasSamePreferredSizeAsPopulatedPane(t *testing.T) {
	populatedPane := views.NewCellView()
	populatedPane.SetModel(visualState{
		folders: []interactive.Line{
			{Text: []rune("   10B child/"), IsDir: true, NameStart: 7},
		},
		xbound: 20,
		ybound: 20,
	})

	blankWidth, blankHeight := newBlankPane().Size()
	populatedWidth, populatedHeight := populatedPane.Size()

	if blankWidth != populatedWidth || blankHeight != populatedHeight {
		t.Fatalf("blank pane size = %dx%d; want populated pane size %dx%d", blankWidth, blankHeight, populatedWidth, populatedHeight)
	}
}
