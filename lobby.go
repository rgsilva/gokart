package main

import (
	gokart "github.com/rgsilva/gokart/sim"
	"github.com/rgsilva/gokart/sim/proto"
	"github.com/rgsilva/ps2go/debug"
	"github.com/rgsilva/ps2go/gskit"
	"github.com/rgsilva/ps2go/libpad"
)

// stepLobby runs the local network screen: the connection, then the
// player's choices in the lobby.
func (g *game) stepLobby(p libpad.ReadResult, ok bool) {
	n := g.net
	if g.title.fadeAt >= 0 {
		if g.frame-g.title.fadeAt >= fadeFrames {
			g.enter(g.title.fadeTo)
		}
		return
	}
	if g.frame-g.title.shown == fadeFrames {
		debug.Serialf("screen %d ready\n", g.mode)
	}
	// The names go to the server with every request, so that an edit
	// reaches it on the next one; connect takes them for the Hello.
	for i := range g.names {
		n.names[i], n.req.Names[i] = g.names[i], g.names[i]
	}
	switch n.poll(g.frame) {
	case proto.KindStart:
		g.online = true
		g.players = 1
		if n.start.Karts[1] >= 0 {
			g.players = 2
		}
		g.editor.on = false
		g.fade(modeRace)
		return
	}
	if g.editor.on {
		g.stepEditor(p, ok)
		return
	}
	if n.state == netLobby {
		g.stepLobby2()
	}
	if !ok {
		return
	}
	if p.Triangle && !g.held.Triangle {
		n.close()
		g.fade(modeMenu)
		return
	}
	if n.state == netFailed && pressedAny(p, g.held) {
		n.close()
		g.fade(modeMenu)
		return
	}
	if n.state != netLobby {
		return
	}
	if p.Square && !g.held.Square {
		g.editor.open(0, 0, g.names[0])
		return
	}
	if (p.Cross && !g.held.Cross) || (p.Start && !g.held.Start) {
		n.req.Ready = !n.req.Ready
		debug.Serialf("net ready %v\n", n.req.Ready)
	}
	if !n.req.Ready && n.req.Colors[0] >= 0 {
		n.stepLooks(0, p, g.held)
		// From what was asked for if the server has not said so yet,
		// so that two presses in a row count twice.
		if p.R2 && !g.held.R2 {
			n.req.Course = cycle(n.req.Course, n.lobby.Course, 1, len(gokart.Courses))
		}
		if p.L2 && !g.held.L2 {
			n.req.Course = cycle(n.req.Course, n.lobby.Course, -1, len(gokart.Courses))
		}
		if p.Down && !g.held.Down {
			n.req.Skill = cycle(n.req.Skill, n.lobby.Skill, 1, gokart.Skills)
		}
		if p.Up && !g.held.Up {
			n.req.Skill = cycle(n.req.Skill, n.lobby.Skill, -1, gokart.Skills)
		}
		if p.Select && !g.held.Select {
			n.req.Class = cycle(n.req.Class, n.lobby.Class, 1, gokart.Classes)
		}
		if p.Circle && !g.held.Circle {
			n.req.Laps = stepLaps(n.laps(), 1)
		}
	}
}

// stepLobby2 runs the second pad in the lobby: Start joins, then it has
// its own color, gopher and name, and Start or Triangle leaves. Ready
// is the first player's, for both.
func (g *game) stepLobby2() {
	n := g.net
	if n.players > 1 && !g.pad2Ready() {
		n.ask(1, g.frame)
		return
	}
	if !g.ok2 || g.editor.on {
		return
	}
	p, held := g.in2, g.held2
	start := p.Start && !held.Start
	switch {
	case n.players > 1 && p.Square && !held.Square:
		g.editor.open(1, 1, g.names[1])
	case n.req.Ready:
	case n.players == 1:
		if start && len(n.lobby.Slots) < proto.MaxKarts {
			n.ask(2, g.frame)
		}
	case start || (p.Triangle && !held.Triangle):
		n.ask(1, g.frame)
	case n.req.Colors[1] >= 0:
		n.stepLooks(1, p, held)
	}
}

// stepLooks steps a local player's color and gopher with its pad.
func (n *netClient) stepLooks(local int, p, held libpad.ReadResult) {
	color, gopher := &n.req.Colors[local], &n.req.Gophers[local]
	if p.Right && !held.Right {
		*color = (*color + 1) % gokart.Colors
	}
	if p.Left && !held.Left {
		*color = (*color + gokart.Colors - 1) % gokart.Colors
	}
	shown := 5
	if slot := n.slots[local]; slot >= 0 && slot < len(n.lobby.Slots) {
		shown = n.lobby.Slots[slot].Gopher
	}
	if p.R1 && !held.R1 {
		*gopher = cycle(*gopher, shown, 1, gokart.Colors)
	}
	if p.L1 && !held.L1 {
		*gopher = cycle(*gopher, shown, -1, gokart.Colors)
	}
}

// laps is the lap count the lobby stands at: what this console has
// asked for if it has, else what the server last said, the default
// until one of them is in range.
func (n *netClient) laps() int {
	v := n.lobby.Laps
	if n.req.Laps >= 0 {
		v = n.req.Laps
	}
	if v < gokart.MinLaps || v > gokart.MaxLaps {
		return gokart.Laps
	}
	return v
}

// cycle steps a lobby choice by step: from asked (what this console has
// asked for, -1 for nothing) if there is one, else from shown (what the
// server last said).
func cycle(asked, shown, step, n int) int {
	v := shown
	if asked >= 0 {
		v = asked
	}
	return (v + step + n) % n
}

// drawLobby draws the local network screen over the menu scene.
func (g *game) drawLobby() {
	r := g.r
	n := g.net
	t := &g.title
	white := gskit.GS_SETREG_RGBAQ(0x80, 0x80, 0x80, 0x80, 0)
	gskit.PrimSpriteTexture3D(r.gs, t.scene, -16, -8*r.sy, 1, 0.5, 0.5, r.w+16, r.h+8*r.sy, 1, titleW-0.5, titleH-0.5, white)
	gskit.PrimSprite(r.gs, 0, 0, r.w, r.h, 2, gskit.GS_SETREG_RGBAQ(0, 0, 0, 0x50, 0))
	hudGold(r, 44, 20*r.sy, 2, "LOCAL NETWORK")
	// The column the lines' values start in, past their labels, and the
	// pitch of the lines: eight players, two names of this console's
	// own and the help below them all have to fit on the screen.
	const valueX, row, gap = 168, 18, 6
	y := 44 * r.sy
	switch n.state {
	case netLobby:
		hudText(r, 44, y, 2, n.address(g.frame))
		y += (row + 6) * r.sy
		hudText(r, 44, y, 2, "COURSE < "+gokart.Courses[n.lobby.Course].Name+" >")
		y += row * r.sy
		skill := n.lobby.Skill
		if n.req.Skill >= 0 {
			skill = n.req.Skill
		}
		hudText(r, 44, y, 2, "BOTS   < "+gokart.SkillNames[skill%gokart.Skills]+" >")
		y += row * r.sy
		class := n.lobby.Class
		if n.req.Class >= 0 {
			class = n.req.Class
		}
		hudText(r, 44, y, 2, "CLASS  < "+gokart.ClassNames[class%gokart.Classes]+" >")
		y += row * r.sy
		hudText(r, 44, y, 2, "LAPS     "+countText[clamp(n.laps(), len(countText)-1)])
		y += row * r.sy
		// This console's names, edited in place.
		for i := 0; i < n.players; i++ {
			label := "NAME"
			if n.players > 1 {
				label = nameLabel[i]
			}
			hudText(r, 44, y, 2, label)
			// Until this console names itself, the name is the
			// server's default for its slot.
			name := g.playerName(i)
			if g.names[i] == "" {
				if sl := n.slots[i]; sl >= 0 && sl < len(n.lobby.Slots) {
					name = n.lobby.Slots[sl].Name
				}
			}
			if e := &g.editor; e.on && e.who == i {
				e.draw(r, valueX, y, g.frame)
			} else {
				hudText(r, valueX, y, 2, name)
			}
			y += row * r.sy
		}
		y += gap * r.sy
		// In columns: the name, then the color, then READY, so that
		// nothing has to be formatted on every frame.
		const colorX, gopherX, readyX = 200, 340, 460 // past an eight-letter name, a six-letter color
		for i, s := range n.lobby.Slots {
			color, gopher, ready := gokart.ColorNames[s.Color%gokart.Colors], gokart.ColorNames[s.Gopher%gokart.Colors], s.Ready
			if l := n.local(i); l >= 0 && n.req.Colors[l] >= 0 {
				hudText(r, 20, y, 2, ">")
				color, gopher, ready = gokart.ColorNames[n.req.Colors[l]], gokart.ColorNames[n.req.Gophers[l]], n.req.Ready
				hudText(r, colorX-20, y, 2, "<")
				hudText(r, colorX+108, y, 2, ">")
			}
			hudText(r, 44, y, 2, s.Name)
			hudText(r, colorX, y, 2, color)
			hudText(r, gopherX, y, 2, gopher)
			if ready {
				hudGold(r, readyX, y, 2, "READY")
			}
			y += row * r.sy
		}
		for i := len(n.lobby.Slots); i < 5; i++ {
			hudText(r, 44, y, 2, "\x03 BOT")
			y += row * r.sy
		}
		y += gap * r.sy
		switch {
		case n.lobby.Racing:
			hudGold(r, 44, y, 2, "A RACE IS ON, WAIT FOR IT TO END")
		case n.lobby.Countdown > 0:
			hudGold(r, 44, y, 2, "STARTING IN")
			hudGold(r, 44+12*16, y, 2, countText[clamp((n.lobby.Countdown+59)/60, len(countText)-1)])
		case n.req.Ready:
			hudText(r, 44, y, 2, "WAITING FOR THE OTHERS")
		}
		if g.editor.on {
			drawNameHints(r, 44, r.h-54*r.sy)
		} else {
			hudText(r, 44, r.h-94*r.sy, 2, "X READY   < > COLOR   SQUARE NAME")
			hudText(r, 44, r.h-74*r.sy, 2, "L1 R1 GOPHER   L2 R2 COURSE   UP DOWN BOTS")
			hudText(r, 44, r.h-54*r.sy, 2, "SELECT CLASS   CIRCLE LAPS")
			if !n.req.Ready && g.pad2Ready() {
				hint := "P2 PRESS START"
				if n.players > 1 {
					hint = "P2 START LEAVE"
				} else if len(n.lobby.Slots) >= proto.MaxKarts {
					hint = "LOBBY FULL"
				}
				hudText(r, 300, r.h-30*r.sy, 2, hint)
			}
		}
	case netFailed:
		hudText(r, 44, y, 2, n.status)
		hudText(r, 44, y+24*r.sy, 2, "PRESS ANY BUTTON")
	default:
		dots := (g.frame / 20) % 4
		hudText(r, 44, y, 2, n.status+"...."[:dots])
	}
	if !g.editor.on {
		hudText(r, 44, r.h-30*r.sy, 1, "TRIANGLE  BACK")
	}
	drawFade(g)
}

// drawFade draws the fade in of a screen and its fade out.
func drawFade(g *game) {
	r := g.r
	t := &g.title
	age := g.frame - t.shown
	alpha := float32(0)
	if age < fadeFrames {
		alpha = 1 - float32(age)/fadeFrames
	}
	if t.fadeAt >= 0 {
		alpha = float32(g.frame-t.fadeAt) / fadeFrames
	}
	if alpha > 0 {
		gskit.PrimSprite(r.gs, 0, 0, r.w, r.h, 6, gskit.GS_SETREG_RGBAQ(0, 0, 0, uint8(0x80*alpha), 0))
	}
}
