package main

import (
	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
	"github.com/viktomas/godu/commands"
	"github.com/viktomas/godu/interactive"
)

type visualState struct {
	folders        []interactive.Line
	selected       int
	xbound, ybound int
	screenHeight   int
	theme          columnTheme
}

type columnTheme struct {
	selectedBackground  tcell.Color
	directoryForeground tcell.Color
}

func defaultColumnTheme() columnTheme {
	return columnTheme{directoryForeground: tcell.ColorBlue}
}

func inactiveColumnTheme() columnTheme {
	theme := defaultColumnTheme()
	theme.selectedBackground = tcell.ColorDarkSlateGray
	return theme
}

func newVisualState(state commands.State, screenHeight int, showIcons bool) visualState {
	return newVisualStateWithTheme(state, screenHeight, defaultColumnTheme(), showIcons)
}

func newVisualStateWithTheme(state commands.State, screenHeight int, theme columnTheme, showIcons bool) visualState {
	lines := interactive.ReportFolderWithOptions(state.Folder, state.MarkedFiles, interactive.ReportOptions{Icons: showIcons})
	xbound := 0
	ybound := len(lines)
	for index, line := range lines {
		lineWidth := runewidth.StringWidth(string(line.Text)) - 1
		if lineWidth > xbound {
			xbound = lineWidth
		}
		lines[index] = line
	}
	return visualState{
		folders:      lines,
		selected:     state.Selected,
		xbound:       xbound,
		ybound:       ybound,
		screenHeight: screenHeight,
		theme:        theme,
	}
}

func (vs visualState) GetCell(x, y int) (rune, tcell.Style, []rune, int) {
	style := tcell.StyleDefault
	// return empty cell if we are asking for a line that doesn't exist
	if y >= len(vs.folders) {
		return ' ', style, nil, 1
	}
	// For some reason tcell is asking for cells below the viewport, we will return empty cell
	if y > vs.screenHeight {
		return ' ', style, nil, 1
	}
	shiftedIndex := y
	if vs.selected > vs.screenHeight {
		// shifting the index enables displaying selected folders that would be otherwise hidden bellow the screen
		shiftedIndex += vs.selected - vs.screenHeight
	}
	line := vs.folders[shiftedIndex]
	isSelected := shiftedIndex == vs.selected
	if isSelected {
		if vs.theme.selectedBackground != tcell.ColorDefault {
			style = style.Background(vs.theme.selectedBackground)
		} else if line.IsDir && vs.theme.directoryForeground != tcell.ColorDefault {
			style = style.Background(vs.theme.directoryForeground).Foreground(tcell.ColorBlack)
		} else {
			style = style.Reverse(true)
		}
	}
	if line.IsMarked {
		style = style.Foreground(tcell.ColorGreen)
	}

	visualIndex := 0
	for _, r := range line.Text {
		width := runewidth.RuneWidth(r)
		if visualIndex == x {
			if shouldColorDirectory(line, isSelected, visualIndex, vs.theme) {
				style = style.Foreground(vs.theme.directoryForeground)
			}
			return r, style, nil, width
		}
		visualIndex += width
		if visualIndex > x {
			break
		}
	}
	return ' ', style, nil, 1
}

func shouldColorDirectory(line interactive.Line, isSelected bool, visualIndex int, theme columnTheme) bool {
	if !line.IsDir || line.IsMarked || theme.directoryForeground == tcell.ColorDefault {
		return false
	}
	return !isSelected && visualIndex >= line.NameStart
}

func (vs visualState) GetBounds() (int, int) {
	return vs.xbound, vs.ybound
}
func (visualState) SetCursor(int, int) {
}

func (visualState) GetCursor() (int, int, bool, bool) {
	return 0, 0, false, false
}
func (visualState) MoveCursor(offx, offy int) {

}
