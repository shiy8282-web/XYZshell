package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

type hoverTooltipButton struct {
	*widget.Button
	tooltip *widget.PopUp
}

func newHoverTooltipButton(label, tooltip string, tapped func(), parent fyne.Window) *hoverTooltipButton {
	return &hoverTooltipButton{
		Button:  widget.NewButton(label, tapped),
		tooltip: widget.NewPopUp(widget.NewLabel(tooltip), parent.Canvas()),
	}
}

func (b *hoverTooltipButton) MouseIn(ev *desktop.MouseEvent) {
	b.Button.MouseIn(ev)
	b.tooltip.ShowAtPosition(ev.Position.Add(fyne.NewDelta(0, b.Size().Height+2)))
}

func (b *hoverTooltipButton) MouseMoved(ev *desktop.MouseEvent) {
	b.Button.MouseMoved(ev)
}

func (b *hoverTooltipButton) MouseOut() {
	b.Button.MouseOut()
	b.tooltip.Hide()
}
