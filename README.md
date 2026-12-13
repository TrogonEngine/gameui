# Trogon Game UI

A headless Go runtime for HUDs and menus. Game UI resolves a widget tree into a frame that a renderer and an input adapter can share. The root package uses only the Go standard library. The optional [paint package](paint/paint.go) uses Trogon styles without desktop widgets.

## Try the pause menu

From this module with Go 1.27, run the [example](examples/pause/main.go).

```sh
go run ./examples/pause
go test ./...
```

At 1280×720 with a scale of 1.5, the health readout starts at pixel (36, 12). The first focusable button and a pointer at (640, 320) both produce the action `game.resume`.

## Use a screen

1. Give every `Widget` a unique ID. Use `Fill(0)` for a full-screen root. Give interactive controls a stable `Action` so translated labels can change without changing input.
2. Call `Compile(root, "hp")` to declare the available text fields. Compilation checks the graph for cycles, duplicate IDs, invalid placement and unknown bindings. It copies the tree, so later changes to a widget require recompilation.
3. Call `screen.Layout(viewport, values)` when text or geometry changes. Bindings read strings from this snapshot. Missing values fail layout. A host can keep drawing the last good frame.
4. Draw `frame.Items()` in order at each item's `Bounds`, clipped to `Clip`. A style is a key resolved by the host. A child uses its parent's full bounds for layout, even if part of the parent is clipped.
5. Send pointer positions to `frame.Hit`. For keyboard or controller input, retain a widget ID, move with `frame.Focus(id, reverse)` and confirm with `frame.Activate(id)`. Both input paths produce the same typed event. Focus wraps in tree order. Disabled groups disable all descendants. Decorations and disabled controls let pointer input through to enabled controls below.

Each edge uses a normalized parent anchor plus a signed offset in logical units. An anchor of 0 is the left or top edge, 0.5 the center, and 1 the right or bottom edge. Viewport dimensions, safe insets, output rectangles and hit coordinates are in physical pixels. Clipped or collapsed controls cannot receive input.

## Paint a frame

Import `github.com/trogonengine/gameui/paint` to composite over an RGBA target. For the pause example, use the same frame and pointer coordinates as the input adapter.

```go
dst := image.NewRGBA(image.Rect(0, 0, 1280, 720))
hit, _ := frame.Hit(640, 320)
input := paint.Input{Hovered: hit.Source, Focused: frame.Focus("", false)}
p := paint.Painter{Text: drawLabel}
if err := p.Draw(dst, frame, input); err != nil {
    return err
}
```

Supply a host text renderer as `drawLabel(dst *image.RGBA, bounds image.Rectangle, item gameui.Item, s style.Style)`. Align text to the full bounds, apply the scaled padding and draw into the clipped subimage using its absolute coordinates. A nil callback skips text. Shadows can extend to the parent clip. They never expand hit areas.

Actions use Studio buttons by default. Set `Widget.Style` to `"primary"` for an accent button. Use `Painter.Resolve` to override styles in logical units, and `Painter.Materials` to provide named textures and CPU shaders. The painter scales style metrics once using `frame.Viewport().Scale`. Layout, hit testing and focus stay on the original frame.
