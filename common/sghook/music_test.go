package sghook

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// TestMusicEvents: the play event has the bytes captured from playMusic of the
// script API (client 1.26.71), the stop event the same shape.
func TestMusicEvents(t *testing.T) {
	for _, c := range []struct {
		pk   packet.Packet
		id   int32
		data string
	}{
		{playMusic("wiki.bgm.b", time.Second), 1901, "BQtmYWRlU2Vjb25kcwAAgD8BCnJlcGVhdE1vZGUBCAl0cmFja05hbWUKd2lraS5iZ20uYgUGdm9sdW1lAACAPwA="},
		{stopMusic(time.Second), 1902, base64.StdEncoding.EncodeToString([]byte("\x05\x0bfadeSeconds\x00\x00\x80\x3f\x00"))},
	} {
		e := c.pk.(*packet.LevelEventGeneric)
		if got := base64.StdEncoding.EncodeToString(e.SerialisedEventData); e.EventID != c.id || got != c.data {
			t.Errorf("event %d %s, want %d %s", e.EventID, got, c.id, c.data)
		}
	}
}
