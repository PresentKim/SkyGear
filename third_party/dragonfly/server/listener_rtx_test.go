package server

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"github.com/sandertv/gophertunnel/minecraft/resource"
)

func TestRayTracingPackAdvertisement(t *testing.T) {
	conf := Config{Log: slog.Default(), Allower: allower{}}
	for _, capability := range []string{"pbr", "raytraced"} {
		dir := t.TempDir()
		manifest := fmt.Sprintf(`{"format_version":2,"header":{"name":"test","description":"test","uuid":"%s","version":[1,0,0]},"modules":[{"type":"resources","uuid":"%s","version":[1,0,0]}],"capabilities":["%s"]}`, uuid.New(), uuid.New(), capability)
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0600); err != nil {
			t.Fatal(err)
		}
		conf.Resources = append(conf.Resources, resource.MustReadPath(dir))
	}
	cfg := listenerConfig(conf)
	if len(cfg.AcceptedProtocols) == 0 {
		t.Fatal("missing pack protocol")
	}
	info := &packet.ResourcePacksInfo{TexturePacks: []protocol.TexturePackInfo{
		{UUID: conf.Resources[1].UUID()}, {UUID: conf.Resources[0].UUID()},
	}}
	out := cfg.AcceptedProtocols[0].ConvertFromLatest(info, nil)[0].(*packet.ResourcePacksInfo)
	if !out.TexturePacks[0].RTXEnabled || out.TexturePacks[1].RTXEnabled {
		t.Fatal("only raytraced packs should advertise RTX")
	}
}
