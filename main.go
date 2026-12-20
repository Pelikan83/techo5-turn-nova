// techo5-turn-nova gives a TECHO5 device the Nova ring as its turn screen look: a neon ring whose
// radius follows a mirrored spectrum, with a particle field, a HUD scale carrying a scanning arc,
// shock waves and a plasma core. Cyan while it listens, violet with orbiting comets while Home
// Assistant thinks, green while the answer is said (five frames follow the voice's loudness), and
// a dim blue resting ring when the turn is done or went wrong.
//
// The pictures are sent once after connecting, with the pack that says when each is drawn; the
// device draws the turns itself and this program only follows the settings. It never hears or sees
// what is said, opens no ports and writes nothing to its state folder.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The frames are 256 by 256 PNGs with transparency round the ring, so whatever they do not cover is
// the page. 43 frames, 11.3 MB decoded together, inside what a look may take (12 MB).
//
//go:embed frames/*.png
var shipped embed.FS

// How fast each phase plays, a second: while it listens, while it thinks, while it answers, and the
// two that play once at the end.
const (
	fpsListen    = 8
	fpsThink     = 12
	fpsReply     = 10
	fpsEnd       = 8
	fpsFailed    = 2
	settingOver  = "over"
	settingPlace = "place"
	settingShade = "shade"
	settingSpeed = "speed"
)

// overs are the values of the Drawn over setting, by what the device calls them: a turn screen's own
// value, page for the page with no words of the device's, or "" for a page of the ring's own.
var overs = map[string]string{
	"Rainbow":           addonapi.TurnOverRainbow,
	"Cue and captions":  addonapi.TurnOverCaptions,
	"Cue light":         addonapi.TurnOverCue,
	"The page alone":    addonapi.TurnOverPage,
	"A page of its own": "",
}

// speeds are how fast the ring plays, by the Speed setting's choices.
var speeds = map[string]float64{"Slow": 0.6, "Normal": 1, "Fast": 1.6}

// layout is where and over what the ring is drawn, as the owner set it.
type layout struct {
	over  string
	place string
	shade float64
	speed float64
}

func layoutFrom(v map[string]any) layout {
	l := layout{over: addonapi.TurnOverRainbow, place: addonapi.TurnAbove,
		shade: addonapi.DefaultTurnShade, speed: 1}
	if s, _ := v[settingOver].(string); s != "" {
		if o, ok := overs[s]; ok {
			l.over = o
		}
	}
	if s, _ := v[settingPlace].(string); s == "Beside the words" {
		l.place = addonapi.TurnBeside
	}
	if n, ok := v[settingShade].(float64); ok && n >= 0 && n <= 100 {
		l.shade = n / 100
	}
	if s, _ := v[settingSpeed].(string); speeds[s] > 0 {
		l.speed = speeds[s]
	}
	return l
}

// frames are the ring's pictures by the name the pack gives them, and those names by phase, in order.
func frames() (map[string][]byte, map[string][]string, error) {
	entries, err := fs.ReadDir(shipped, "frames")
	if err != nil {
		return nil, nil, err
	}
	pngs := map[string][]byte{}
	by := map[string][]string{}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".png")
		kind, _, ok := strings.Cut(name, "_")
		if !ok {
			return nil, nil, fmt.Errorf("frame %s has no number", e.Name())
		}
		if pngs[name], err = shipped.ReadFile("frames/" + e.Name()); err != nil {
			return nil, nil, err
		}
		by[kind] = append(by[kind], name)
	}
	for _, names := range by {
		sort.Slice(names, func(i, j int) bool { return number(names[i]) < number(names[j]) })
	}
	for _, kind := range []string{"listen", "think", "reply", "mouth", "done", "failed"} {
		if len(by[kind]) == 0 {
			return nil, nil, fmt.Errorf("no %s frames", kind)
		}
	}
	return pngs, by, nil
}

func number(name string) int {
	var n int
	_, s, _ := strings.Cut(name, "_")
	fmt.Sscanf(s, "%d", &n)
	return n
}

// pack is what the device is told: which frames play in which phase, how fast, and where the ring
// is drawn. plain leaves out everything a device from before over, at and shade would refuse.
func pack(l layout, by map[string][]string, plain bool) addonapi.TurnPack {
	fps := func(n int) int {
		return min(max(int(float64(n)*l.speed+0.5), 1), addonapi.MaxTurnFPS)
	}
	p := addonapi.TurnPack{Place: l.place, Phases: map[string]addonapi.TurnPhase{
		addonapi.TurnListening: {Frames: by["listen"], FPS: fps(fpsListen)},
		addonapi.TurnThinking:  {Frames: by["think"], FPS: fps(fpsThink)},
		addonapi.TurnReplying:  {Frames: by["reply"], FPS: fps(fpsReply), Loud: by["mouth"]},
		addonapi.TurnDone:      {Frames: by["done"], FPS: fps(fpsEnd), Once: true},
		addonapi.TurnFailed:    {Frames: by["failed"], FPS: fps(fpsFailed), Once: true},
	}}
	if plain || l.over == "" {
		return p
	}
	p.Over = l.over
	shade := l.shade
	p.Shade = &shade
	return p
}

// names are every frame the pack asks for, in the order they are put.
func names(by map[string][]string) []string {
	var all []string
	for _, kind := range []string{"listen", "think", "reply", "mouth", "done", "failed"} {
		all = append(all, by[kind]...)
	}
	return all
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	wait := time.Second
	for ctx.Err() == nil {
		started := time.Now()
		err := serve(ctx)
		if ctx.Err() != nil {
			return
		}
		if time.Since(started) > time.Minute {
			wait = time.Second
		}
		slog.Warn("connection to the device ended; trying again", "err", err, "in", wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = min(wait*2, 30*time.Second)
	}
}

// session is one connection to the device.
type session struct {
	cl    *addonapi.Client
	by    map[string][]string
	pngs  map[string][]byte
	lay   layout
	plain bool // the device is from before over, at and shade
}

// serve connects, puts the ring's pictures, and then follows the settings until the connection ends.
func serve(ctx context.Context) error {
	dctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	cl, err := addonapi.Dial(dctx, "")
	cancel()
	if err != nil {
		return err
	}
	defer cl.Close()
	slog.Info("connected", "device", cl.Welcome().Device)

	s := &session{cl: cl}
	pngs, by, err := frames()
	if err != nil {
		return err
	}
	s.pngs, s.by = pngs, by

	v, err := cl.Settings(ctx)
	if err != nil {
		slog.Warn("reading the settings; using the defaults", "err", err)
	}
	s.lay = layoutFrom(v)
	if err := s.put(ctx); err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case ev, ok := <-cl.Events():
			if !ok {
				if err := cl.Err(); err != nil {
					return err
				}
				return errors.New("the device closed the connection")
			}
			if ev.Event != addonapi.EventSettings {
				// Anything else is read and let go, so the device's queue for this add-on never fills.
				continue
			}
			var vals addonapi.Values
			if json.Unmarshal(ev.Data, &vals) != nil {
				continue
			}
			want := layoutFrom(vals.Values)
			if want == s.lay {
				continue
			}
			s.lay = want
			slog.Info("settings from the setup page", "over", s.lay.over, "place", s.lay.place,
				"shade", s.lay.shade, "speed", s.lay.speed)
			if err := s.setPack(ctx); err != nil {
				return err
			}
		}
	}
}

// put sends every frame once, about ten a second (the device takes at most twenty requests a
// second), and then the pack. Until it is there the device draws its Classic turn screen.
func (s *session) put(ctx context.Context) error {
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	var used int
	all := names(s.by)
	for _, name := range all {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.cl.Done():
			return s.cl.Err()
		case <-tick.C:
		}
		b, err := s.cl.PutTurnFrame(ctx, name, s.pngs[name])
		if err != nil {
			return fmt.Errorf("frame %s: %w", name, err)
		}
		used = b.Used
	}
	if err := s.setPack(ctx); err != nil {
		return err
	}
	slog.Info("the ring is set", "frames", len(all), "bytes", used)
	return nil
}

// setPack gives the device the pack for the settings that are on. A device from before over, at and
// shade refuses a pack that carries them (bad_request, since it does not know the keys): it gets the
// ring on a page of its own, and is not asked again on this connection.
func (s *session) setPack(ctx context.Context) error {
	if !s.plain {
		err := s.cl.SetTurnPack(ctx, pack(s.lay, s.by, false))
		if err == nil {
			return nil
		}
		if addonapi.CodeOf(err) != addonapi.CodeBadRequest {
			return fmt.Errorf("pack: %w", err)
		}
		slog.Warn("this device does not take a look laid over the page; drawing it on a page of its own", "err", err)
		s.plain = true
	}
	if err := s.cl.SetTurnPack(ctx, pack(s.lay, s.by, true)); err != nil {
		return fmt.Errorf("pack: %w", err)
	}
	return nil
}
