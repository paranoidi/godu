package main

import (
	"sync"

	"github.com/gdamore/tcell/v2"
	"github.com/gdamore/tcell/v2/views"
	"github.com/viktomas/godu/commands"
	"github.com/viktomas/godu/interactive"
)

func interactiveFolder(s tcell.Screen, states chan commands.State, wg *sync.WaitGroup, showIcons bool) {
	defer wg.Done()
	for {
		state, more := <-states
		if !more {
			break
		}
		printOptions(state, s, showIcons)
	}
}

func printOptions(state commands.State, s tcell.Screen, showIcons bool) {
	s.Clear()
	outer := views.NewBoxLayout(views.Vertical)
	inner := views.NewBoxLayout(views.Horizontal)
	var back views.Widget
	var forth views.Widget

	// Subtract a row from screen height for the status bar
	_, screenHeight := s.Size()
	innerWidgetHeight := screenHeight - 2

	middle := views.NewCellView()

	middle.SetModel(newVisualState(state, innerWidgetHeight, showIcons))
	backState, err := commands.GoBack{}.Execute(state)
	if err == nil {
		backCell := views.NewCellView()
		backCell.SetModel(newVisualStateWithTheme(backState, innerWidgetHeight, inactiveColumnTheme(), showIcons))
		back = backCell
	} else {
		back = newBlankPane()
	}
	forthState, err := commands.Enter{}.Execute(state)
	if err == nil {
		forthCell := views.NewCellView()
		forthCell.SetModel(newVisualStateWithTheme(forthState, innerWidgetHeight, inactiveColumnTheme(), showIcons))
		forth = forthCell
	} else {
		forth = newBlankPane()
	}

	statusBar := views.NewSimpleStyledTextBar()
	status := interactive.ReportStatus(state.Folder, &state.MarkedFiles)

	statusBar.SetLeft(status.Total)
	statusBar.SetRight(status.Selected)

	outer.SetView(s)
	outer.AddWidget(inner, 1.0)
	outer.AddWidget(statusBar, 0.0)
	inner.AddWidget(back, 0.33)
	inner.AddWidget(middle, 0.33)
	inner.AddWidget(forth, 0.33)
	outer.Draw()
	s.Show()
}

type blankPaneModel struct{}

func (blankPaneModel) GetCell(int, int) (rune, tcell.Style, []rune, int) {
	return ' ', tcell.StyleDefault, nil, 1
}

func (blankPaneModel) GetBounds() (int, int) {
	return 2, 2
}

func (blankPaneModel) SetCursor(int, int) {}

func (blankPaneModel) GetCursor() (int, int, bool, bool) {
	return 0, 0, false, false
}

func (blankPaneModel) MoveCursor(int, int) {}

func newBlankPane() views.Widget {
	pane := views.NewCellView()
	pane.SetModel(blankPaneModel{})
	return pane
}
