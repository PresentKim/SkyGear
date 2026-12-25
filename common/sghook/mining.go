package sghook

import "github.com/sandertv/gophertunnel/minecraft/protocol/packet"

func init() {
	// Dragonfly packs the hit face into the high byte of event 2014.
	// On large palettes the low 16 bits alone can point to a different block.
	// Events 3603..3608 carry the face in the event type
	// (down, up, north, south, west, east) and leave the ID on its own.
	OnServerPacket(func(_ *Conn, pk packet.Packet) bool {
		ev, ok := pk.(*packet.LevelEvent)
		if !ok || ev.EventType != packet.LevelEventParticlesCrackBlock {
			return false
		}
		id, face := ev.EventData&0xffffff, ev.EventData>>24
		if id > 0xffff && face >= 0 && face < 6 {
			ev.EventType = packet.LevelEventParticlesCrackBlockDown + face
			ev.EventData = id
		}
		return false
	})
}
