// Command pause previews a HUD and pause menu without a renderer.
package main

import (
	"fmt"
	"log"

	"github.com/trogonengine/gameui"
)

func main() {
	center := gameui.Rect{Left: 0.5, Top: 0.5, Right: 0.5, Bottom: 0.5}
	menu := &gameui.Widget{
		ID: "screen", Box: gameui.Fill(0), Children: []*gameui.Widget{
			{ID: "health", Binding: "hp", Style: "caption", Box: gameui.Box{
				Offsets: gameui.Rect{Left: 8, Top: 8, Right: 128, Bottom: 32},
			}},
			{ID: "resume", Text: "Resume", Action: "game.resume", Box: gameui.Box{
				Anchors: center, Offsets: gameui.Rect{Left: -80, Top: -48, Right: 80, Bottom: -4},
			}},
			{ID: "options", Text: "Options", Action: "menu.options", Box: gameui.Box{
				Anchors: center, Offsets: gameui.Rect{Left: -80, Top: 4, Right: 80, Bottom: 48},
			}},
		},
	}
	screen, err := gameui.Compile(menu, "hp")
	if err != nil {
		log.Fatal(err)
	}
	view := gameui.Viewport{Width: 1280, Height: 720, Scale: 1.5, Safe: gameui.Insets{Left: 24, Right: 24}}
	frame, err := screen.Layout(view, map[string]string{"hp": "HP 75/100"})
	if err != nil {
		log.Fatal(err)
	}
	for item := range frame.Items() {
		fmt.Printf("%s %v %q\n", item.ID, item.Bounds, item.Text)
	}
	key, _ := frame.Activate(frame.Focus("", false))
	hit, _ := frame.Hit(640, 320)
	fmt.Printf("keyboard=%s pointer=%s\n", key.Action, hit.Action)
}
