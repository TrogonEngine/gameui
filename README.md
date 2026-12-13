# Trogon Game UI

A headless Go runtime for HUDs and menus. Game UI resolves a widget tree into a frame that a renderer and an input adapter can share. It uses the Go standard library.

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

The current scope is rectangular layout, snapshot text bindings and action routing. Rendering, text measurement, animation, platform input and the visual designer remain separate work.
