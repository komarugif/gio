# Local Gio changes

Base: gioui.org v0.10.2, copied from the project's installed dependency.
The root go.mod selects this copy; the shared Go module cache is unchanged.

- `internal/gl/gl_js.go`: reuse the WebGL staging ArrayBuffer for uploads
  that fit. An ArrayBuffer exposes its capacity as `byteLength`, while
  `js.Value.Length` reads the missing `length` property. The Uint8Array
  view still covers only the bytes of the current upload.

- Upstream commits after v0.10.2, taken in December 2026 up to `e415f053`
  (upstream's main of 16 December) where they applied with no conflict, by
  `git cherry-pick -x`, so each carries its upstream hash:
  `84191806` gpu/internal/rendertest/refs: update reference images
  `a5280e4f` app: [Windows] fix custom decoration restore on secondary displays
  `968f366c` app: cancel pointer input when window loses focus
  `ab27d6c3` widget: make editor support control+arrow word navigation
  `0573d3c9` widget: allow selection to clear at edge of textbox with arrow key
  `c035a619` app: [macOS] allow GioView to become first responder alongside external views
  `ee153476` app: fix Windows modifier key state
  `c7517b7d` app: map Windows numpad keys
  `5f567c93` text: use iterators to segment paragraphs
  `dbfe0280` app: [Windows] hide maximize button when MaxSize is set
  `89d957c8` app: [Wayland] add Toplevel to WaylandViewEvent
  `dc7e6295` op/clip: do not stroke empty paths
  `08c90034` widget: add Editor and Selectable PaintSelectionWhenUnfocused
  `49fa70b6` text: fix staticcheck warnings in tests
  `fd8b8788` app/internal/xkb: don't advance the compose state on key release
  `71eaa220` app: [android] don't block when the activity is re-created
  `4b6f7cdc` io/key,app: add NameInsert
  `82e32d53` app: [macOS] add fourth and fifth mouse buttons
  `d61bf2da` app: [android] deliver Back with predictive back enabled
  `ba799cc6` app: [android] give hardware key events their modifiers and names
  `c2a339fa` app: [android] keep running in the background with a foreground service
  `76bd9abb` app,gpu: [iOS] require iOS 13 and drop the checks for older versions
  `24f37972` app: [macOS/iOS] post the wakeup to the main thread, also from it
  `2249b423` app: [Windows] disable IME when no editor has focus
  `2c50760d` app: make Wayland EGL context current before disabling VSync
  `7c718b54` app: [macOS] allow disabling TopMost
  `1ee76820` app: don't deliver events after DestroyEvent
  `9816a101` app: [Wayland] don't draw twice in updateOutputs
  `eec609b2` widget: move to the start or end on up and down in single-line editors
  `e415f053` app: [Wayland] add missing wl_display_cancel_read
  Then, with their conflicts resolved, each adapted where its commit
  message says so:
  `a185e063` widget: fix word deletion with Ctrl on non-Apple platforms
  `de75fc65` internal/gl: prefer newer libs
  `203b3f06` app: [X11] add fourth and fifth mouse buttons (in `pointerButton`,
  so through XInput 2 as well)
  `fec44ec1` app: [X11] don't report pointer focus as window focus
  `2919cda5` app: [X11] send pointer.Cancel when the pointer leaves the window
  (checked live through XWayland: a row's hover stayed after the pointer
  left the window, and goes with it)
  `327752e9` app: [X11] refuse the clipboard requests that are not supported
  (without upstream's password manager hint)
  `32741cbe` app: [Windows] pass both handles to ReleaseDC
  `45b8c2fe` app: [iOS] adopt the UIScene life cycle
  `ff63fbb7` app: [Android/iOS] add BackgroundEvent and ForegroundEvent
  `6cc1cf3e` text: update to latest go-text release (v0.3.5)
  `dee6153c` text: provide new go-text script hint (in the fork's own
  `splitByFaces`; see the emoji presentation below for what it needed)
  `9393ca1c` (widget: text index test clustering) was taken and reverted:
  its expectations are those of go-text's segmentation (`27c1ab81`), not of
  v0.3.5, which passes the test as it was. Upstream's segmentation
  (`27c1ab81`, `3397eb8f`) is not taken: it would replace the fork's own
  split by face, which keeps emoji sequences whole. Neither are the other
  upstream commits that conflicted, nor those this fork has in its own form
  (surrogate pairs in `WM_CHAR`, a title-only `Configure`, the arrow
  collapsing a selection, a lost device in `Present`, the X11 wheel, file
  drops).

- `app/internal/xkb/xkb_unix.go`: non-ASCII printable keysyms are converted through
  libxkbcommon to Unicode key names instead of being dropped. With Ctrl/Super,
  non-Latin alphabet keys resolve through a Latin group on the same physical key,
  falling back to XKB alphabet key names when no Latin group is configured.
  Text input/composition still uses the original symbol. This applies to both
  X11 and Wayland and also benefits Gio's built-in editors/selectables.
- `app/internal/xkb/shortcuts_test.go`: one focused test loads actual XKB maps for
  US/Russian/Ukrainian and Russian-only input, checks Ctrl+A/C and normal typing.
- `app/internal/xkb/xkb_unix.go` (`UpdateModifiers`), `app/os_wayland.go`: the layout
  Wayland tells (`wl_keyboard.modifiers`) is given to xkbcommon as the locked one
  only. It was given as the depressed, the latched and the locked at once, which
  xkbcommon adds up: with three layouts, every one but the first was the first.
  `TestWaylandLayoutGroups` types with three layouts.

- `app.DarkFrame` / `Config.DarkFrame` pick the dark or the light look of the
  system's window frame, which on macOS follows the system's scheme, not the
  program's theme (a light theme under a dark system kept a dark title bar).
  `app/os_macos.go` sets `NSWindow.appearance`; other platforms ignore it.
  `appwindow.Window.SetFrameDark` repeats it from the theme.
  `app.FrameColor` / `Config.FrameColor` color the frame as the content: on
  macOS the window gets that background and a transparent title bar, so the
  two match (not for a transparent window, which has its own backdrop).

- Transparent windows (`app.Transparent`, `app.BlurBehind`, `Config.Transparent`,
  `Config.BlurBehind`), for the messenger's photo viewer window:
  - `app/window.go`: a window whose driver reports `Config.Transparent` starts each
    frame transparent black instead of white, as js already did.
  - `app/os_wayland.go`, `app/os_wayland.c`: a transparent window sets no opaque
    region. With `BlurBehind`, a window binds `ext_background_effect_manager_v1`
    (wayland-protocols staging; KWin 6.7 replaced its own blur protocol with it)
    and sets a blur region the size of the surface, updated with the opaque
    region on every configure. `Config.BlurBehind` reports what the compositor
    granted, not what was asked. The effect object is destroyed before the surface.
  - `app/wayland_background_effect.{c,h}`: generated by wayland-scanner 1.22 from
    ext-background-effect-v1.xml, like the other protocol glue (see go:generate).
  - `app/os_macos.go`, `app/os_macos.m`: a transparent window is made non-opaque
    (`NSWindow.opaque`, a clear `backgroundColor`, the Metal layer's `opaque`
    off) and reports `Config.Transparent`. Behind the content sits a
    `GioTitlebarBackdrop`, an `NSVisualEffectView`: with `BlurBehind` it
    covers the window (`UnderWindowBackground`, `behindWindow`) and
    `Config.BlurBehind` reads on; without, only the system's title bar
    (`Titlebar`), which draws nothing over a clear window. Not checked
    on macOS by the maintainer yet.
  - `app/os_windows.go`, `app/internal/windows/translucency.go`: the swap chain
    is not changed; the system already takes the alpha of what the window
    draws once it is asked to. A transparent window asks with
    `DwmEnableBlurBehindWindow` and an empty region, which is documented and
    has not blurred since Windows 8. `BlurBehind` is acrylic, the accent
    policy 4 of `SetWindowCompositionAttribute`, which is not documented: the
    taskbar is blurred with it, and it is what looked right on both Windows 10
    (19044) and Windows 11. It is granted only to a window without the
    system's decorations (`Decorated(false)`): with them the blur spills
    around the window on Windows 10. For such a window `WM_NCCALCSIZE` leaves
    the client area a pixel shorter than the window, at the bottom: with the
    two equal, acrylic is drawn over the content instead of behind it. It is
    not granted either when the user has the system's transparency effects
    off, or when the call is missing or fails; `Config.BlurBehind` reports
    what was granted. The frame is not extended into a transparent window:
    it is opaque white on Windows 10, so such a window without decorations
    has no shadow unless it is blurred. The effects are applied in
    `Configure`, on the window's thread, with `SWP_FRAMECHANGED`; set from
    another thread on a shown window they did not take. When only the
    decorations of a shown window change, what is seen of it stays where it
    is (`reframed`): the rectangle of a decorated window has borders for
    resizing around what is drawn, 7 pixels at the sides and below at 100%,
    which `DWMWA_EXTENDED_FRAME_BOUNDS` leaves out; sized from the client
    area, the window jumped and shrank by its frame. An undecorated
    fullscreen window is all of its screen: the work area was taken for it
    as for a maximized one.
  - The other drivers copy Config fields by name and do not copy these, so
    there they read false and windows stay opaque. X11 would need a 32-bit
    visual and an EGL config chosen for it; Mesa's first configs with alpha use
    24-bit visuals. That touches `internal/egl`, shared with Android, and is left
    out. The Vulkan fallback keeps opaque composite alpha; Wayland uses EGL first.

- Wayland window modes (`app/os_wayland.go`, `app/wayland_config.go`):
  apply the compositor's maximized, fullscreen and suspended state at
  `xdg_surface.configure`. This includes changes from the system title bar.
  Clients waiting for windowed mode can resize after KWin has restored the
  borders and shadow. Keep the last normal size for a zero-size hint.
  `TestWaylandServerMaximizeAndRestore` and `TestWaylandFullscreenOverMaximized`
  exercise these transitions.

- Client-initiated resize (`app/window.go`, `app/os_wayland.go`): refresh the
  rendering surface when the submitted frame size changes, even on an
  animation frame. On KDE Wayland a programmatic `app.Size` could leave the
  previous EGL buffer around the smaller content. Update the opaque and blur
  regions for the new surface size as well. `TestResizeOnAnimationFrame`
  covers resizing without a compositor sync.

- Hidden Wayland windows (`app/os_wayland.go`, `app/os_wayland.c`,
  `app/wayland_xdg_shell.{c,h}`): `xdg_wm_base` is bound at version 6 at most,
  instead of 1, so that the compositor reports a toplevel it no longer presents,
  minimized from its own title bar or task bar for one, in the `suspended`
  state. Upstream only knew of minimizing through `Perform`. The state
  of a toplevel configure becomes `Config.Suspended` with the xdg_surface
  configure that follows; resuming also ends `Minimized`. A suspended window
  acknowledges configures but draws nothing until it is shown again.
  The v4/v5 events `configure_bounds` and `wm_capabilities` get empty handlers,
  since libwayland calls a missing one through a null pointer. The glue was
  regenerated by wayland-scanner 1.22 from `stable/xdg-shell/xdg-shell.xml` of
  wayland-protocols 1.45 (interface version 7); the go:generate lines still name
  the system path. Compositors older than version 6 behave as before.

- Raising a window from outside it, as the messenger does from its tray icon:
  - `app/window.go`: `Window.Activate(token)` raises like `system.ActionRaise`,
    with an XDG activation token where the platform needs one.
  - `app/os_wayland.go`, `app/wayland_xdg_activation.{c,h}`: Wayland binds
    `xdg_activation_v1` and activates the surface with the token; without a
    token or the global nothing happens, as before (Wayland has no raise).
    The glue was generated like the xdg-shell one, from
    `staging/xdg-activation/xdg-activation-v1.xml` of wayland-protocols 1.45.
  - `app/os_x11.go`: `Run`, which runs on the caller's goroutine, flushes the
    X connection. Requests made from outside the event loop otherwise waited
    in Xlib's buffer until some other event woke the loop: a window raised
    from the tray stayed minimized, and `system.ActionClose` did not close a
    window until the pointer moved over it. `_NET_ACTIVE_WINDOW` carries
    source indication 2 (pager) instead of 0, which window managers treat as
    a legacy client.

- `app/os_windows.go`: once a window has been placed, `Configure` with options
  that change nothing but the title only sets the title. It used to place and
  show the window again from `config.Size`, which only `update` sets. The
  messenger changes its title often, and a window sometimes opened with a 0x0
  client area until maximized; this is the suspected cause, not a confirmed one.

- `app/window.go`: `Event` delivers the events a destroyed window left before
  creating a window again. A closing driver queues an invalid ViewEvent and
  then the DestroyEvent, but the DestroyEvent has already cleared the driver;
  the ViewEvent was delivered first, and the next `Event` call saw no driver
  and created a new window before the DestroyEvent came out. Every closed
  window thus left a ghost behind, with its display connection, XKB keymap and
  GPU context: about 290 KB of C heap per window on X11, found with glibc's
  mtrace, plus the driver memory. Every platform's driver queues the events in
  that order.

- `app/window.go`: a window that becomes suspended or minimized destroys its
  GPU context and draws nothing until it is shown again. In the messenger demo
  on Mesa, a minimized window then takes about 45 MB instead of 84 MB; shown,
  about 5 MB more. An earlier attempt was dropped because every restore seemed
  to leave 35 MB behind, but that was the ghost window above and glibc arenas
  never trimmed; with both fixed, six cycles stay flat.

- Blur layers (`paint.PushBlur`), for the messenger's floating message composer,
  which shows the chat history behind it blurred:
  - `internal/ops/ops.go`, `op/paint/paint.go`: the opacity layer op carries a
    blur radius (zero for `PushOpacity`); `DecodeOpacity` returns both.
  - `gpu/gpu.go`: a blur layer adds, where it is pushed, an operation filling the
    clip in effect there (a rounded rectangle, say). The layer is drawn to the
    layer atlas like an opacity layer, then halved in size a few times and grown
    back to half size, sampling with linear filtering, and that image fills the
    operation. This approximates a Gaussian blur with the existing blit shaders;
    no shaders were added. The atlas and the downsampled images use linear
    filtering, which composites 1:1 layers exactly as before. The downsampled
    images of a frame without blur layers are released. A render pass on an
    atlas page interrupted by a blur resumes with `LoadActionKeep`.
  - `gpu/gpu.go`: every step of the blur is exactly two to one from the layer's
    origin (an odd size reads a pixel past the edge, which the texture clamps),
    not a stretch by a fraction of a pixel. The size of a layer that changes
    each frame, as a menu's clip does while it opens, made the blurred image
    swim, and the text under the menu flicker. Test in the messenger:
    `TestBlurDoesNotSwimWithTheSizeOfItsClip`.
  - `gpu/gpu.go`: the operations of a blur layer are not clipped by the clip in
    effect at `PushBlur`, only by their own clips, as its documentation says:
    the layer is the backdrop as drawn, with its margin, not the part of it the
    clip shows. A menu opening from a bottom or a right corner moves the top or
    the left edge of its clip every frame, which moved the layer, and the text
    under the menu flickered. Test in the messenger:
    `TestBlurDoesNotSwimWithTheCornerAMenuOpensFrom`.
  - `gpu/gpu.go`: a full-screen opaque fill no longer drops earlier operations
    once there are layers, not only while one is open: layers index them.
  - `io/input/router.go`: operations inside a blur layer take no input and
    declare no semantics, since the layer repeats content drawn elsewhere.
  - Tests: `gpu/internal/rendertest` `TestBlur` (with `refs/TestBlur.png`),
    `io/input` `TestPointerBlurLayer`. `TestStrokedPathCoincidentControlPoint`,
    `TestPathReuse` and `TestStrokedRect` fail on llvmpipe with upstream v0.10.2
    as well.

- Masks of opacity (`paint.PushMask`), for the messenger's edges that fade out
  (the music player's running title, the wallet card emerging from its pill),
  which were drawn as strips, each a layer of its own opacity: steps showed,
  and the content was drawn again for every strip.
  - `internal/ops/ops.go`, `op/paint/paint.go`: `TypePushMask`/`TypePopMask`
    (added after the last op type, so none is renumbered) and a `MaskStack`.
    The paint operations between them multiply what the innermost layer drew
    so far by the alpha of their brush, where they paint; a linear gradient
    fades the layer smoothly. Only color and linear gradient brushes mask;
    image brushes, and masks outside any layer, are ignored. A layer pushed
    inside a mask is content of the masked layer.
  - `gpu/gpu.go`, `gpu/path.go`: a mask operation is an ordinary blit or cover
    of the existing shaders, drawn with the blend `Zero, OneMinusSrcAlpha` and
    one minus the brush's alpha, so that a pixel covered by c with alpha a
    keeps c*a + (1-c) of itself: outside a clip path's shape, inside its bounds,
    the layer stays as it was. No shaders were added (the shaders are compiled
    ahead in `gioui.org/shader`, DXBC included), and every backend already had
    these blend factors. The four pipelines of masks (blit and cover, for
    colors and gradients, in the layers' format only) are made the first time a
    frame masks. A mask is cut to its layer's bounds so far and never extends
    the layer; a popped layer extends its parent at once (as `packLayers` does
    later), so that a mask covers what nested layers drew. `createColorPrograms`
    makes its pipelines with `newColorPipeline`, shared with the masks.
  - Tests: `gpu/internal/rendertest` `TestMask` (with `refs/TestMask.png`):
    the fade is smooth in linear light, a clip path's corners are kept, what is
    drawn after the mask and a mask outside a layer are left alone. Run on
    llvmpipe through EGL (OpenGL ES) and through Vulkan (lavapipe); D3D11 and
    Metal not run.

- Masks of the window itself (`paint.PushWindowMask`), for the messenger in a
  browser: the canvas is cleared over a `<video>` of the page under it, and
  the controls are drawn over the hole.
  - `internal/ops/ops.go`, `op/paint/paint.go`: a byte more in `TypePushMask`
    and `TypePopMask` tells such a mask. `PushMask` is as it was: outside of
    layers it does nothing. `PushWindowMask` does nothing inside a layer.
  - `gpu/gpu.go`, `gpu/path.go`: `maskPipelines` keeps pipelines for the
    window's format beside those for a layer's, made when first used.
  - `paint.PushWindowHole`: a mask made only if its `WindowHole` says so. It is
    asked as the frame is drawn, which alone knows where in the window the
    hole lies, for a `<video>` of the page to be put there; inside a layer it
    is not asked, and what was drawn stays.
  - Tests: `gpu/internal/rendertest` `TestWindowMask`, `TestWindowHole`. D3D11
    and Metal not run.

- A new X11 window is set up completely before it is published
  (`app/os_x11.go`, `app/window.go`). `Run` runs on the caller's goroutine
  (see above), so `Window.Option` from another goroutine, such as setting a
  title while the window is still being made, reached `Configure` as soon as
  `SetDriver` had run. The atoms were still 0 then: `XSetTextProperty` went out
  with atom 0, and Xlib's default error handler ended the process with
  `BadAtom` in `X_ChangeProperty`, now and then at start. The initial
  `Configure(options)` also overwrote a title set meanwhile. `newX11Window` now
  sets the atoms, the keymap, maps the window and applies the initial options
  before `SetDriver`; `Window.init` applies options given while the driver was
  being made, as it does for actions.

- Emoji presentation in font selection (`text/gotext.go`): runs are split by
  face with an own copy of `shaping.SplitByFace`, which resolves a character
  followed by U+FE0F or the keycap mark U+20E3 to the emoji face (the one that
  has U+1F600) when that face has it, and keeps a combining mark in the face
  of what it combines with when that face has it. A character after the
  zero-width joiner U+200D is resolved the same way, for sequences such as
  🤵‍♀ that come without U+FE0F. `text/shaper.go`: `GlyphID.Notdef` tells
  the glyph drawn for a character no font has, so that the messenger can
  leave such emoji out of its picker. go-text picks faces rune by
  rune, so ©️, ↩️ or the keycaps #️⃣ and 1️⃣ were shaped from a text font,
  keycaps and sequences such as 🙂‍↔️ fell apart into wide runs of glyphs,
  and a one-line label cut them to "…". Test: `text` `TestEmojiPresentationFace`,
  skipped without a system emoji font.
  White space after an emoji is shaped with the text's face, not the emoji's
  (`splitByFace`, `resolveFaceAt` telling whether a character is drawn as
  an emoji): an emoji font's space is as wide as an emoji, 2550 units of
  2048 in Noto Color Emoji. go-text v0.3.4 shaped that space 0 wide, so
  that "👋 Привет" was drawn without its space; v0.3.5 shapes it as wide as
  it is, a gap of an emoji's width. What joins a sequence (U+200D, U+FE0F)
  is no white space and stays. `TestEmojiSpaceIsText`.
  A character drawn as an emoji is resolved without the script hint
  (`resolveEmoji`), which upstream's `dee6153c` gives the font map: with
  the script of the text around it, go-text prefers fonts of that script,
  and in a monospace query 👋 of "Привет, мир! 👋" came from Symbola, in
  outline, instead of Noto Color Emoji. The font map keeps what it
  resolved under each script, so this changes the script only for an
  emoji not resolved before; shaping lines of Cyrillic and emoji took as
  long as without it, within the noise.

- Color glyphs of the COLR table (`text/colr.go`, `text/gotext.go`): go-text
  returns a `font.GlyphColor` for them, which `Shape` and `Bitmaps` skipped,
  so that the emoji of Windows' Segoe UI Emoji were not drawn at all (Noto
  Color Emoji has bitmaps, and was). `Bitmaps` draws the layers of a COLR
  version 0 glyph, each an outline filled with a color of the font's first
  palette, once into an image at the glyph's size in pixels
  (`golang.org/x/image/vector`), kept in the bitmap cache, and shows it where
  `Shape` draws outlines. Layers in the color of the text go to `Shape`'s
  path. Tests: `text` `TestColorGlyphImage`, `TestColorGlyphBitmap`, skipped
  without a system font of such glyphs.

- COLR version 1 (`text/colrv1.go`): the tree of paints of a glyph
  (Noto-COLRv1, Fluent Emoji, the Segoe UI Emoji of Windows 11) is drawn on
  the CPU into the same image: outlines clip (`PaintGlyph`, nested ones
  intersect), solid colors and linear, radial and sweep gradients fill, as
  sources of `image/draw` that map a pixel back to the paint's font units,
  the transforms multiply into the matrix under them, and `PaintComposite`
  draws its two subtrees into layers and blends them: the Porter-Duff modes
  and the separable blend modes; hue, saturation, color and luminosity are
  drawn as source over. The image is as large as the glyph's clip box, or
  as the outlines of the tree. Variable paints are drawn as their default
  instance, the shaper setting no variation coordinates; the color of the
  text (palette entry 0xFFFF) is black in a paint. Tests: `text`
  `TestPaint…`, on outlines of their own, without a font.

- Emoji in bold, italic and monospace text (`text/gotext.go`
  `shaperImpl.ResolveFace`): fontscan prunes the fonts that stand in for a
  family to the query's aspect, all families at once, so an emoji font,
  which has one weight, is found only when the typeface names it (the theme
  names Noto Color Emoji, not Segoe UI Emoji), and nothing stands in for
  `monospace` with emoji. A character that the face found does not have is
  looked for again in the regular aspect with the `emoji` family added; the
  query is kept in `shaperImpl.query` to return to. Test: `text`
  `TestEmojiFaceInBoldAndMonospace`.

- Apple Color Emoji (`text/gotext.go`): move the ink of its zero-origin
  sbix glyphs down by 1/8 em, matching the center measured with CoreText.
  At 32 px the bitmap spans -28 to +4 relative to the baseline. Advances,
  line heights and emoji sprites are unchanged. Test: `TestAppleColorEmojiBaseline`.

- Emoji as pictures (`text/emojiimages.go`, `WithEmojiImages`): an
  `EmojiImages` tells the emoji a text begins with and gives its picture at
  a size, as a set of sprites does. `shapeText` cuts such emoji out of the
  inputs before they are split by face, and lays each out as one glyph of a
  face that stands for the pictures among the shaper's: a square of 18/16
  of the text's size, 3/16 under the baseline, advancing 20/16 as the
  emoji of fonts do; the glyph's number is the picture's and one more, 0
  being the glyph of a missing character. `Bitmaps` draws the picture,
  asked for once at the glyph's size in pixels and kept in the bitmap
  cache. `EmojiPresentation` is exported for such a set to tell a lone ©
  or digit from an emoji the way the shaper does. Tests: `text`
  `TestEmojiImages…`.

- An emoji font of the program's own (`text/shaper.go` `WithEmojiFamily`,
  `text/gotext.go`): the family named draws, before the typeface's fonts,
  the characters that are emoji on their own and the emoji sequences.
  `emojiPresentation` tells the former: the supplementary planes'
  pictographs, the basic plane's Emoji_Presentation=Yes, and U+2600–27BF,
  which messengers draw as emoji whatever their presentation (Telegram sends
  a reaction's heart as a bare U+2764). Without the family they go to the
  query's emoji face, the one that has U+1F600, before a text font that has
  them in black. It is not one of the
  typeface's families: fontscan tries the families named before all that
  stand in for generic ones, so an emoji font named in the typeface would
  draw the digits, # and * of all text, which emoji fonts have for keycaps.
  Tests: `text` `TestEmojiFamily`, skipped without a second system font
  that has emoji, and `TestEmojiPresentation`.

Run the focused check from the project root:
`go test gioui.org/app/internal/xkb -run TestNonLatinShortcuts`.

- Pictures on the clipboard, for the messenger's message shots:
  `clipboard.WriteCmd{Type: "image/png"}` puts a PNG there instead of text.
  - `app/os_x11.go`: the window offers `TARGETS` and `image/png` while it owns
    a picture, and sends it for `image/png`; text targets are refused then.
    The PNG goes in one property: without INCR, a picture larger than the
    server's maximum request (BIG-REQUESTS makes it tens of megabytes) fails.
  - `app/os_wayland.go`: the data source offers `image/png` alone for a
    picture. It is written to the requestor's pipe in parts until all of it
    went, as a pipe takes only so much at once (text went in one write, which
    could be cut short too). The mime strings offered are freed.
  - `app/os_windows.go`, `app/internal/windows`: a picture goes on the
    clipboard in the registered "PNG" format, which keeps its alpha, and as a
    `CF_DIB` (`app/clipboard_image.go`, bottom-up BGRA) for other programs.
  - macOS, iOS and Android still take text only; js, see `clipboard_js.go`
    below.

- HTML on the clipboard beside text, for copying a rich message's blocks:
  `clipboard.WriteCmd.HTML` (`TypeHTML`, "text/html"), taken by
  `Router.WriteClipboardHTML`; a driver that can (`htmlClipboardWriter`)
  offers both, the others put the text alone.
  - `app/os_x11.go`: TARGETS has `text/html` while the window owns HTML,
    sent as it is. Checked live under XFCE with an Xlib reader of the
    selection.
  - `app/os_wayland.go`: the data source offers `text/html` beside the
    text types, and sends the HTML for it. Checked live by the maintainer
    on Wayland (2026-10-07): an article's text pasted into Obsidian kept
    its formatting and links.
  - `app/os_windows.go`, `app/clipboard_html.go`: `CF_UNICODETEXT` and the
    registered "HTML Format", its header of byte offsets and the fragment's
    comments around the document's body (`cfHTML`, `TestCFHTML`). Built
    for Windows here; the branch was then checked on Windows by its
    maintainer (2026-10-07).
  - `app/os_macos.go`: `NSPasteboardTypeString` and `NSPasteboardTypeHTML`.
    Not built here (macOS needs cgo); the branch was checked on macOS by
    its maintainer (2026-10-07).
  - iOS and Android put the text alone. Test:
    `TestQueueProcessWriteClipboardHTML`.

- Files and pictures read from the clipboard, for Ctrl+V in the messenger:
  `clipboard.ReadCmd.Types` (`TypeText`, `TypeURIList`, `TypePNG`), the
  event's `Type` the first the clipboard has, empty for none; a read always
  ends with an event (before, an empty clipboard left it waiting).
  - `app/os_x11_clipboard.go`: TARGETS, then the type; INCR for large data
    (`PropertyChangeMask` on the window). Checked live under Xvfb with xclip:
    a 3.9 MB PNG, a uri-list, text, and a copy inside the window.
  - `app/os_wayland.go`: the selection offer is kept with all its types,
    and the type chosen at the read.
  - `app/os_windows_clipboard.go`: `CF_HDROP` as a uri-list, the "PNG"
    format, else `CF_DIBV5`/`CF_DIB` encoded as PNG (`dibToPNG`).
  - macOS, iOS and Android read text only. Tests: `TestClipboardReadTypes`,
    `TestDIBToPNG`, `TestURIListOfWindowsPaths`.

- Files dragged from other programs (`app/drop.go`, `DropEvent`), for the
  messenger's areas that files are dropped on over a chat. A drag over a
  window is told with `DropEnter`, `DropMove` and then `DropLeave` or `Drop`,
  the position in pixels of what the program draws, and the local files as
  soon as they are known. Only drags of files are told of; the window takes
  them as a copy.
  - `app/window.go`: the events wait in order among the window's others,
    after a `ConfigEvent`; a move after a move replaces it, keeping the files
    it told. The fallback decorations are taken off the position.
  - `app/os_windows_drop.go`: an OLE `IDropTarget`, a COM object whose
    methods are `syscall.NewCallback`s, registered for the window after
    `OleInitialize` on its thread and revoked on `WM_DESTROY`. The files are
    the `CF_HDROP` of the data object, which Windows gives with `DragEnter`.
    OLE asks `DragOver` again and again while the pointer stays; a point
    that did not change is not told. On 64-bit Windows the POINTL the
    methods take by value is one argument of a callback; 32-bit Windows
    would split it, and gets no drop target (`os_windows_nodrop.go`).
  - `app/os_x11_drop.go`: XDND version 5 as a target: `XdndAware` on the
    window, a status answered to each position, the files read by converting
    `XdndSelection` to `text/uri-list` at the first position (with its time),
    so that they are known before the drop; a drop that comes first waits
    for them, then `XdndFinished`. More than three types are read from
    `XdndTypeList`.
  - `app/os_wayland_drop.go`, `app/os_wayland.go`: the data device's enter,
    motion, leave and drop, which did nothing. An offer with `text/uri-list`
    is kept while it is over a window (`flushOffers` spared it), accepted as a
    copy, and read at once in the background, the result coming back through
    the window's event loop like the clipboard's; a drop that comes first
    waits for it, then `wl_data_offer_finish`. A leave after such a drop does
    not end it.
  - `uriListPaths` reads `file://` URIs of this machine (none, `localhost` or
    its name as the host). Tests: `TestURIListPaths`, `TestDropEventsQueue`.
    Checked live on Windows 10 (19044), with a drag through OLE, and by the
    maintainer on X11 and Wayland: the areas show as the drag comes over the
    window and go when it leaves, and a picture dropped on the area of
    photos goes as a photo.

- `pointer.Event.Wheel` tells a mouse wheel's notches from a touchpad's
  scrolling and from kinetic scrolling, which Gio sent alike, so that a list
  can glide by a notch and follow the fingers at once
  (`gio-mw/widget/scroll`). Upstream Gio has no such field; `gio-mw` reads
  it, and so builds with this fork only.
  - `app/os_wayland.go`: set when the frame had a wheel's notches,
    `wl_pointer.axis_value120` (`wl_seat` 8) or `axis_discrete` (before),
    which only a wheel sends; a touchpad (`axis` alone) and the fling Gio
    makes after `axis_stop` leave it unset.
  - `app/os_x11.go`, `app/os_x11_xi2.go`: set for the buttons 4 to 7 and for
    the smooth scrolling of a device that is no touchpad, unset for a
    touchpad's (XInput 2, below). Without XInput 2 the core protocol tells
    scrolling only as those buttons, which a touchpad's driver presses too,
    and it is always set.
  - `app/os_windows.go`, `app/wheel.go`: set when the `WM_MOUSEWHEEL`
    distance is of whole notches of 120 (`isWheelDelta`), which Windows
    joins when the wheel turns fast (−240, −360); a precision touchpad, its
    inertia and a free-spinning wheel send finer distances. Test:
    `TestIsWheelDelta`, with distances measured on Windows 11.
  - `app/os_macos.m`, `app/os_macos.go`: set when the `scrollWheel:` event
    has no `hasPreciseScrollingDeltas`, a wheel's notches; a trackpad's
    scrolling and its momentum leave it unset. Their distance, in rows, is
    multiplied by 40 (it was 10, which scrolled a notch by a few pixels).
    Before, `gio-mw` took a trackpad's fast swipe (40 pixels or more) for a
    wheel and glided it, late and jerky.
  - Android, iOS and js leave it unset; `gio-mw` tells a notch there by its
    size, as before.

- `pointer.Event.Continuous` tells scrolling by the motion of a device, a
  trackpoint's say, from a touchpad's, so that a list can scale the two
  apart (`gio-mw/widget/scroll`, `ContinuousScale`): a trackpoint stops when
  the stick is let go, with nothing like a touchpad's kinetic scrolling.
  - `app/os_wayland.go`: set when the frame's `wl_pointer.axis_source` is
    `continuous`, which libinput reports for a trackpoint's scrolling and a
    mouse's with a button held. The source was ignored before. Gio makes no
    fling after it (below, "A wheel's notch is 120").
  - Other platforms leave it unset. On X11, XInput 2 tells no source of
    smooth scrolling.

- `app/os_wayland.go`: the fling after a touchpad's scrolling draws at
  once when it starts (`gio_onPointerFrame`, `flushFling`). It moves on
  only in `draw`, and upstream asks for no frame when it starts: a window
  that had drawn the last frame of the scrolling before `axis_stop` came
  waited for no frame callback, and the fling stood still until the
  pointer moved, which ends it. It went on only when the fingers left
  while a frame was still being drawn, so it came often where frames
  take long (the history) and seldom where they are quick (settings, the
  article window). Checked live by the maintainer on a Wayland host
  (2026-10-07): the fling goes on in the article window and the settings
  as in the history.

- Smooth scrolling on X11, through XInput 2.1, which upstream Gio does not
  take: a touchpad scrolled by the notches of a wheel the server made of it,
  in steps of a notch.
  - `app/os_x11_xi2.go`: a window selects the XInput 2 events of the master
    pointers (`XI_ButtonPress`, `XI_ButtonRelease`, `XI_Motion`, `XI_Enter`)
    and, on the root window, the changes of devices (`XI_DeviceChanged`,
    `XI_HierarchyChanged`). The server then sends the window no core
    pointer events, so it takes its buttons and moves from XInput 2 too,
    through the same code (`pointerButton`). A motion's scroll valuators,
    running totals, scroll by their change from the last value, in units of
    the valuator's increment, 120 of Gio's scroll units each, a notch's two
    core button events of 60: a wheel scrolls as far either way. The buttons
    4 to 7 the server emulates from them (`XIPointerEmulated`) are skipped;
    other emulated buttons, a touchscreen's, are not. The last values are
    forgotten when the pointer enters, as it scrolled elsewhere meanwhile,
    and for the device the master switches to; what is known of the devices,
    when they change. The first event after that has nothing to scroll
    from, and a wheel's first notch would be lost: the buttons the server
    emulates from that one event scroll in its stead (`countsEmulated`).
    Asking the server for the valuators' values instead, as Qt does, races
    with the events already queued. A touchpad is told by the properties its driver sets,
    `libinput Tapping Enabled` or `Synaptics Off`, as GTK does, and its
    scrolling has `Wheel` unset. A motion that only scrolls does not move
    the pointer.
  - libXi is loaded with `dlopen` (`libXi.so.6`), as GL and Vulkan are, and
    its types are declared there rather than taken from `XInput2.h`: neither
    running nor building needs it. Their sizes and the offsets of their
    fields were checked against libXi 1.8.1's header on amd64. Requests about
    a device run under an error trap: Xlib's default handler ends the
    process on an error, as a device unplugged meanwhile makes. Without
    libXi, without XInput 2.1 on the server, or with `GIO_X11_NOXI2` set, a
    window takes the core events as before. `GIO_X11_XI2_TRACE` logs what is
    known of the devices and the scrolling events.
  - Kinetic scrolling after a touchpad's, as Gio makes it on Wayland after
    `axis_stop` (`xi2Fling`, `app/xi2scroll.go`): X11 does not tell when the
    fingers leave. libinput ends a scroll with a stop, which
    xf86-input-libinput passes on as no change and the server drops: of 943
    scroll events of a real touchpad, one was. A pause of 40 ms in a
    touchpad's scrolling stands for it (`xi2FlingPause`): it sends an event
    every 7 to 9 ms, and pauses of more than 40 ms came 4 times in 529, when
    the fingers all but stopped, too slowly to fling; 40 ms is also
    `fling.Extrapolation`'s longest gap within a gesture. The event loop
    waits for that pause (`xi2FlingWait`), then the velocity of the last
    100 ms starts `fling.Animation` and its steps scroll on each frame. A
    new scroll, a wheel's or a touchpad's, or a press stops it. Replayed
    through it, a real touchpad's swipes of 720 to 1016 pixels went 296 to
    1571 further, and its slow scrolls 0 and 79. Fingers that stop at speed
    and stay on the touchpad fling too, as nothing tells them from a lift.
  - xf86-input-libinput 1.4 (Linux Mint 22) gives its scroll valuators an
    increment of 120: a wheel's notch is 120, a touchpad's 15 of libinput's
    units, 8 each. `gio-mw/widget/scroll` scales a touchpad's 20 units on
    X11 by 0.375, to scroll 2.5 pixels for each of libinput's units, as on
    Wayland.
  - Tests: `TestXI2Valuators`, `TestXI2Scroll`, `TestXI2FirstNotch`,
    `TestXI2Fling` (`app/xi2scroll.go`). Checked live on X11 (Xorg 21.1, XFCE, in
    VirtualBox) with XTEST: buttons, drags, out of the window too, the
    context menu and a wheel's buttons, the same as with the core events;
    and with devices made through uinput, through libinput 1.25 and
    xf86-input-libinput 1.4: a wheel scrolls a notch for each notch, the
    first one too, a high-resolution wheel an eighth for each eighth, and a
    two-finger touchpad, told as one, at once, 20 mm by about 500 pixels,
    as libinput's 200 units scroll on Wayland.

- Window icons (`app.Icon`), for the messenger's logo in taskbars and window
  switchers when the binary is not built by gogio with a resource icon:
  - `app/window.go`, `app/os.go`: `Icon(images...)` passes square images of
    several sizes in an unexported `Config.icon`, which a driver applies and
    does not keep; `iconPixels` turns one into ARGB words.
  - `app/os_wayland.go`, `app/wayland_xdg_toplevel_icon.{c,h}`: Wayland binds
    `xdg_toplevel_icon_manager_v1` and gives every size as a `wl_shm` buffer
    of an anonymous file in `XDG_RUNTIME_DIR`. The icon, its buffers and the
    file go right after `set_icon`, as the protocol allows. Without the global
    the compositor goes on taking the icon from the desktop entry of
    `app.ID`. The glue was generated by wayland-scanner 1.22 from
    `staging/xdg-toplevel-icon/xdg-toplevel-icon-v1.xml` of wayland-protocols
    1.49.
  - `app/os_x11.go`: `_NET_WM_ICON`, leaving out sizes that would make the
    request longer than the server takes.

- `gpu/gpu.go`: align a blur capture's top-left to the pixel grid of its
  deepest downsampling level before packing layers. Moving an entire
  capture (a bottom-anchored menu changing height) otherwise changed the
  sampling phase and made static text flicker. This complements the earlier
  exact 2:1 resampling and the separation of capture/composite clips; neither
  is reverted. The visible composite keeps its original clip, and only up
  to one grid cell of capture padding is added at the top/left.
  `ui.TestBlurDoesNotSwimWhenMenuCaptureMoves` checks fixed screen pixels
  through one-pixel shifts and across a grid boundary.

- A driver for Haiku, which upstream Gio has none for (October 2026; how to
  build and what was checked: `docs/PLATFORMS.md`, "Haiku"):
  - `app/os_haiku.go`: windows, input, the clipboard and cursors, through
    `libgiohaiku.so`, opened with `dlopen` (Go's internal linker, the only
    one that links for Haiku, takes no C++). Each window's events wait in a
    queue in the library, which the window's goroutine reads.
    `HaikuViewEvent` carries the `BWindow`. `GIO_HAIKU_TRACE=1` prints the
    events given to Gio and slow frames; `GIO_HAIKU_INPUT` names a file of
    input commands, for tests without a screen (`raw CODE MODIFIERS TEXT`
    for a key with modifiers, as shortcuts are). Files dragged from Tracker
    are `DropEvent`s: the view takes a drag whose message has `refs` from
    its moves, keeps the files' paths for `gh_window_drop_paths`, and tells
    of the drop from the dropped message. Shortcuts name keys by the US
    layout's character, punctuation too. A click activates its window,
    which the app_server leaves to a `B_WILL_ACCEPT_FIRST_CLICK` window. `HaikuLaunchArgs` returns the
    arguments the roster gave in a `B_ARGV_RECEIVED` message
    (`gh_launch_args`, `GH_ABI` 5), as it does to a program it starts for a
    click on a notification.
  - `HaikuPlaceEvent` and `HaikuDesktopEvent` (`GH_ABI` 6): where the
    window's content is on the screen, at each move (`BWindow::FrameMoved`,
    `GH_EV_MOVE`) and once after `HaikuViewEvent`; and what the desktop
    shows behind the windows (`gh_window_desktop`): the screen's size, the
    desktop's color and the wallpaper of the current workspace, its file
    and how Tracker places it, read from the `be:bgndimginfo` attribute of
    the desktop's directory. It is sent once after `HaikuViewEvent`, and
    when the attribute changes (a node monitor of the window), another
    workspace is switched to or the screen changes (`GH_EV_DESKTOP`). The
    app_server has no blur and shows nothing through a window: KomaruGram
    draws the blurred wallpaper behind its window by these. `app/window.go`
    gives the program such events of a driver as they are (`passedEvent`),
    the last of each kind one after another; an event it did not know made
    it panic. Checked on Haiku R1/beta6: the events come at the start and
    at a move by `hey`; a change of the wallpaper and of the workspace is
    not checked.
  - A window without the system's frame (`Decorated(false)`,
    `B_NO_BORDER_WINDOW_LOOK`) can be moved and resized (`GH_ABI` 7), for a
    program that draws its own frame: a press on what the program made an
    area of `system.ActionMove` has the window follow the pointer until the
    release (`gh_window_start_move`, the view's `MouseMoved`), and a double
    click there zooms it or puts it back; the right and the bottom edges,
    5 pixels, and the corner between them resize it within its limits,
    with the cursors of it. The press and the release of such a drag are
    not given to the program. Leaving fullscreen gave every window the
    system's frame; it keeps the one it had. Taking the system's frame off
    a window, or giving it back, keeps the window where the user sees it:
    a `BWindow` is its content, with the tab and the border around it, so
    the look alone made the window smaller by them, and with them again
    larger. The content takes the place of the frame
    (`BWindow::DecoratorFrame`) when it goes, and gives it back when it
    comes.
  - `app/gl_haiku.go`: OpenGL 3.3 core through OSMesa into memory, drawn
    into an `SRGB8_ALPHA8` texture and blitted to OSMesa's linear
    framebuffer undecoded; the context is `Shared` and keeps a vertex array
    bound. `BGLView` and Haiku's EGL were tried first and do not work for
    this (see `docs/PLATFORMS.md`).
    `Release`, which a minimized window's `destroyGPU` calls too, destroys
    the OSMesa context with its window-sized buffer and the shown frame
    (`gh_gl_release`); `Lock` makes them anew.
  - `newHaikuWindow` holds its goroutine on its thread from making the
    `BWindow` to `Show`: a `BWindow` is locked by the thread that makes it
    until it runs, and the calls in between lock it.
  - `app/internal/haiku/{giohaiku.h,giohaiku.cpp,build.go}`: the library, in
    C++ on the Be API: a `BApplication` thread, a `BWindow` and `BView` for
    each window, frames shown by the window's thread from a `BBitmap`;
    `build.go` builds it (`go run build.go -cxx ... -o libgiohaiku.so`).
    The `BApplication`'s signature is the one in the program file's
    resources when it has one, else `application/x-vnd.<ID>`.
  - `internal/gl/gl_unix.go`: built for Haiku too, loading GL from
    `libOSMesa.so.8`; Haiku reads the extensions with `glGetStringi`, as
    macOS, its core profile having no `glGetString(GL_EXTENSIONS)`.
  - `gpu/headless/headless_haiku.go`: an OSMesa OpenGL 3.3 core context,
    loaded with `dlopen`, without a `BApplication`, window or bridge
    library. A one-pixel default framebuffer makes the context current;
    Gio renders into its own sRGB texture. Calls stay on their OS thread,
    and release unbinds the context before destroying it. The Haiku-only
    `TestHaikuHeadlessContexts` checks colors across alternating contexts
    and repeated creation/release; it fails without the backend.
    Both files have explicit `//go:build haiku` tags: upstream Go does not
    recognize Haiku as an OS, so the filename suffix alone does not exclude
    them from Linux and other builds.

- Windows 7 (built with the Go of
  [go-legacy-win7](https://github.com/thongtech/go-legacy-win7): Go itself
  has not run there since 1.21):
  - `app/os_windows.go`, `app/internal/windows`: where there is no
    `EnableMouseInPointer`, before Windows 8, the mouse comes as
    `WM_MOUSEMOVE`, `WM_LBUTTONDOWN` and the like, handled as upstream did
    before it took up the pointer input in 2025 (809a6d0dc7fe), with the
    fourth and fifth buttons and `WM_CAPTURECHANGED`. `EnableMouseInPointer`
    returns `ErrNoPointerInput` there; it used to panic when the window was
    made. The wheel of the pointer input reads its buttons from the
    pointer, the mouse's from the buttons held. `TestWithoutPointerInput`,
    `TestMouseButtonMessages`.
  - `app/d3d11_windows.go`: a device lost before it presented a frame turns
    the devices made from then on to WARP, Direct3D's software rasterizer:
    the Direct3D 11 of VirtualBox's driver for Windows 7 makes a device of
    feature level 11_0 and loses it on the first `Present`
    (`DXGI_ERROR_DRIVER_INTERNAL_ERROR`). `GIO_D3D11_WARP=1` turns to WARP
    from the start, for a driver that draws wrong without failing.
    `TestDeviceLostBeforePresentTurnsToWARP`.
  - `app/d3d11_windows.go`, `app/gpufailed_other.go`: `GPUFailed` reports
    whether windows are drawn by WARP because the driver failed (or
    `GIO_D3D11_WARP=1`); false elsewhere. The messenger runs the browsers it
    drives without the GPU then.
  - `app/window.go`: a device lost on `Present` is let go and the next frame
    drawn with a new one, as a device lost while drawing is; the window used
    to close with "GPU device lost". `TestDeviceLostOnPresentDrawsAgain`.
  - `gpu/gpu.go`, `internal/d3d11/d3d11_windows.go`: a device lost while a
    frame makes its resources is returned from `Frame` as `ErrDeviceLost`,
    and the window draws again with a new device. The frame panics on any
    failure to make them, and the Direct3D 11 of VirtualBox's driver for
    Windows 7 without Aero removes the device now and then
    (`DeviceCreateBuffer: 0x887a0005`, `DXGI_ERROR_DEVICE_REMOVED`): the
    panic ended the process. `d3d11.ErrorCode` tells such codes by its
    `DeviceLost`; other panics go on. `TestDeviceLostInAFrameIsReturned`,
    `TestOtherPanicsInAFrameGoOn`.
  - `app/os_windows.go`, `app/internal/windows/translucency.go`,
    `app/glass_windows.go`, `app/glass_other.go`: `BlurBehind` is Aero's
    glass on Windows 7, where there is no acrylic: `DwmEnableBlurBehindWindow` over all of the window,
    the region named (the system keeps the one given before, the empty one
    of a transparent window). The glass is drawn behind the content of a
    window with the system's frame too, so it is granted to one, and
    `FrameBlurs` tells the application, which keeps the frame. Transparency
    is granted only while the desktop is composed (`DwmIsCompositionEnabled`):
    under Windows 7's Basic and Classic themes a window is opaque, and what
    it leaves transparent would be black; `WM_DWMCOMPOSITIONCHANGED` grants
    or takes it as the theme changes. `Transparent` is now kept as wanted
    and granted, as `BlurBehind` was. `TestGlassBlursWithTheFrame`, which
    needs the desktop's session (over SSH it sees no composition and skips).

- `app/os_windows.go`: a character beyond the Basic Multilingual Plane, an
  emoji say, which comes as two `WM_CHAR` of a surrogate pair from
  `SendInput`, on-screen keyboards and the like, is put together and
  inserted. Each half failed `unicode.IsPrint` and was dropped. Found on
  Windows 7; the code is the same on every Windows. `TestCharOfSurrogatePair`.

- `app.SoftwareRendered` reports whether windows are drawn by a software
  rasterizer, for the messenger to turn animations off by default
  (`preferences.Store.DefaultMotionOff`). `driver.Caps.Software` is set by the backends:
  OpenGL from `GL_RENDERER` (llvmpipe, softpipe, swrast's "Software
  Rasterizer", SwiftShader, Apple's software renderer, Windows' "GDI
  Generic"; `TestSoftwareRenderer`), Direct3D 11 from the adapter of the
  device (`d3d11.IsSoftware`: Microsoft Basic Render Driver, vendor
  0x1414, device 0x8c, which WARP is, whether asked for or as the system's
  only adapter). Vulkan never picks a CPU device for a window, and Metal has
  none. `gpu.Software` reads it of a `GPU`; `app/window.go` stores it when
  a window makes its GPU and invalidates the window when it changed, so the
  frame laid out before is laid out again. Checked on Linux with llvmpipe;
  WARP not checked.

- `io/key`, `io/input`, `app/internal/physical`, and desktop/web key backends:
  `Event.Physical` and `Filter.Physical` expose unshifted US hardware positions
  independently of text and logical names. XKB key names, Windows scan codes,
  macOS key codes and DOM codes feed a common vocabulary; unsupported positions
  remain empty. Existing logical filters and IME composition remain unchanged.
  Tests compare platform mappings and dispatch real US/Dvorak/Russian/German XKB
  maps, including modifiers and Shift. Messenger command remapping uses these
  filters; text editing keeps the logical event stream.

- `io/input/router.go` (`Router.Frame`): a frame that removes the focused
  handler, which drops the focus, asks for another frame at once. Upstream
  drops it silently, and a widget that takes the keyboard when nobody holds
  it (the messenger's message field, as Telegram Desktop's) saw that only
  at the next event. `TestKeyLostFocusWakes`.
- `widget/editor.go`, `widget/selectable.go`, `widget/text.go` (`arrow`):
  the left or right arrow without Shift collapses a selection to its edge
  on the side of the arrow, the caret going no further, as GTK, Qt and the
  browsers have it. Upstream cleared the selection and moved the caret a
  step from where it was, which Select All leaves at the start of the text:
  the right arrow put it after the first character; and the editor did not
  take the left arrow there at all, the caret being at the start, so the
  selection stayed. With a selection, the editor takes the arrows at either
  end of the text. `TestArrowCollapsesSelection`.
- `widget/editor.go` (`command`): Ctrl with the left or right arrow moves
  the caret by one word, and returns. Upstream (`ab27d6c3`, then `a185e063`)
  moves it by a word in the Ctrl branch and lets the shortcuts fall through
  to the arrows, which move by a word again wherever Ctrl is also
  `ModShortcutAlt`, as on Linux and Windows: in upstream's main of
  16 December 2026 Ctrl+Left in "one two three" from the end puts the caret
  at 4, not at 8. The fall-through is kept here, for Ctrl+Backspace and
  Ctrl+Delete to delete a word (`TestEditorDeleteWordShortcut`); the arrows
  are not let through it (`TestEditorCtrlArrowMovesOneWord`). Not reported
  upstream.
- `layout/list.go` (`List.init`): a list whose child panicked in an earlier
  frame starts again, instead of panicking with "unfinished child". The
  messenger drops a frame whose layout panicked and draws the next one, but
  a list the panic left in the middle of a child panicked in every frame
  after it, and the window never came back. A nested Layout of the list,
  in the same frame (the same `gtx.Now`), still panics.
  `TestListAfterPanickedChild`.
- `widget/editor.go` (`Editor.HideText`, `Editor.PaintText`): an editor can
  leave its glyphs out of `Layout` and have the caller paint them, as the
  messenger's message field does to show the formatting of what is typed
  (bold, italic, links) the way Telegram Desktop's field shows it: parts of
  the text drawn over, slanted or in another color, by the regions the
  editor reports. Upstream's editor paints all of its text in one material.
- `text/shaper.go` (`Glyph.RunAscent`, `Glyph.RunDescent`), `text/gotext.go`
  (`runLayout.ascent`, `descent`): a glyph also tells the ascent and descent
  of its own run, its font's, beside its line's (`Ascent`, `Descent`, the
  highest runs'). A line is as high as its highest run: the messenger's
  history keeps, from a message laid out at one width, how high its lines
  would be at another (`internal/messenger/ui/row_profile.go`), and a Latin
  letter on a line with an emoji told the emoji's height in `Ascent`.
  Upstream has the line's alone.
- `gpu/gpu.go` (`drawOps.buildPaths`, `uploadSharedVerts`), `gpu/path.go`
  (`pathData`): the paths new in a frame are drawn from one vertex buffer of
  the frame, each from its offset in it. Upstream made a buffer of every
  such path (`NewImmutableBuffer`) and deleted it at the end of the next
  frame without it; a path recorded anew in each frame, as most of a UI is,
  cost one each frame: about 10,000 in the first 15 s of the messenger's
  demo with a GIF playing, about 50 with the shared buffer.
  - The shared buffer is `vertCache` as collecting the frame left it: the
    vertices are built there anyway, and a path keeps where its own start
    (`pathOp.verts`), so nothing is copied. It is uploaded once a frame,
    as much of it as the frame filled (`Buffer.Upload`: OpenGL
    `glBufferSubData`, Direct3D 11 `UpdateSubresource`, Vulkan and Metal
    through a staging buffer). Uploading the whole buffer, for OpenGL to
    give it new storage, cost more than it saved: after a large frame the
    buffer stays large for a while.
  - A path met again in the next frame is in ops kept over frames: it gets
    a buffer of its own then, from its vertices in the `vertCache` of the
    frame before, which is kept for this, and stays in the cache as
    upstream's did.
  - The buffer grows by powers of two. It shrinks, with both `vertCache`s,
    only in every 600th frame (about 10 s at 60 Hz), to the most the 600
    frames before needed, once that is less than a quarter of it (64 KiB
    at least): frames whose need went up and down across a quarter made
    the buffer and the slices anew every few frames, and with every 60th
    frame a large one now and then (scrolling, a page opening) made them
    grow anew after each, 330 kB of garbage a frame. A `vertCache` grows
    at least twice where it must, not by the quarter appending gives a
    large slice, and starts each frame as large as the buffer.
    `TestLargeFramesNowAndThen`.
  - Measured on Linux with a hardware GPU (a laptop with an i5-12500H,
    NVIDIA's driver 610.43 and Mesa both loaded): `Benchmark1000Circles`
    4.02 → 2.65 ms, `BenchmarkDrawUI` 1.27 → 1.09 ms,
    `BenchmarkDrawUITransformed` 3.71 → 3.46 ms; the benchmarks without
    new paths as before. The first version, which copied the vertices into
    a slice of their own and uploaded the whole buffer, had
    `BenchmarkDrawUITransformed` at 3.99 ms, for the copy of its 4 MB of
    vertices a frame. In the messenger's demo a frame took 3.00 → 2.62 ms
    on average, `buildPaths` 0.48 → 0.07 s of CPU over 15 s.
  - `TestPathKeptOverFrames` draws a path of kept ops beside new ones,
    first in the frame the buffer shrinks in after a large first frame.
- `gpu.Device`, `app.GPUInfo` (`gpu/internal/driver.Caps.API`, `Device`,
  `Driver`, `VendorID`, `DeviceID`): the graphics API, the device and the
  driver windows are drawn with, with the device's PCI ids where the API
  tells them (Vulkan, Direct3D 11), for a program to know which device
  drew, as the API names them: OpenGL's `GL_VERSION` (parted into the API
  and what the driver adds) and `GL_RENDERER`, Direct3D 11's adapter with
  its vendor's and device's ids and its driver's version
  (`CheckInterfaceSupport` for `IDXGIDevice`, as Chromium asks it), Vulkan's
  physical device with its versions of Vulkan and of the driver (NVIDIA's
  in its own packing), Metal's device name. `app.GPUInfo` is the GPU made
  last for a window, as `app.SoftwareRendered` is. The messenger's settings
  and profiler show it: on a machine with two GPUs nothing else told which
  of them drew, since the libraries of both are loaded and Go's CPU profile
  shows no C frames. `gpu/headless` `TestDevice`, on Linux with OpenGL and
  with Vulkan on lavapipe (EGL hidden by `__EGL_VENDOR_LIBRARY_FILENAMES`);
  `gpu/internal/opengl` `TestSplitGLVersion`; Direct3D 11 told "NVIDIA
  GeForce RTX 5060 (10de:2d05), driver 32.0.16.2114" on Windows. Metal not
  compiled.
- `internal/vk/vulkan.go` (`compositeAlpha`): a swapchain's images are taken
  with premultiplied alpha where the surface allows it. Upstream took the
  first mode the surface has, the opaque one, saying rendering is always
  opaque; on Wayland Mesa then gives the compositor images without alpha,
  and a transparent window drawn with Vulkan was opaque, without its blur
  behind (KWin, Intel through Mesa 26.1.6). EGL's surfaces have alpha
  already. It applies to Android's Vulkan as well; an opaque window paints
  every pixel opaque and looks the same. `TestCompositeAlpha`; not seen on
  a screen yet.
- `internal/vk/vulkan.go`, `gpu/internal/vulkan/vulkan.go`: the Vulkan
  backend allocates no Go memory for each command a frame records, and
  reuses the images of textures let go. On a laptop (Intel ADL GT2, Mesa
  26.1.6, KWin) a messenger drawing GIFs spent 1.36 s of CPU per 15 s on
  Vulkan against 1.00 s on EGL, and made 10 MB/s of garbage against 7.
  - The wrappers of `internal/vk` passed C pointers to Go memory: a
    barrier in a slice of one, a viewport, the `pImageInfo` of a write of
    a descriptor, a descriptor set, the swapchain and index of a present,
    the clear color, the command buffer of a submit. cgo moves memory such
    a pointer points to to the heap, about 150 allocations a frame. The
    structures go by value now, and C points to its copy:
    `CmdImageBarrier`, `CmdBufferBarrier` (for `CmdPipelineBarrier`),
    `UpdateDescriptorSetImage`, `UpdateDescriptorSetBuffer`,
    `CmdBindDescriptorSet`, and the copies and blits of one region.
    `BenchmarkDrawUI` on lavapipe: 270 allocations a frame to 11,
    `Benchmark1000Circles` 62 to 5, `BenchmarkDrawUICached` 115 to 9.
    `TestVulkanFrameAllocs` (`gpu/headless`).
  - A texture made each frame, as a frame of an animation is, made a
    sampler, an image and its memory (`vkAllocateMemory`), and let them
    go a frame later (`vkFreeMemory`): 0.9 s of the 15 on the laptop.
    Samplers are now the backend's, one for each set of filters, and an
    image let go, with its memory, view and framebuffer, is kept once the
    frames that drew with it are done, for a texture of its format, size,
    mipmaps and usage made after it; one not taken for three frames is
    destroyed, as are the oldest beyond 64 MB of them (a bound of sixteen
    was passed by a list of GIFs, two dozen new frames a frame, which made
    and freed memory as before: `TestManyTexturesReuseImages`). `TestTexturesReuseImages`;
    `BenchmarkDrawNewImages` (four new images a frame): 145 allocations a
    frame to 21. On lavapipe memory is malloc's, and the CPU it saves is
    to be measured on a GPU.
  - Measured on the laptop after it, on Intel, the window still took
    25-35% more CPU on Vulkan than on OpenGL (1.30-1.43 s against
    1.02-1.08 s per 15 s), in many small calls to C: the gpu package binds
    the pipeline, the vertex buffer, the viewport and the textures for
    each draw, and the backend made a call for each, wrote a new
    descriptor set, pushed each range of push constants in a call of its
    own, and made a barrier and a blit from Go for each mipmap level. Now
    `Backend.bound` keeps what the command buffer has bound, cleared with
    each new one, and leaves out a bind of the same pipeline, vertex
    buffer or viewport; a texture bound again marks nothing; a descriptor
    set written in the frame is taken again by the draws with the same
    textures and buffers (`descPool.written`); `vk.CmdPushConstantRanges`
    pushes every range in one call, and `vk.CmdGenerateMipmaps` makes the
    levels in C. Calls to C a frame on lavapipe: `BenchmarkDrawUI` 606 to
    405, `Benchmark1000Circles` 156 to 100, `BenchmarkDrawNewImages` 104
    to 38. `TestDrawsBindOnce`, `TestVulkanMipmaps` (an image drawn at a
    sixteenth samples its levels).
- `app.SetGraphics`, `app.GraphicsChoice`, `app.VulkanDevices`
  (`app/graphics.go`, `app/vulkan_wayland.go`, `app/os_wayland.go`,
  `internal/vk/drivers.go`): on Wayland the program chooses the graphics
  API windows are drawn with, and the Vulkan device. Upstream tried EGL,
  then Vulkan, and gave Vulkan every driver of the system; on a laptop
  whose discrete NVIDIA was asleep, the first window drawn with Vulkan
  waited seconds for it to wake up, though the Intel one drew (1.6 s of
  the kernel in `vulkaninfo`, none with `VK_LOADER_DRIVERS_SELECT=*intel*`).
  - `waylandContexts` tries the chosen API first and the other where it
    fails; the automatic choice, `GraphicsAuto`, tries Vulkan first
    (`waylandVulkanFirst`), where upstream tried EGL. Measured on a laptop
    (Intel ADL GT2, Mesa 26.1.6, KWin) after the changes to the Vulkan
    backend below, Vulkan drew with as much CPU as OpenGL, and the process
    took 140 MB less of mapped files (Mesa's OpenGL with LLVM): 159 MB of
    RSS against 313 with one window, 554-565 against 690-700 with four;
    each window's own VkDevice costs 4-5 MB more of anonymous memory.
    Where Vulkan cannot draw, the first window falls back to EGL and
    `Graphics.VulkanFailed` keeps the others from trying it. X11 stays on
    EGL. `TestWaylandContexts`, `TestWaylandVulkanFailed`.
  - The windows on Wayland share an instance of Vulkan made with the
    device chosen (`acquireWaylandVulkan`); each had an instance of its
    own, which loaded every driver again. A window's device and swapchain
    stay its own. The instance is kept while the device chosen stays,
    with no window on it too; windows that make their GPU after another
    device is chosen share a new one, and the old is destroyed with its
    last window, or at once if it has none. `TestWaylandVulkanInstances`.
  - With a device chosen, the instance is made with its driver alone
    (`vk.CreateInstanceFor`): the driver's library, from its manifest found
    where the loader looks (`vk.Drivers`), is handed to the loader with
    `VK_LUNARG_direct_driver_loading` in its exclusive mode, so that no
    other driver loads and no other GPU wakes. Setting
    `VK_LOADER_DRIVERS_SELECT` in the process would do it too, but
    `setenv` races with C code reading the environment in other threads.
    The extension needs Vulkan-Loader 1.3.238; without it
    (`VK_ERROR_EXTENSION_NOT_PRESENT`), or where the driver does not load,
    every driver is loaded as before. The loader is not asked for its
    extensions first: to tell them, it loads every driver, and on the
    laptop NVIDIA woke up still with Intel chosen.
    `TestCreateInstanceForLoadsNoOtherDriver` runs itself with another
    driver's manifest and `LD_DEBUG=files`: with every driver its library
    is loaded, with a driver alone it is not. The structures
    are declared for headers older than the extension.
    `vk.ChoosePreferredPhysicalDevice` takes the device of the chosen ids
    where it can draw, the first that can otherwise. Where a window cannot
    draw with an instance made for a device (its driver alone has no
    device that can draw a window), the device is marked failed and the
    window is made with every driver, as are the windows after it until
    another device is chosen (`TestWaylandVulkanFailedDevice`): the
    messenger chooses the device the automatic choice drew with before,
    which may be gone. `TestDriversIn`,
    `TestCreateInstanceFor` (each driver alone has the devices of all
    together), `TestCreateInstanceForWithoutTheLoaders` (with the loader
    finding no manifest, a driver loaded alone still has its devices).
  - Vulkan that cannot draw a window with any driver (no driver, no
    device, only lavapipe, which windows are not drawn with) sets
    `Graphics.VulkanFailed`, and the windows after it are drawn with EGL
    without trying Vulkan (`waylandContexts`): with Vulkan tried first,
    each window would load every driver again before EGL. A program keeps
    it across starts by passing it back to `SetGraphics`, and passes it
    false for Vulkan to be tried again. `TestWaylandVulkanFailed`,
    `TestWaylandContextsVulkanFailed`; checked on Linux with lavapipe:
    the window falls back to EGL, and the messenger's next start does
    not load the Vulkan loader before EGL.
  - With no device chosen, the instance is made with the driver alone of
    the device the compositor draws with, so that the first start does
    not wake a discrete GPU to choose: before, it loaded every driver, and
    only later starts loaded the device the program remembered. The
    device is the main device of `zwp_linux_dmabuf_v1` version 4's default
    feedback (a `dev_t`, asked for while the display is made, in its
    second roundtrip, then destroyed: `waylandMainDevice`); its kernel
    driver is read from `/sys/dev/char/<major>:<minor>/device/driver`
    (`drmKernelDriver`) and names the manifests of the Vulkan drivers that
    may draw with it, those of the process's architecture first
    (`compositorVulkanDrivers`: i915 and xe Intel's, amdgpu radeon's and
    AMDVLK's, nouveau, nvidia, virtio_gpu and some of ARM's). The first
    that loads alone and has a device that does not draw on the CPU is
    taken. Where any step fails (no version 4, a virtual device such as
    udmabuf, which KWin names when it draws with llvmpipe, no such driver)
    every driver is loaded as before, and so where that driver cannot
    draw a window (`waylandVulkan.compositorFailed`, for the process).
    `app.VulkanDriver` tells the manifest the instance was made with
    alone, for the program to remember the device without listing the
    devices, which wakes every GPU; an instance made with a driver alone
    serves the device of that driver remembered after it, so the windows
    keep their GPU (`sharedVulkan.serves`). `TestCompositorVulkanDrivers`,
    `TestWaylandVulkanCompositorDriver`. The glue,
    `app/wayland_linux_dmabuf.{c,h}`, was generated by wayland-scanner
    1.26 from `linux-dmabuf-v1.xml` (interface version 5) as Qt 6 ships
    it, the same as wayland-protocols' `stable/linux-dmabuf`. Checked on
    Linux (KWin, VirtualBox): the main device comes, udmabuf, and Vulkan
    falls back to every driver; the choice of an Intel, AMD or NVIDIA
    device is checked by tests only, and FreeBSD, which has no sysfs,
    falls back to every driver, not built.
  - `app.VulkanDevices` lists the devices of each driver, loaded alone,
    leaving out those that draw on the CPU: it wakes every GPU up, and is
    for the program to call when the devices are to be shown. A driver
    that loads and fails to list its devices is left out, as the loader
    leaves it out of an instance of every driver: on a laptop with Intel
    and NVIDIA one failed with `VK_ERROR_INITIALIZATION_FAILED` and took
    the whole list with it. Its error, with its manifest, is told only
    where no driver has a device. `TestCollectVulkanDevices`.
  Checked on Linux with lavapipe, which windows are not drawn with: the
  window on Vulkan with a chosen device on a laptop is not checked yet.
- `gpu/headless`, `internal/gpuchoice`, `app/vulkan_wayland.go`: a
  headless window is drawn as the program's windows are. It tried EGL
  first, and on Vulkan made an instance of its own with every driver: with
  windows drawn by Vulkan the process held OpenGL's drivers as well, and a
  headless window on Vulkan woke every GPU. `internal/gpuchoice` holds two
  hooks app sets on Wayland: `Prefer`, the API of the GPU made last for a
  window (or the one windows try first before any is), which
  `headless.NewWindow` tries first; and `VulkanInstance`, the instance the
  windows share (`acquireWaylandVulkan`, made with a driver alone where it
  can be), held for the headless window until it is released, with the
  ids of the device the windows draw with. Without app, on X11 and in
  builds without Vulkan nothing changes. `TestHeadlessFollowsWindows`,
  `TestWaylandHeadless`. Checked on Linux with windows on EGL (a
  snapshot of messages draws as before); a headless window beside windows
  on Vulkan is checked by tests only.
- `app.ResetGPUs` (`app/window.go`, `app/graphics.go`): every window that
  has a GPU drops it, with its context, and makes it anew in its next
  frame, as `SetGraphics` set: the messenger applies another graphics API
  or Vulkan device at once, without a restart and without making the
  window anew. A window keeps a flag that its next frame reads before it
  makes its context, on its own goroutine, and drops the GPU there as it
  does when the device is lost; the windows that have a GPU are kept in a
  set for it. A minimized window does it when it draws again. Checked on
  Linux with a window drawn by OpenGL: reset to Vulkan, which cannot draw
  a window there and falls back to EGL, and back, the frames going on.
  Not checked with a window drawn by Vulkan.
- `Graphics.D3D11`, `app.D3D11Adapters`, `app.D3D11AdapterChoice`
  (`app/graphics.go`, `app/d3d11_windows.go`, `internal/d3d11`): the
  Direct3D 11 adapter windows on Windows are drawn with, by its ids, for
  the messenger to offer the GPUs of a laptop as it offers Vulkan's
  devices on Wayland. Upstream made every device on the default adapter.
  `D3D11Adapters` lists DXGI's adapters (`d3d11.EnumAdapters`, through
  `CreateDXGIFactory1`), the default first, leaving out WARP and those
  that only display; nothing of it loads a driver or wakes a GPU up: the
  name and the driver's version are DXGI's, and the kind, integrated or
  discrete, is the kernel's hybrid flags of the adapter
  (`D3DKMTQueryAdapterInfo` with `KMTQAITYPE_ADAPTERTYPE`), other where it
  has none, as on a desktop or before Windows 8. A window makes its device
  on the adapter chosen (`d3d11.CreateDeviceOnAdapter`), which loads its
  driver alone; where it is not found, the default adapter draws. Where
  the device or its swap chain cannot be made, or it is lost before it
  presented a frame, the adapter is marked failed, by its ids, and the
  default draws until `SetGraphics` chooses another
  (`app.D3D11AdapterFailed` tells it); a failure of the one chosen before,
  told late, does not mark the one chosen now. WARP, turned to where the
  default adapter cannot draw, replaces the default only: an adapter
  chosen is tried still, unless `GIO_D3D11_WARP=1` asked for WARP.
  `TestD3D11ChosenAdapter`, `TestD3D11AdapterFailedReset`. Checked on a
  laptop with an AMD Radeon and an NVIDIA GeForce RTX 4060: each listed
  with its kind, and a window drawn with either loads that GPU's 3D
  engine alone, as the GPU Engine counters of the process tell; with the
  AMD one, the NVIDIA one, which the screen is on, only copies the frames.

- `internal/egl/egl_unix.go` (`NewX11Context`), `app/egl_x11.go`: the X11
  window gets its EGL display with `eglGetPlatformDisplayEXT(EGL_PLATFORM_X11_EXT,
  …)` where the library has `EGL_EXT_platform_x11`, and with `eglGetDisplay`
  where it has not. Plain `eglGetDisplay` leaves the platform to be guessed:
  Mesa recognizes a `wl_display` or a `gbm_device`, never an Xlib `Display`,
  and takes the platform it was built to prefer. Where that is Wayland (Mesa
  25.3 of KDE neon), `eglInitialize` reads the `Display` as a `wl_display`
  and crashes, in a Wayland session or not, and with `-tags nowayland` too;
  only `EGL_PLATFORM=x11` saved it. Upstream calls `eglGetDisplay`.
- `app/os_wayland.go`, `app/wayland_cursor_shape.{c,h}`, `app/wayland_tablet.c`:
  where the compositor has `wp_cursor_shape_manager_v1` (KWin, Mutter,
  wlroots), the window names the cursor's shape, and the compositor draws
  it from the theme, at the size and scale, the user chose, as Qt and GTK
  have it drawn: the pointer's `wp_cursor_shape_device_v1` is made the
  first time a cursor is set, and destroyed before the pointer.
  `pointer.Cursor` maps to the shapes as `xCursor` names them in themes;
  the resizes at the edges of an undecorated window to the edges' shapes;
  `CursorNone` hides the cursor as before. Without the protocol the window
  draws the cursor itself, as upstream does, from the theme
  `XCURSOR_THEME` names, at 32 or `XCURSOR_SIZE`: Plasma sets neither, so
  libwayland-cursor found no theme `default` and drew its own X11 arrow,
  larger than Breeze's and with no hand. The glue was generated by
  wayland-scanner 1.26 from `staging/cursor-shape/cursor-shape-v1.xml`, and
  `stable/tablet/tablet-v2.xml` for the tablet tool's interface it names,
  of wayland-protocols' main of 2026-12-13.

- A wheel's notch is 120 in scroll events on X11 and Wayland, as on Windows
  (`WHEEL_DELTA`) and now Haiku, so that a notch scrolls as far in a window
  of Wayland and one of XWayland; before, it was 150 on KDE Plasma's Wayland
  and 100 on Weston's and GNOME's, and 20 on X11 (`gio-mw/widget/scroll`
  scaled X11's by 5). Measured live on KDE Plasma 6 against Chrome, which
  scrolls a notch by 120 Dp in both (`docs/SCROLLING.md` in KomaruGram).
  - `app/os_wayland.go`, `app/os_wayland.c`: `wl_seat` is bound at version
    8 where the compositor offers it and libwayland's headers know of
    `axis_value120` (1.21 and later; 5 otherwise, as before). A wheel's
    scrolling is its `axis_value120`, 120 a notch, or its `axis_discrete`
    steps, 120 each, and not the axis value the compositor sends with it,
    its own step (15 on KDE Plasma, 10 on Weston and GNOME): Chromium and Qt
    scroll by the notches too. A high-resolution wheel's fractions of a
    notch come as such, and `Wheel` is set for them: at version 5 KWin sent
    them as axis values without steps, which scrolled as a touchpad, and
    four quarters of a notch scrolled 70 pixels instead of 150.
  - `app/os_wayland.go`: a touchpad's and a trackpoint's axis values, in
    the surface's units, are multiplied by the buffer's scale, as the
    pointer's position is, and as macOS's are: lists work in the window's
    pixels. Not checked at a scale other than 1.
  - `app/os_wayland.go`: no fling after a trackpoint's scrolling
    (`continuous`), which stops when the stick is let go, as in Chromium,
    and as under XWayland, which tells no stop. Measured with a pointing
    stick made through uinput, scrolling by its middle button: 900 pixels
    in the window of Wayland, 864 in XWayland's, Chrome 900 and 863; with
    the fling it was 1656.
  - `app/os_x11.go`: the buttons 4 to 7 scroll 60 for a press and 60 for a
    release, 120 a notch; 6 and 7 scrolled twice as far as 4 and 5 before.
    `app/xi2scroll.go`: `xi2ScrollUnit`, a unit of XInput 2's smooth
    scrolling, is 120.
  - `app/os_haiku.go`: a notch is 120, not 100. Not checked on Haiku.
  - `app/internal/xkb/xkb_unix.go`: the keymap is mapped private, as
    `wl_seat` 7 requires; a shared mapping may fail there.
  - Widgets that take scroll events as pixels (`gesture.Scroll`, the
    `layout.List` and the editor that use it) scroll 120 pixels a notch on
    X11 and Wayland now, not 20 and 150.

- `io/input/pointer.go` (`pointerQueue.Frame`): a handler's gestures are
  added to what its area declares, instead of deciding it. The area's
  semantic validity was set to "has a click or scroll gesture", so a
  handler that takes neither — keys only (an overlay's `event.Op` for its
  focus), or only Enter and Leave (a tooltip's) — took away the label
  and class the area declared. On the root area it took away the root's
  own node, and `AppendSemantics`, which expands only the first top-level
  node, then dropped the children of every other: an overlay's buttons
  (the profile's wallet card) took clicks but were not in the tree.
  `TestSemanticsSurviveHandlersWithoutGestures`.

- `widget/editor.go`: `Editor.Label` names the editor to accessibility
  (`semantic.LabelOp` beside its `semantic.Editor`). The editor pushes
  its own area in `Layout`, so nothing outside could name it; the
  messenger sets it to the field's hint or title. `TestEditorLabel`.

- `app/os_js.go`, `app/windowhost_js.go`: let a page supply individual
  window containers through `#giowindow.gioCreateWindow()`. Each content
  element exposes `gioPrimary`, `gioMode`, `gioFocused`, `gioConfigure`
  (CSS pixels), `gioPerform` and `gioDispose`. It dispatches `giochange`
  for geometry, focus and mode changes, and `gioclose` for the close button.
  Each driver delivers its own view and destroy events, removes its canvas,
  cancels animation callbacks and releases DOM listeners on close.
  `gioConfigure` is told whether the window is `transparent` and is to have
  what is behind it blurred (`blur`); a page that cannot blur sets
  `gioBlurs` to false on the element, and `Config.BlurBehind` reads so.
  A page may scale a window, as in an animation: its size is taken from the
  layout, and pointers are placed by what is shown. A page
  without the hook continues to use a viewport-sized canvas.

- `gpu/internal/opengl/opengl.go` (`texture.ensureFBO`): in a browser a
  framebuffer's status is asked once for each texture format, not for each
  texture. WebGL answers it only after the GPU process has done every
  command queued, and in a profile of the messenger drawn by SwiftShader
  these waits took 10.5 s of three minutes, up to 0.5 s each. The float
  format is checked when the backend is made, and the others are renderable
  by the standard. Other platforms check each texture as before.

- `io/input/pointer.go`, `io/input/key.go` (`handlerOf`): a nil tag, that of
  an area without a handler or of no focus, is not looked up in the map of
  handlers. On wasm before Go 1.28 such a lookup traps with "memory access
  out of bounds" once the map has split into tables, at about 900 handlers
  (golang/go#83042): the messenger's emoji picker, scrolled, reached it.
  The answer is the same everywhere. To be dropped with Go 1.28.
  `TestPointerOverAreaWithoutHandler`, run with `GOOS=js GOARCH=wasm`.

- `app/gl_js.go` (`newContext`): the canvas is not `desynchronized`. When
  Chrome's GPU process ends, as when a driver fails, the page's contexts are
  lost and restored, and Gio draws on; but Chrome 159 never puts such a canvas
  on the page again, and the window stays blank. A canvas with the page's
  elements over and under it gets little of the low latency anyway. To check:
  kill the process of `--type=gpu-process` with a window open.

- `app/clipboard_js.go`, `app/pagefiles_js.go`, `app/os_js.go`: the clipboard
  in a browser. Upstream reads it with `navigator.clipboard.readText`, which
  Firefox does not allow a page without asking, and cancels the "paste" event.
  - What is pasted is taken from the event's `clipboardData`. The event comes
    right after the key, before the frame that asks to read, so it waits up to
    5 s for reads (a program may read twice). A paste with no key the program
    handles (the browser's menu, Ctrl+Shift+V) is told as the paste shortcut.
  - A read with no such event asks `navigator.clipboard`: `read` when
    pictures are wanted, else `readText`. Every read ends with an event.
  - Files pasted are `TypeURIList`. A page has no paths, so they are copied to
    the temporary directory of Go's file system, 4 MB at a time, each to a
    directory of its own, which the program removes.
  - `WriteCmd` puts PNG pictures and HTML there as a `ClipboardItem`. Outside
    a secure context text goes with `execCommand("copy")`.
- `app/drop_js.go`: `DropEvent`s of files dragged over a window of a page. The
  browser gives the files only with the drop; before it `DropEvent.Types` has
  their MIME types, as far as told. The files are copied as pasted ones, and
  `Drop` comes after. What is dropped beside the windows is the page's to
  refuse, or the browser opens it.
- `app/keys_js.go`, `io/input/router.go` (`Router.WantsKey`): keys in a browser.
  - With Ctrl or Command a letter of a non-Latin layout is named by the place
    of its key, as `xkb_unix.go` does. Latin layouts keep their letters.
  - `WantsKey` tells whether a filter of the last frame takes a key, and the
    browser is kept from doing its own at such a combination only: with Ctrl,
    Alt or Command, a function key, or a plain key outside text. F11 of the
    main window, paste and what types with AltGr are let through. Ctrl+Tab and
    Ctrl+Page Up and Down, cancelled before, are the browser's unless taken.
  - The frame of a copying key is drawn inside its event, for Safari.
  Tests: `TestWantsKey`, `TestShortcutName` (js), and `TestPageInput` of the
  messenger's `web` package.

- `app/semantics_js.go`, `app/internal/mirror`, `io/input/semantics.go`,
  `app/os_js.go`: the semantic tree in a browser, where upstream shows screen
  readers an empty canvas. A page that has `#giowindow.gioSemantics` beside
  `gioCreateWindow` gets it for each window while it wants it.
  - `mirror.Flatten` makes a list of the tree: roles, names, states, bounds in
    CSS pixels, buttons that scroll. A control takes in the texts inside it
    and those drawn right before it under its area,
    and what a large opaque area without a name covers is left out.
    `mirror.Mirror` keeps the elements shown and tells what changed, as JSON.
    An element whose label changed stays the same one.
  - `Router.KeepSemantics`, called after every frame, keeps the IDs of nodes:
    the page is told of fewer frames than are drawn, and an ID nobody asked for
    in a frame was given up, with it the clicks on its element.
  - `Router.SemanticStates` tells what the tree does not: what clips leave of
    a node, its order, focus and how far it scrolls. `ClickSemantic`,
    `FocusSemantic` and `ScrollSemantic` act on a node.
  - The page is told 40 ms after the last time when there was input, otherwise
    150 ms, and never for more than a twentieth of the time.
  - The textarea is not filled with the editor's text, which its input events
    do not expect. Moves of the caret are told in words instead
    (`mirror.Moved`).
  Tests: `TestSemanticStates`, `TestFlatten`, `TestFlattenDialog`, `TestMirror`,
  `TestMoved`, and `TestPageSemantics` of the messenger's `web` package.

- `widget/label.go`: a label's `semantic.LabelOp` is in an area of the text's
  own size, not of all the room it was given.

- `widget/editor.go`: an editor's text is its `semantic.DescriptionOp`, on every
  platform, unless `Mask` hides it.

- `gesture/gesture.go`, `internal/fling`: scrolling with a finger.
  - It starts after 8 dp, as on Android, not 3: a finger pressed for a tap or
    held in place shakes more than that. The content does not jump by the slop.
  - The velocity is estimated from samples up to 100 ms apart, not 40, and from
    two of them too: a browser gives one for each frame of the page. A finger
    that rested for 100 ms before it was lifted leaves no fling.
  Tests: `TestScrollSlop`, `TestScrollFling`.

- `app/os_js.go`: touches. The place of one lifted is given to the next, as
  Safari names each anew, and the list grew with every tap; the focus a tap
  asks for in the frame it drew is given at its end, inside the event, where
  iOS shows the keyboard.

- `app/os_js.go`: the browser's Back. Where no filter takes `key.NameBack` it
  is an Escape, pressed and released, if one takes that; otherwise the page is
  left. An entry is added to the tab's history again after a Back that was
  taken: upstream went forward to the old one, which is another `popstate`, and
  so a second Back. A page with nothing before it stays after a Back nobody
  took, and gets the entry with the next press or key.

- `app/os_android.go`: a view made again for a window, as after a change of the
  system's dark mode or display size, gets the colors of the bars, the
  orientation and the fullscreen mode again. They were taken for set, as the
  view before had them, and the bars went back to the system's grey.
  `app/GioView.java`: the bars asked for before the view is in its window are
  set once it is; their icons kept the look for the other brightness.

- `app/os_android.go`: a window whose activity is gone, as one swept from the
  recent apps while a foreground service keeps the process, is without a view
  until the next activity. An `Invalidate` or an `Option` of the program then
  called the null view, which ends the process (`JNI DETECTED ERROR`):
  `callVoidMethod` leaves it out.

- `app/os_android.go`: a mouse's wheel turned towards the user scrolls down.
  Android's `AXIS_VSCROLL` grows the other way, and lists went backwards.

- `app/os_android.go`, `app/window.go`: Android's Back is an Escape, pressed and
  released, where no filter takes `key.NameBack` and one takes that, as in a
  browser (`callbacks.goBack`, which both use); otherwise the activity is left.

- `app/night_android.go`, `app/GioView.java`: `NightMode` and `WatchNightMode`
  tell whether Android's dark theme is on.

- `widget/editor.go`, `app/GioActivity.java`: an `Editor` with `QuietFocus` does
  not open the on-screen keyboard as it gets the focus, only as it is tapped.
  Android's view has the focus from the start, for the keys of a keyboard: it
  got it only with the on-screen one. `TestEditorQuietFocus`.

- `app/window.go`: the input hint is set before the on-screen keyboard is
  shown, not after: a browser picks the keyboard as the text area is focused.

- `app/os_android.go`: a mouse moved with no button held is told at each move,
  and its leaving the window as `pointer.Leave`. Android calls these
  `ACTION_HOVER_MOVE` and `ACTION_HOVER_EXIT`, which were dropped: only the
  earlier moves of a batch came, sent as `ACTION_MOVE`, so the hover stayed
  behind the pointer, and did not follow a slow one at all.

- `app/GioView.java`: an Escape of a keyboard is taken, without Alt, Ctrl and
  Meta. Android makes a Back of an Escape no view takes, so one press closed
  what the program had open and then left the activity.

- `io/input/pointer.go`, `io/input/router.go`: a handler that took no pointer
  events as the pointer entered or left it, as that of a widget disabled under
  a dialog, or that was told and disabled before it read it, is told so
  once it takes them again (`pointerInfo.untold`), and a frame is asked for to
  show it. It was not told at all, and a `gesture.Click` that had seen the
  pointer leave dropped every click of a pointer that had come back meanwhile,
  until it left and entered once more; one that missed the leaving stayed
  hovered. Tests: `TestPointerEnterLeaveUntold`, `TestPointerLeaveUnread`.
- `app/window.go` (`eventSummary.pending`), `app/os_x11.go`,
  `app/os_wayland.go`: an event that came with nothing to draw is delivered
  before the loop waits for the next one. On X11 `dispatch` took the events
  there were, and with none of them asking for a frame it blocked in `poll`:
  a window minimized while it drew was told of it only by the next event, the
  one that showed it again, and gave back none of its memory meanwhile. On
  Wayland the same went for events `eglSwapBuffers` had read. Upstream waits.
  `app/os_android.go` and `app/os_js.go` (`processEvent`) too: an activity
  stopped with nothing to draw was never told of, for the event of its start
  took the place of the one that waited, and a client that locks when it is
  out of sight came back unlocked.
- `gpu/gpu.go` (`outOfClip`): a path wholly outside its clip or the viewport
  gets no vertices. A long text partly in view had those of all its lines
  built in every frame, 18 MB of them for one message, in buffers that stay
  as large for 600 frames. Upstream builds them all.
- `text/shaper.go` (`Shaper.Detach`): moves the fonts loaded and the caches to
  another shaper, for a hidden window to let go of them while its editors
  still hold the shaper they were drawn with.
- `app/os_wayland.go` (`bindDataDevice`): the data device's listener gets the
  seat's key in the `callbackMap`, as the pointer's and the keyboard's do. It
  had a key of its own, which nothing deleted: every window closed on Wayland
  stayed in memory through its seat and display, with all the program kept
  for it (23 MB each in the messenger). The data device manager is destroyed
  with the display too. `TestWaylandDisplayLeavesNoCallbacks`, under a
  compositor. Upstream has the leak.
- `app/os_android.go`: an activity stopped, out of sight, is told as
  `Config.Suspended`, as a minimized window of a desktop: the window gives back
  its GPU context, and the program can let go of what it draws with. Nothing
  told of it before, and a client in the background kept all of it.
- `app/os_android.go`: the `ANativeWindow` of a surface is released
  (`setNativeWindow`). `ANativeWindow_fromSurface` takes a reference at each
  `surfaceChanged`, a return from the background or a change of size, and
  nothing gave it back.
