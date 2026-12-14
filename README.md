# Trogon Game UI

Build HUDs and menus without a window. Rendering, pointer input and keyboard navigation share one layout. The core package uses only the Go standard library.

Try the [pause menu](examples/pause/main.go) with Go 1.27. Both input paths should print `game.resume`.

```sh
go run ./examples/pause
go test ./...
```

## Build a frame

1. Import `github.com/trogonengine/gameui`. Give each widget a unique ID and each control an action independent of its label.
2. Call `gameui.Compile(root, "hp")` to declare the health binding. Recompile when the tree changes.
3. Call `screen.Layout(viewport, values)` with every binding. Anchors are fractions of the parent. Offsets use logical units.
4. Draw `frame.Items()` in order using each item’s `Bounds` and `Clip`. Use physical pixels for drawing and `frame.Hit(x, y)`.
5. For keyboard or controller input, move with `frame.Focus(id, reverse)` and confirm with `frame.Activate(id)`.

To reuse a subtree, add a `gameui.Component` to a `gameui.Library` and set `Use` and `Bind` on an instance. Compile with `library.Compile(root, fields...)`. Widgets inside an instance get IDs like `health/fill`. Compiling checks every component. Unknown bindings, unbound parameters and cyclic component references fail before play.

The optional [paint package](paint/paint.go) draws styled controls onto an RGBA image. Supply `Painter.Text` to draw labels.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
