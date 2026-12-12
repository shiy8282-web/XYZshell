package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

const (
	clipboardPreviewWidth  = 360
	clipboardPreviewHeight = 160
)

type hoverTooltipButton struct {
	*widget.Button
	tooltip       *widget.PopUp
	preview       *widget.Label
	clipboardText func() string
	canvas        fyne.Canvas
}

func newHoverTooltipButton(label string, clipboardText func() string, tapped func(), parent fyne.Window) *hoverTooltipButton {
	preview := widget.NewLabel("")
	preview.Wrapping = fyne.TextWrapWord
	scroll := container.NewVScroll(preview)
	scroll.Direction = container.ScrollVerticalOnly
	size := fyne.NewSize(clipboardPreviewWidth, clipboardPreviewHeight)
	return &hoverTooltipButton{
		Button:        widget.NewButton(label, tapped),
		tooltip:       widget.NewPopUp(container.NewGridWrap(size, scroll), parent.Canvas()),
		preview:       preview,
		clipboardText: clipboardText,
		canvas:        parent.Canvas(),
	}
}

func (b *hoverTooltipButton) MouseIn(ev *desktop.MouseEvent) {
	b.Button.MouseIn(ev)
	text := b.clipboardText()
	if text == "" {
		text = "剪贴板为空"
	}
	b.preview.SetText(text)

	buttonPos := fyne.CurrentApp().Driver().AbsolutePositionForObject(b.Button)
	popupPos := fyne.NewPos(buttonPos.X, buttonPos.Y+b.Size().Height+4)
	canvasSize := b.canvas.Size()
	if popupPos.X+clipboardPreviewWidth > canvasSize.Width {
		popupPos.X = canvasSize.Width - clipboardPreviewWidth
	}
	if popupPos.Y+clipboardPreviewHeight > canvasSize.Height {
		popupPos.Y = buttonPos.Y - clipboardPreviewHeight - 4
	}
	if popupPos.X < 0 {
		popupPos.X = 0
	}
	if popupPos.Y < 0 {
		popupPos.Y = 0
	}
	b.tooltip.ShowAtPosition(popupPos)
}

func (b *hoverTooltipButton) MouseMoved(ev *desktop.MouseEvent) {
	b.Button.MouseMoved(ev)
}

func (b *hoverTooltipButton) MouseOut() {
	b.Button.MouseOut()
	b.tooltip.Hide()
}
