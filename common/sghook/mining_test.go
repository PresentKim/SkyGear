package sghook

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestMiningParticleRuntimeID(t *testing.T) {
	f := &fakeConn{}
	c := conn{&Conn{Conn: f}}
	send := func(kind, data, wantKind, wantData int32) {
		t.Helper()
		pos := mgl32.Vec3{3, 75, -7}
		n := len(f.out)
		if err := c.WritePacket(&packet.LevelEvent{EventType: kind, EventData: data, Position: pos}); err != nil {
			t.Fatal(err)
		}
		if len(f.out) != n+1 {
			t.Fatal("expected one particle event")
		}
		got := f.out[n].(*packet.LevelEvent)
		if got.EventType != wantKind || got.EventData != wantData || got.Position != pos {
			t.Errorf("got %+v, want event %d data %d at %v", got, wantKind, wantData, pos)
		}
	}
	const crack = packet.LevelEventParticlesCrackBlock
	// In the SkyGear palette stripped oak (99908) aliases a conduit (34372)
	// when truncated to 16 bits. Infested leaves (102109) alias 36573.
	for face, kind := range []int32{
		packet.LevelEventParticlesCrackBlockDown, packet.LevelEventParticlesCrackBlockUp,
		packet.LevelEventParticlesCrackBlockNorth, packet.LevelEventParticlesCrackBlockSouth,
		packet.LevelEventParticlesCrackBlockWest, packet.LevelEventParticlesCrackBlockEast,
	} {
		for _, id := range []int32{65536, 99908, 99909, 99910, 102109} {
			send(crack, id|int32(face)<<24, kind, id)
		}
	}
	for _, id := range []int32{2122, 41078, 65535} {
		send(crack, id|5<<24, crack, id|5<<24)
	}
	send(crack, 99908|6<<24, crack, 99908|6<<24)
	send(packet.LevelEventParticlesDestroyBlock, 99908, packet.LevelEventParticlesDestroyBlock, 99908)
}
