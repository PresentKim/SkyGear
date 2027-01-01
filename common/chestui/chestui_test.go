package chestui

import (
	"bytes"
	"slices"
	"testing"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/presentkim/skygear/common/sghook"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestTitle(t *testing.T) {
	const r9 = "§r§r§r§r§r§r§r§r§r"
	for _, c := range []struct {
		size int
		want string
	}{
		{1, "§1§0" + r9 + "x"},
		{9, "§1§0" + r9 + "x"},
		{10, "§2§0" + r9 + "x"},
		{27, "§3§0" + r9 + "x"},
		{54, "§6§0" + r9 + "x"},
		{55, "§6§1" + r9 + "x"},
		{200, "§6§1" + r9 + "x"},
	} {
		if got := Title(c.size, "x"); got != c.want {
			t.Errorf("Title(%d) = %q, want %q", c.size, got, c.want)
		}
	}
}

func TestStorageOnChange(t *testing.T) {
	s := NewStorage(30, "t")
	var changed []int
	s.OnChange(func(slot int, _, _ item.Stack) { changed = append(changed, slot) })
	_ = s.Inventory().SetItem(29, item.NewStack(item.Apple{}, 3))
	if len(changed) != 1 || changed[0] != 29 {
		t.Fatalf("onChange %v", changed)
	}
}

func TestLocalizeSlot(t *testing.T) {
	saved := Localize
	t.Cleanup(func() { Localize = saved })
	Localize = func(lang string, it item.Stack) (string, []string, bool) {
		return lang + ":" + it.CustomName(), []string{lang}, true
	}
	s := NewStorage(9, "t")
	_ = s.Inventory().SetItem(0, item.NewStack(item.Apple{}, 1).WithCustomName("ko name"))
	w := &window{inv: s.Inventory()}
	rid, _, _ := world.ItemRuntimeID(item.Apple{})
	shared := map[string]any{"display": map[string]any{"Name": "ko name", "Lore": []string{"old"}}}
	apple := protocol.ItemStack{ItemType: protocol.ItemType{NetworkID: rid}, NBTData: shared}
	localizeSlot("en", w, 0, &apple)
	display := apple.NBTData["display"].(map[string]any)
	if display["Name"] != "en:ko name" || len(display["Lore"].([]string)) != 1 || display["Lore"].([]string)[0] != "en" {
		t.Fatalf("display %v", display)
	}
	if shared["display"].(map[string]any)["Name"] != "ko name" {
		t.Fatal("changed the NBT it was given")
	}
	other := protocol.ItemStack{ItemType: protocol.ItemType{NetworkID: rid + 1}, NBTData: map[string]any{}}
	localizeSlot("en", w, 0, &other)
	if _, ok := other.NBTData["display"]; ok {
		t.Fatal("localized a stack of another item")
	}
}

func TestAddIdentifier(t *testing.T) {
	in, _ := nbt.Marshal(map[string]any{"idlist": []any{map[string]any{"id": "minecraft:pig"}}})
	var out struct {
		IDList []struct {
			ID string `nbt:"id"`
		} `nbt:"idlist"`
	}
	if err := nbt.Unmarshal(addIdentifier(in), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.IDList) != 2 || out.IDList[0].ID != "minecraft:pig" || out.IDList[1].ID != EntityIdentifier {
		t.Fatalf("idlist %+v", out.IDList)
	}
	first := addIdentifier(in)
	if again := addIdentifier(bytes.Clone(in)); &again[0] != &first[0] {
		t.Fatal("same input encoded again")
	}
	cow, _ := nbt.Marshal(map[string]any{"idlist": []any{map[string]any{"id": "minecraft:cow"}}})
	if bytes.Equal(addIdentifier(cow), first) {
		t.Fatal("other input given the cached output")
	}
	if got := addIdentifier([]byte{}); len(got) != 0 {
		t.Fatalf("bad input became %v", got)
	}
}

// recordConn records the packets written to it.
type recordConn struct {
	session.Conn
	out []packet.Packet
}

func (r *recordConn) WritePacket(pk packet.Packet) error {
	r.out = append(r.out, pk)
	return nil
}

// TestTeleportMovesWindow checks that a teleport of the player sent while a
// window is open goes out as a reset, with the window's entity at the
// player's feet and, when it rides, seated on the player again.
func TestTeleportMovesWindow(t *testing.T) {
	defer func(ride bool) { Options.Ride = ride }(Options.Ride)
	Options.Ride = true
	rc := &recordConn{}
	c := &sghook.Conn{Conn: rc}
	cl := &client{c: c}
	cl.win.Store(&window{cl: cl, runtimeID: 42})
	clients.Store(c, cl)
	defer clients.Delete(c)

	other := &packet.MovePlayer{EntityRuntimeID: 7, Position: mgl32.Vec3{0, 10, 0}, Mode: packet.MoveModeTeleport}
	normal := &packet.MovePlayer{EntityRuntimeID: selfRuntimeID, Position: mgl32.Vec3{0, 10, 0}, Mode: packet.MoveModeNormal}
	if serverPacket(c, other) || serverPacket(c, normal) || len(rc.out) != 0 {
		t.Fatalf("took a move of another entity or a normal move: wrote %v", rc.out)
	}
	tp := &packet.MovePlayer{EntityRuntimeID: selfRuntimeID, Position: mgl32.Vec3{16, 80, -16}, Mode: packet.MoveModeTeleport,
		TeleportData: protocol.Option(protocol.TeleportData{TeleportCause: packet.TeleportCauseUnknown})}
	if !serverPacket(c, tp) {
		t.Fatal("the teleport was not taken: the entity would follow it")
	}
	if len(rc.out) != 3 || rc.out[0] != packet.Packet(tp) {
		t.Fatalf("wrote %v, want the teleport, the entity's move and its link", rc.out)
	}
	if _, has := tp.TeleportData.Value(); tp.Mode != packet.MoveModeReset || has {
		t.Fatalf("the move went out in mode %d (teleport data %v), want a reset", tp.Mode, has)
	}
	m, ok := rc.out[1].(*packet.MoveActorAbsolute)
	want := mgl32.Vec3{16, 80 - eyeHeight, -16}
	if !ok || m.EntityRuntimeID != 42 || !m.Position.ApproxEqual(want) {
		t.Fatalf("moved %+v, want entity 42 at %v", rc.out[1], want)
	}
	if l, ok := rc.out[2].(*packet.SetActorLink); !ok || l.EntityLink != rideLink(42) {
		t.Fatalf("linked %+v, want entity 42 on the player", rc.out[2])
	}
}

// TestPairItems: the client sees two of a single item in a window of
// PairItems, and the count of anything else as it is.
func TestPairItems(t *testing.T) {
	c := &sghook.Conn{Conn: &recordConn{}}
	cl := &client{c: c}
	st := NewStorage(3, "x")
	defer st.Discard()
	cl.win.Store(&window{cl: cl, inv: st.Inventory(), state: open, windowID: 9})
	clients.Store(c, cl)
	defer clients.Delete(c)
	stack := func(n uint16) protocol.ItemInstance {
		return protocol.ItemInstance{Stack: protocol.ItemStack{Count: n}}
	}
	counts := func(window uint32) []uint16 {
		all := &packet.InventoryContent{WindowID: window, Content: []protocol.ItemInstance{stack(0), stack(1), stack(5)}}
		one := &packet.InventorySlot{WindowID: window, NewItem: stack(1)}
		serverPacket(c, all)
		serverPacket(c, one)
		return []uint16{all.Content[0].Stack.Count, all.Content[1].Stack.Count, all.Content[2].Stack.Count, one.NewItem.Stack.Count}
	}
	if got := counts(9); !slices.Equal(got, []uint16{0, 1, 5, 1}) {
		t.Fatalf("a storage without PairItems shows %v", got)
	}
	st.PairItems()
	if got := counts(9); !slices.Equal(got, []uint16{0, 2, 5, 2}) {
		t.Errorf("the window shows %v", got)
	}
	if got := counts(0); !slices.Equal(got, []uint16{0, 1, 5, 1}) {
		t.Errorf("another window shows %v", got)
	}
}

func TestSlotChanges(t *testing.T) {
	var c slotChanges
	for _, i := range []int{8, 2, 8, 1, 0, 2} {
		c.add(i)
	}
	if got := c.delta(); !slices.Equal(got, []int{8, 2, 1, 0}) {
		t.Fatalf("delta = %v", got)
	}
	c.add(242)
	c.add(1)
	if c.delta() != nil {
		t.Fatal("large batch should send full content")
	}
}
