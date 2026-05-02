package main

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/viktomas/godu/commands"
	"github.com/viktomas/godu/files"
	"github.com/viktomas/godu/interactive"
)

func TestGetCell(t *testing.T) {
	vs := visualState{
		folders: []interactive.Line{
			{Text: []rune("Hello"), IsMarked: false},
			{Text: []rune("你好"), IsMarked: true},
		},
		selected:     1,
		screenHeight: 5,
	}

	tests := []struct {
		x, y          int
		expectedRune  rune
		expectedStyle tcell.Style
		expectedWidth int
	}{
		{0, 0, 'H', tcell.StyleDefault, 1},
		{1, 0, 'e', tcell.StyleDefault, 1},
		{0, 1, '你', tcell.StyleDefault.Reverse(true).Foreground(tcell.ColorGreen), 2},
		{1, 1, ' ', tcell.StyleDefault.Reverse(true).Foreground(tcell.ColorGreen), 1},
		{2, 1, '好', tcell.StyleDefault.Reverse(true).Foreground(tcell.ColorGreen), 2},
		{0, 2, ' ', tcell.StyleDefault, 1}, // out of bounds y
		{6, 0, ' ', tcell.StyleDefault, 1}, // out of bounds x
	}

	for _, tt := range tests {
		r, style, _, width := vs.GetCell(tt.x, tt.y)
		if r != tt.expectedRune {
			t.Errorf("GetCell(%d, %d) = %c; want %c", tt.x, tt.y, r, tt.expectedRune)
		}
		if style != tt.expectedStyle {
			t.Errorf("GetCell(%d, %d) style = %+v; want %+v", tt.x, tt.y, style, tt.expectedStyle)
		}
		if width != tt.expectedWidth {
			t.Errorf("GetCell(%d, %d) width = %d; want %d", tt.x, tt.y, width, tt.expectedWidth)
		}
	}
}

func TestGetCellWithSectionTheme(t *testing.T) {
	vs := visualState{
		folders: []interactive.Line{
			{Text: []rune("   80B d/"), IsMarked: false, IsDir: true, NameStart: 7},
			{Text: []rune("World"), IsMarked: true},
		},
		selected:     1,
		screenHeight: 5,
		theme:        inactiveColumnTheme(),
	}

	tests := []struct {
		x, y          int
		expectedRune  rune
		expectedStyle tcell.Style
		expectedWidth int
	}{
		{0, 0, ' ', tcell.StyleDefault, 1},
		{7, 0, 'd', tcell.StyleDefault.Foreground(tcell.ColorBlue), 1},
		{0, 1, 'W', tcell.StyleDefault.Background(tcell.ColorDarkSlateGray).Foreground(tcell.ColorGreen), 1},
	}

	for _, tt := range tests {
		r, style, _, width := vs.GetCell(tt.x, tt.y)
		if r != tt.expectedRune {
			t.Errorf("GetCell(%d, %d) = %c; want %c", tt.x, tt.y, r, tt.expectedRune)
		}
		if style != tt.expectedStyle {
			t.Errorf("GetCell(%d, %d) style = %+v; want %+v", tt.x, tt.y, style, tt.expectedStyle)
		}
		if width != tt.expectedWidth {
			t.Errorf("GetCell(%d, %d) width = %d; want %d", tt.x, tt.y, width, tt.expectedWidth)
		}
	}
}

func TestGetCellSelectedDirectoryUsesDirectoryColorForWholeRow(t *testing.T) {
	vs := visualState{
		folders: []interactive.Line{
			{Text: []rune("   80B d/"), IsDir: true, NameStart: 7},
		},
		screenHeight: 5,
		theme:        defaultColumnTheme(),
	}

	tests := []struct {
		x, y          int
		expectedRune  rune
		expectedStyle tcell.Style
		expectedWidth int
	}{
		{0, 0, ' ', tcell.StyleDefault.Background(tcell.ColorBlue).Foreground(tcell.ColorBlack), 1},
		{7, 0, 'd', tcell.StyleDefault.Background(tcell.ColorBlue).Foreground(tcell.ColorBlack), 1},
	}

	for _, tt := range tests {
		r, style, _, width := vs.GetCell(tt.x, tt.y)
		if r != tt.expectedRune {
			t.Errorf("GetCell(%d, %d) = %c; want %c", tt.x, tt.y, r, tt.expectedRune)
		}
		if style != tt.expectedStyle {
			t.Errorf("GetCell(%d, %d) style = %+v; want %+v", tt.x, tt.y, style, tt.expectedStyle)
		}
		if width != tt.expectedWidth {
			t.Errorf("GetCell(%d, %d) width = %d; want %d", tt.x, tt.y, width, tt.expectedWidth)
		}
	}
}

func TestGetCellInactiveSelectedDirectoryUsesInactiveBackground(t *testing.T) {
	vs := visualState{
		folders: []interactive.Line{
			{Text: []rune("   80B d/"), IsDir: true, NameStart: 7},
		},
		screenHeight: 5,
		theme:        inactiveColumnTheme(),
	}

	tests := []struct {
		x, y          int
		expectedRune  rune
		expectedStyle tcell.Style
		expectedWidth int
	}{
		{0, 0, ' ', tcell.StyleDefault.Background(tcell.ColorDarkSlateGray), 1},
		{7, 0, 'd', tcell.StyleDefault.Background(tcell.ColorDarkSlateGray), 1},
	}

	for _, tt := range tests {
		r, style, _, width := vs.GetCell(tt.x, tt.y)
		if r != tt.expectedRune {
			t.Errorf("GetCell(%d, %d) = %c; want %c", tt.x, tt.y, r, tt.expectedRune)
		}
		if style != tt.expectedStyle {
			t.Errorf("GetCell(%d, %d) style = %+v; want %+v", tt.x, tt.y, style, tt.expectedStyle)
		}
		if width != tt.expectedWidth {
			t.Errorf("GetCell(%d, %d) width = %d; want %d", tt.x, tt.y, width, tt.expectedWidth)
		}
	}
}

func TestGetCellDirectoryColorStartsAfterIcon(t *testing.T) {
	vs := visualState{
		folders: []interactive.Line{
			{Text: []rune("   80B X d/"), IsDir: true, NameStart: 9},
		},
		selected:     1,
		screenHeight: 5,
		theme:        inactiveColumnTheme(),
	}

	tests := []struct {
		x             int
		expectedRune  rune
		expectedStyle tcell.Style
	}{
		{7, 'X', tcell.StyleDefault},
		{9, 'd', tcell.StyleDefault.Foreground(tcell.ColorBlue)},
	}

	for _, tt := range tests {
		r, style, _, _ := vs.GetCell(tt.x, 0)
		if r != tt.expectedRune {
			t.Errorf("GetCell(%d, 0) = %c; want %c", tt.x, r, tt.expectedRune)
		}
		if style != tt.expectedStyle {
			t.Errorf("GetCell(%d, 0) style = %+v; want %+v", tt.x, style, tt.expectedStyle)
		}
	}
}

func TestNewVisualStateUsesDisplayWidthForBounds(t *testing.T) {
	state := commands.State{
		Folder:      files.NewTestFolder("root", files.NewTestFile("你好", 1)),
		MarkedFiles: map[*files.File]struct{}{},
	}

	vs := newVisualState(state, 5, false)
	xbound, ybound := vs.GetBounds()

	if xbound != 10 {
		t.Fatalf("xbound = %d; want display width bound 10", xbound)
	}
	if ybound != 1 {
		t.Fatalf("ybound = %d; want 1", ybound)
	}
}

func TestGetCellMarkedDirectoryKeepsSelectedDirectoryBackground(t *testing.T) {
	vs := visualState{
		folders: []interactive.Line{
			{Text: []rune("Hello"), IsMarked: true, IsDir: true},
		},
		screenHeight: 5,
		theme:        defaultColumnTheme(),
	}

	_, style, _, _ := vs.GetCell(0, 0)
	if style != tcell.StyleDefault.Background(tcell.ColorBlue).Foreground(tcell.ColorGreen) {
		t.Errorf("GetCell(0, 0) style = %+v; want marked file color on selected directory background", style)
	}
}
