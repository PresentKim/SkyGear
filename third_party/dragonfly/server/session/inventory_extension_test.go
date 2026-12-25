package session

// skygear patch: exercise the same request and packet paths as the client.
import (
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/item/recipe"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"testing"
	"time"
)

func TestInventoryExtension(t *testing.T) {
	s := &Session{packets: make(chan packet.Packet, 64), inv: inventory.New(36, nil), ui: inventory.New(54, nil)}
	h := &ItemStackRequestHandler{current: time.Now(), changes: map[byte]map[byte]changeInfo{}, responseChanges: map[int32]map[*inventory.Inventory]map[byte]responseChange{}}
	icon := item.NewStack(item.Stick{}, 2)
	pressed := 0
	chest := inventory.New(128, nil)
	stack := item.NewStack(item.Stick{}, 8)
	_ = chest.SetItem(127, stack)
	s.SetInventoryExtension(nil, func(_ *world.Tx, pos *cube.Pos) []ExtendedSlot {
		slots := []ExtendedSlot{{Icon: icon, Press: func(*world.Tx, Controllable) { pressed++ }}, {Icon: item.NewStack(item.Stick{}, 2)}}
		if pos != nil {
			for i := range chest.Size() {
				slots = append(slots, ExtendedSlot{Inventory: chest, Slot: i})
			}
		}
		return slots
	})
	contents := func(n int) {
		t.Helper()
		pk := (<-s.packets).(*packet.InventoryContent)
		if len(pk.Content) != n || s.inv.Size() != 36 {
			t.Fatalf("size %d, real %d", len(pk.Content), s.inv.Size())
		}
	}
	contents(38)
	slot := func(id, idx byte, it item.Stack) protocol.StackRequestSlotInfo {
		return protocol.StackRequestSlotInfo{Container: protocol.FullContainerName{ContainerID: id}, Slot: idx, StackNetworkID: item_id(it)}
	}
	id := int32(0)
	run := func(success bool, actions ...protocol.StackRequestAction) {
		t.Helper()
		id--
		err := h.handleRequest(protocol.ItemStackRequest{RequestID: id, Actions: actions}, s, nil, nil)
		if (err == nil) != success {
			t.Fatalf("success=%v, err=%v", success, err)
		}
		for len(s.packets) > 0 {
			if pk, ok := (<-s.packets).(*packet.ItemStackResponse); ok {
				if (pk.Responses[0].Status == protocol.ItemStackResponseStatusOK) != success {
					t.Fatal("wrong response")
				}
				return
			}
		}
		t.Fatal("no response")
	}
	button := slot(protocol.ContainerInventory, 36, icon)
	drop := &protocol.DropStackRequestAction{Source: button, Count: 1}
	run(false, drop)
	run(false, drop, drop)
	run(false, &protocol.SwapStackRequestAction{Source: button})
	drop.Count = 2
	run(false, drop)
	if pressed != 1 {
		t.Fatalf("presses %d", pressed)
	}
	s.openedContainerID.Store(protocol.ContainerTypeWorkbench)
	s.openedPos.Store(&cube.Pos{})
	s.containerOpened.Store(true)
	s.refreshTail(nil)
	contents(166)
	move := &protocol.PlaceStackRequestAction{}
	move.Source = slot(protocol.ContainerCombinedHotBarAndInventory, 165, stack)
	move.Destination = slot(protocol.ContainerCraftingInput, 32, item.Stack{})
	move.Count = 2
	bad := *move
	bad.Destination = slot(protocol.ContainerInventory, 1, item.Stack{})
	run(false, &bad)
	// Use two aliases for the same chest slot, then force rollback.
	alias := *move
	alias.Source.Container.ContainerID = protocol.ContainerInventory
	alias.Source.StackNetworkID = id - 1
	alias.Destination.Slot++
	run(false, move, &alias, move)
	check := func(n int) {
		t.Helper()
		if got, _ := chest.Item(127); got.Count() != n {
			t.Fatalf("chest %d, want %d", got.Count(), n)
		}
	}
	check(8)
	run(true, move)
	check(6)
	if it, _ := s.ui.Item(32); it.Count() != 2 {
		t.Fatal("missing ingredients")
	}
	_ = s.ui.SetItem(32, item.Stack{})
	_ = chest.SetItem(127, item.NewStack(item.Stick{}, 5))
	run(false, move)
	check(5)
	s.recipes = map[uint32]recipe.Recipe{1: recipe.NewShapeless([]recipe.Item{item.NewStack(item.Stick{}, 2)}, item.NewStack(item.Coal{}, 1), "crafting_table")}
	auto := &protocol.AutoCraftRecipeStackRequestAction{}
	auto.RecipeNetworkID = 1
	auto.NumberOfCrafts = 1
	run(true, auto)
	check(3)
	if it, _ := s.ui.Item(craftingResult); it.Count() != 1 {
		t.Fatal("missing result")
	}
	s.closeWindow(true)
	contents(38)
	run(false, move)
	check(3)
}
