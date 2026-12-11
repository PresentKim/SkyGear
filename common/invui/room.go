package invui

import (
	"sync"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// RoomSlot is the slot of the player's inventory the client sees empty while
// the menu is open over a full inventory: a quick move, the press of a slot
// button, sends nothing when the client finds no room for the item.
const RoomSlot = 35

var rooms sync.Map

// keepRoom shows RoomSlot empty to p's client while p's inventory is full,
// and its item again once it is not.
func (w *window) keepRoom(p *player.Player) {
	if !inventoryFull(p) {
		w.unhide(p)
		return
	}
	w.mu.Lock()
	hidden := w.hidden
	w.hidden = true
	w.mu.Unlock()
	if hidden {
		return
	}
	c := sghook.Of(p)
	if c == nil {
		return
	}
	rooms.Store(c, roomOf{w: w, h: p.H()})
	sghook.WritePacket(sghook.Session(p), &packet.InventorySlot{WindowID: protocol.WindowIDInventory, Slot: RoomSlot})
}

// unhide shows p's client the real contents of its inventory again.
func (w *window) unhide(p *player.Player) {
	w.mu.Lock()
	hidden := w.hidden
	w.hidden = false
	w.mu.Unlock()
	if !hidden {
		return
	}
	if c := sghook.Of(p); c != nil {
		rooms.Delete(c)
	}
	sghook.SendInventory(sghook.Session(p), p.Inventory(), protocol.WindowIDInventory)
}

type roomOf struct {
	w *window
	h *world.EntityHandle
}

// The server never sees RoomSlot empty, so it would refuse the quick moves
// into it before the window's handler runs: they are answered and pressed
// here instead.
func init() {
	sghook.OnClientPacket(func(c *sghook.Conn, pk packet.Packet) bool {
		r, ok := pk.(*packet.ItemStackRequest)
		if !ok {
			return false
		}
		v, ok := rooms.Load(c)
		if !ok {
			return false
		}
		room := v.(roomOf)
		type press struct {
			slot int
			drop bool
		}
		presses := make([]press, 0, len(r.Requests))
		for _, req := range r.Requests {
			slot, drop, ok := menuSource(req)
			if !ok {
				return false
			}
			presses = append(presses, press{slot, drop})
		}
		resp := &packet.ItemStackResponse{}
		for _, req := range r.Requests {
			resp.Responses = append(resp.Responses, protocol.ItemStackResponse{Status: protocol.ItemStackResponseStatusError, RequestID: req.RequestID})
		}
		_ = c.WritePacket(resp)
		for _, p := range presses {
			room.w.pressSlot(room.h, p.slot, p.drop)
		}
		return true
	})
}

// menuSource is the window slot a request takes its item from, and whether
// it drops it, if it takes one from the menu window.
func menuSource(req protocol.ItemStackRequest) (slot int, drop, ok bool) {
	for _, a := range req.Actions {
		var src protocol.StackRequestSlotInfo
		switch a := a.(type) {
		case *protocol.TakeStackRequestAction:
			src = a.Source
		case *protocol.PlaceStackRequestAction:
			src = a.Source
		case *protocol.SwapStackRequestAction:
			src = a.Source
		case *protocol.DropStackRequestAction:
			src, drop = a.Source, true
		default:
			continue
		}
		if src.Container.ContainerID == protocol.ContainerLevelEntity {
			return int(src.Slot), drop, true
		}
	}
	return 0, false, false
}
