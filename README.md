# Nova ring for TECHO5

A [TECHO5](https://github.com/HuskerMinion/techo5) add-on that gives the Show (and the Spot) a turn
screen look: **the Nova ring** — a neon ring whose radius follows a mirrored spectrum, with a
particle field, a HUD scale carrying a scanning arc, shock waves and a plasma core.

- **listening**: a cyan ring, the bars swell with the voice, the particles drift inwards
- **thinking**: violet, orbiting comets and the HUD scanner running round
- **replying**: a green ring that answers with five frames that follow how loud the voice is
- **done**, **failed**: a dim blue resting ring

It can be laid over the device's own turn screens (Rainbow, the cue light, the captions), over the
page alone, or stand on a page of its own.

## What you need

- An Echo Show or Echo Spot running TECHO5 with the add-on API's `turn1` (`v1.6.63` or newer; `over`,
  `shade` and the settings need `v1.6.65` or newer — before that the ring is drawn on a page of its
  own, which still works).
- An Echo Dot has no screen, so there is nothing for it here.

## Install

On the device's setup page open **Add-ons**, install **Nova ring**, then choose **Nova ring** as the
**Turn screen** (in Home Assistant or on the device).

## Settings

On the setup page, on the add-on's card:

| Setting | Choices | Left empty |
| --- | --- | --- |
| **Drawn over** | Rainbow, Cue and captions, Cue light, The page alone, A page of its own | Rainbow |
| **Place** | Above the words, Beside the words | Above the words |
| **Shade behind the ring** | 0 to 100 percent | 60 |
| **Speed** | Slow, Normal, Fast | Normal |

*A page alone* keeps the clock, photo or dashboard that is up and draws the ring over it with no
words of the device's. *A page of its own* is the ring on a plain ground, as on older versions.

## What it does on the device

- It sends its 43 pictures (256 by 256 PNGs with transparency, 11.3 MB decoded together) and the pack
  that says when each is drawn once after connecting, and then waits. The device draws the turns
  itself, in the room the built-in pictures have, with the turn's words and night dimming as for them.
- It never hears or sees what is said, opens no ports, sends nothing anywhere, and writes no file to
  its state folder.
- While it is not running (stopped, restarting, or its pictures are still being sent), a turn chosen
  in its look is drawn as Classic; the choice stays.

## Build

```sh
go build -o techo5-turn-nova .
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags "-s -w" -o techo5-turn-nova-arm .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64        go build -trimpath -ldflags "-s -w" -o techo5-turn-nova-arm64 .
```

The frames come from a 2D canvas visualisation (`renderer/index.html`, drawn in a browser and
captured phase by phase). They are the author's own — no picture, no frame and no code of another
add-on went into them.

## Credits

The Go side — the add-on API handshake, the settings, the frames sent once and the pack — follows
[techo5-turn-faces by Wadim-dev](https://github.com/Wadim-dev/techo5-turn-faces) (MIT). Its license
and this add-on's debt to it are in [NOTICE](NOTICE).

## License

MIT.
