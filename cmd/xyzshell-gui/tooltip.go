package main

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

const (
	clipboardPreviewWidth  = 300
	clipboardPreviewHeight = 84
	tooltipShowDelay       = 450 * time.Millisecond
	tooltipHideDelay       = 120 * time.Millisecond
)

type hoverTooltipButton struct {
	*widget.Button
	tooltip       *widget.PopUp
	preview       *widget.Label
	clipboardText func() string
	canvas        fyne.Canvas
	showTimer     *time.Timer
	hideTimer     *time.Timer
	buttonHovered bool
	popupHovered  bool
}

type hoverTooltipContent struct {
	*fyne.Container
	onMouseIn  func()
	onMouseOut func()
}

func (c *hoverTooltipContent) MouseIn(*desktop.MouseEvent) {
	c.onMouseIn()
}

func (c *hoverTooltipContent) MouseOut() {
	c.onMouseOut()
}

func newHoverTooltipButton(label string, clipboardText func() string, tapped func(), parent fyne.Window) *hoverTooltipButton {
	preview := widget.NewLabel("")
	preview.Wrapping = fyne.TextWrapWord
	scroll := container.NewVScroll(preview)
	scroll.Direction = container.ScrollVerticalOnly
	size := fyne.NewSize(clipboardPreviewWidth, clipboardPreviewHeight)

	button := &hoverTooltipButton{
		Button:        widget.NewButton(label, tapped),
		preview:       preview,
		clipboardText: clipboardText,
		canvas:        parent.Canvas(),
	}
	content := &hoverTooltipContent{
		Container:  container.NewGridWrap(size, scroll),
		onMouseIn:  button.popupMouseIn,
		onMouseOut: button.popupMouseOut,
	}
	button.tooltip = widget.NewPopUp(content, parent.Canvas())
	return button
}

func (b *hoverTooltipButton) MouseIn(ev *desktop.MouseEvent) {
	b.Button.MouseIn(ev)
	b.buttonHovered = true
	b.stopTimer(&b.hideTimer)
	b.stopTimer(&b.showTimer)
	b.showTimer = time.AfterFunc(tooltipShowDelay, func() {
		fyne.Do(func() {
			if b.buttonHovered {
				b.showClipboardPreview()
			}
		})
	})
}

func (b *hoverTooltipButton) MouseMoved(ev *desktop.MouseEvent) {
	b.Button.MouseMoved(ev)
}

func (b *hoverTooltipButton) MouseOut() {
	b.Button.MouseOut()
	b.buttonHovered = false
	b.stopTimer(&b.showTimer)
	b.scheduleHide()
}

func (b *hoverTooltipButton) popupMouseIn() {
	b.popupHovered = true
	b.stopTimer(&b.hideTimer)
}

func (b *hoverTooltipButton) popupMouseOut() {
	b.popupHovered = false
	b.scheduleHide()
}

func (b *hoverTooltipButton) showClipboardPreview() {
	text := b.clipboardText()
	if text == "" {
		text = "剪贴板为空"
	}
	b.preview.SetText(text)

	buttonPos := fyne.CurrentApp().Driver().AbsolutePositionForObject(b.Button)
	popupPos := fyne.NewPos(buttonPos.X, buttonPos.Y+b.Button.Size().Height+3)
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

func (b *hoverTooltipButton) scheduleHide() {
	if b.buttonHovered || b.popupHovered {
		return
	}
	b.stopTimer(&b.hideTimer)
	b.hideTimer = time.AfterFunc(tooltipHideDelay, func() {
		fyne.Do(func() {
			if !b.buttonHovered && !b.popupHovered {
				b.tooltip.Hide()
			}
		})
	})
}

func (b *hoverTooltipButton) stopTimer(timer **time.Timer) {
	if *timer != nil {
		(*timer).Stop()
		*timer = nil
	}
}
