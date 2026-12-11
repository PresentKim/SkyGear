package skygear

import (
	"encoding/binary"
	"fmt"
	"sort"
	"testing"

	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/content/skygear/conduit"
)

// probeHash is Dragonfly's network block hash of a state
// (world.networkBlockHash): FNV-1a 32 of its NBT, the states sorted by name.
func probeHash(name string, props map[string]any) uint32 {
	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var d []byte
	str := func(s string) { d = binary.LittleEndian.AppendUint16(d, uint16(len(s))); d = append(d, s...) }
	d = append(d, 10, 0, 0, 8)
	str("name")
	str(name)
	d = append(d, 10)
	str("states")
	for _, k := range keys {
		switch v := props[k].(type) {
		case string:
			d = append(d, 8)
			str(k)
			str(v)
		case uint8, int8, bool:
			b := byte(0)
			switch v := v.(type) {
			case uint8:
				b = v
			case int8:
				b = byte(v)
			case bool:
				if v {
					b = 1
				}
			}
			d = append(d, 1)
			str(k)
			d = append(d, b)
		case int16:
			d = append(d, 2)
			str(k)
			d = binary.LittleEndian.AppendUint16(d, uint16(v))
		case uint16:
			d = append(d, 2)
			str(k)
			d = binary.LittleEndian.AppendUint16(d, v)
		case int32:
			d = append(d, 3)
			str(k)
			d = binary.LittleEndian.AppendUint32(d, uint32(v))
		case uint32:
			d = append(d, 3)
			str(k)
			d = binary.LittleEndian.AppendUint32(d, v)
		default:
			panic(fmt.Sprintf("state %s of %s: %T", k, name, v))
		}
	}
	d = append(d, 0, 0)
	h := uint32(2166136261)
	for _, b := range d {
		h ^= uint32(b)
		h *= 16777619
	}
	return h
}

// TestBundleNetworkHashes: Dragonfly panics at start when two states share a
// network block hash (the hash is checked here against its own, to show that
// probeHash is the same). The 74,498 states of the conduit bundles take many
// hashes, so a new block can meet one: then rename the bundle blocks.
func TestBundleNetworkHashes(t *testing.T) {
	seen := map[uint32]string{}
	bundles := 0
	for _, b := range world.Blocks() {
		name, props := b.EncodeBlock()
		if name == "minecraft:unknown" {
			continue
		}
		h := probeHash(name, props)
		if rid, ok := world.DefaultBlockRegistry.HashToRuntimeID(h); !ok || rid != world.BlockRuntimeID(b) {
			t.Fatalf("%s %v: hash %d is not its network hash", name, props, h)
		}
		if other, ok := seen[h]; ok {
			t.Fatalf("%s %v meets %s", name, props, other)
		}
		seen[h] = name
		if _, ok := b.(conduit.Bundle); ok {
			bundles++
		}
	}
	if bundles != 2*193*193 {
		t.Fatalf("%d bundle states", bundles)
	}
}
