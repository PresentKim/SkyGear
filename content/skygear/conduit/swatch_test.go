package conduit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/presentkim/skygear/common/invui"
)

func TestChannelColoursHaveSwatchTextures(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "assets", "resourcepack", "skygear", filepath.FromSlash(invui.SideSwatchDir))
	for c := range ChannelColours {
		hex := strings.TrimPrefix(ChannelColour(c), "#")
		if _, err := os.Stat(filepath.Join(dir, hex+".png")); err != nil {
			t.Errorf("channel %d: %v", c, err)
		}
	}
}
