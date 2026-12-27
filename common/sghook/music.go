package sghook

import (
	"time"

	"github.com/df-mc/dragonfly/server/player"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// PlayMusic loops a track in the client's own music player, as playMusic of
// the script API does: on the music slider, in place of the music that plays.
// StopSound does not end it, StopMusic does.
func PlayMusic(p *player.Player, track string, fade time.Duration) {
	write(p, playMusic(track, fade))
}

// StopMusic ends the track of PlayMusic.
func StopMusic(p *player.Player, fade time.Duration) { write(p, stopMusic(fade)) }

func playMusic(track string, fade time.Duration) packet.Packet {
	return musicEvent(packet.LevelEventPlayCustomMusic, struct {
		Fade   float32 `nbt:"fadeSeconds"`
		Repeat byte    `nbt:"repeatMode"`
		Track  string  `nbt:"trackName"`
		Volume float32 `nbt:"volume"`
	}{float32(fade.Seconds()), 1, track, 1})
}

func stopMusic(fade time.Duration) packet.Packet {
	return musicEvent(packet.LevelEventStopCustomMusic, struct {
		Fade float32 `nbt:"fadeSeconds"`
	}{float32(fade.Seconds())})
}

// musicEvent writes the fields without the tag and the empty name of the
// compound around them, but with its end, as the client reads them.
func musicEvent(id int32, fields any) packet.Packet {
	data, err := nbt.Marshal(fields)
	if err != nil {
		panic(err) // the fields are plain numbers and strings
	}
	return &packet.LevelEventGeneric{EventID: id, SerialisedEventData: data[2:]}
}
