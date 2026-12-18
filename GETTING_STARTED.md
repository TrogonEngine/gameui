# Get started with Trogon Game UI

Lay out HUDs and menus and route input to them, without a window. Drawing, pointer input and keyboard navigation share one layout. The core package uses only the Go standard library.

[Documentation](https://trogonengine.github.io/docs/gameui/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/gameui@latest
```

Needs Go 1.27 or later.

## Try it

```sh
go run ./examples/pause
```

The [pause menu](examples/pause/main.go) runs once with the keyboard and once with a gamepad. Both print `game.resume` and show that gameplay saw no input.

## Build a frame

1. Give each widget a unique ID and each control an action independent of its label.
2. Call `gameui.Compile(root, "hp")` to declare the health binding. Recompile when the tree changes.
3. Call `screen.Layout(viewport, values)` with every binding. Anchors are fractions of the parent. Offsets use logical units.
4. Draw `frame.Items()` in order using each item’s `Bounds` and `Clip`. Use physical pixels for drawing and `frame.Hit(x, y)`.
5. For keyboard or controller input, move with `frame.Navigate(id, gameui.Down)` or `frame.Focus(id, reverse)` and confirm with `frame.Activate(id)`.

To reuse a subtree, add a `gameui.Component` to a `gameui.Library` and set `Use` and `Bind` on an instance. Compile with `library.Compile(root, fields...)`. Widgets inside an instance get IDs like `health/fill`. Compiling checks every component. Unknown bindings, unbound parameters and cyclic component references fail before play.

The optional [paint package](paint/paint.go) draws styled controls onto an RGBA image. Supply `Painter.Text` to draw labels.

## Pause and navigate

A `gameui.Router` stacks screens such as HUD, pause menu and options. `Define` each layer with its frame and call `SetFrame` after every relayout. Only the top screen gets input.

1. Map keys and buttons with `gameui.DefaultKeymap()` or your own `Keymap`. Send each press, repeat and release to `router.Handle`.
2. Give gameplay only results with `Consumed` false. Act on `Result.Event`, for example by calling `router.Resume()` or `router.Push("options")`.
3. Call `router.Advance(dt)` once per tick. Draw `router.Layers()` with each view's `Open` progress and `Highlight`. New presses are ignored while a modal screen opens or closes. `ReducedMotion` makes transitions instant.

Pause opens `Options.Pause` from gameplay and resumes from a menu. Cancel goes back one screen. A press the menu took keeps its repeats and release, so the button that resumes never reaches gameplay. Use `router.Held` instead of raw device state. Focus starts on the layer's default control and returns to the exact control when a screen above closes. After a recompile it stays on the same ID, or moves to the nearest surviving control.

## Screen files

For layouts in files with a visual editor and reload on save, use [screen files](https://github.com/TrogonEngine/ui/blob/main/docs/SCREENS.md) from the UI module. Waterworks draws its menus and HUD that way.

## Test

```sh
go test ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

[MIT](LICENSE).
