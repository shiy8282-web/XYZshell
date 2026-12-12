package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

const (
	clipboardPreviewWidth  = 320
	clipboardPreviewHeight = 96
	maxPreviewRunes        = 180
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
	content := container.NewGridWrap(fyne.NewSize(clipboardPreviewWidth, clipboardPreviewHeight), preview)
	return &hoverTooltipButton{
		Button:        widget.NewButton(label, tapped),
		tooltip:       widget.NewPopUp(content, parent.Canvas()),
		preview:       preview,
		clipboardText: clipboardText,
		canvas:        parent.Canvas(),
	}
}

func (b *hoverTooltipButton) MouseIn(ev *desktop.MouseEvent) {
	b.Button.MouseIn(ev)
	text := b.clipboardText()
	if text == "" {
		text = "（剪贴板为空）"
	}
	if runes := []rune(text); len(runes) > maxPreviewRunes {
		text = string(runes[:maxPreviewRunes]) + "…"
	}
	b.preview.SetText("剪贴板内容：\n" + text)
	b.tooltip.Content.Refresh()

	buttonPos := fyne.CurrentApp().Driver().AbsolutePositionForObject(b)
	popupPos := fyne.NewPos(buttonPos.X, buttonPos.Y+b.Size().Height+3)
	canvasSize := b.canvas.Size()
	if popupPos.X+clipboardPreviewWidth > canvasSize.Width {
		popupPos.X = canvasSize.Width - clipboardPreviewWidth
	}
	if popupPos.Y+clipboardPreviewHeight > canvasSize.Height {
		popupPos.Y = buttonPos.Y - clipboardPreviewHeight - 3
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
