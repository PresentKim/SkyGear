package machine

import (
	"github.com/df-mc/dragonfly/server/item/category"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/presentkim/skygear/common/i18n"
)

// ButtonIcons name the button icons of machine windows, the network terminal
// and filters, drawn by tools/icontex in the control bar's thin style
// (textures/items/btn_<name>), apart from "stopped", the bold no-entry sign
// of a stopped machine.
var ButtonIcons = []string{
	"page_left", "page_right", "search", "sort", "grid", "tasks", "book",
	"take_matching", "put_all", "back", "up", "down", "allow", "deny", "stopped",
}

// Button is the icon item of a button in a chest window. It only ever sits
// in those windows, named by the window.
type Button struct{ Icon string }

func (b Button) EncodeItem() (string, int16) { return "skygear:btn_" + b.Icon, 0 }

// The inventory sort controls use a full stack so quick moves cannot top it up.
func (b Button) MaxCount() int {
	if b.Icon == "sort" {
		return 2
	}
	return 64
}

func (Button) Name() string { return i18n.T(i18n.Default, "name.Button") }

func (Button) Category() category.Category { return category.Items() }

func init() {
	for _, n := range ButtonIcons {
		world.RegisterItem(Button{Icon: n})
	}
}
