package session

// skygear patch: exercise the same request and packet paths as the client.
import (
	"errors"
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
	secondIcon := item.NewStack(item.Stick{}, 2)
	pressed := 0
	chest := inventory.New(128, nil)
	stack := item.NewStack(item.Stick{}, 8)
	_ = chest.SetItem(127, stack)
	s.SetInventoryExtension(nil, func(_ *world.Tx, pos *cube.Pos) []ExtendedSlot {
		slots := []ExtendedSlot{{Icon: icon, Press: func(*world.Tx, Controllable) { pressed++ }}, {Icon: secondIcon}}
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
	bad.Destination = button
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
	// Linked slots participate in cursor movements, swaps and direct deposits.
	read := func(inv *inventory.Inventory, idx int) item.Stack {
		it, err := inv.Item(idx)
		if err != nil {
			t.Fatal(err)
		}
		return it
	}
	linked := func() protocol.StackRequestSlotInfo {
		return slot(protocol.ContainerCombinedHotBarAndInventory, 165, read(chest, 127))
	}
	take := &protocol.TakeStackRequestAction{}
	take.Source = linked()
	take.Destination = slot(protocol.ContainerCursor, 0, item.Stack{})
	take.Count = 2
	run(true, take)
	check(1)
	place := &protocol.PlaceStackRequestAction{}
	place.Source = slot(protocol.ContainerCursor, 0, read(s.ui, 0))
	place.Source.StackNetworkID = id // the next input can precede the acknowledgement
	place.Destination = linked()
	place.Destination.StackNetworkID = id
	place.Count = 2
	run(true, place)
	check(3)
	if !read(s.ui, 0).Empty() {
		t.Fatal("cursor not cleared")
	}
	coal := item.NewStack(item.Coal{}, 4)
	_ = s.inv.SetItem(9, coal)
	swap := &protocol.SwapStackRequestAction{Source: linked(), Destination: slot(protocol.ContainerInventory, 9, coal)}
	run(true, swap)
	if !read(chest, 127).Equal(coal) || read(s.inv, 9).Count() != 3 {
		t.Fatal("swap did not reach chest")
	}
	s.refreshTail(nil)
	if len(s.packets) != 0 {
		t.Fatal("duplicate update after successful move")
	}
	// Stale prediction after another viewer changed the same stack.
	_ = chest.SetItem(127, item.NewStack(item.Stick{}, 9))
	s.refreshTail(nil)
	if len(s.packets) != 1 {
		t.Fatal("expected one live chest update")
	}
	update := (<-s.packets).(*packet.InventorySlot)
	if update.Slot != 165 || update.NewItem.Stack.Count != 9 {
		t.Fatal("wrong linked slot update")
	}
	run(false, swap)
	check(9)
	// The client chose the chest even though the player holds the same item.
	auto.NumberOfCrafts = 4
	consume := &protocol.ConsumeStackRequestAction{}
	consume.Source = linked()
	consume.Count = 8
	run(true, auto, consume)
	check(1)
	if read(s.inv, 9).Count() != 3 || read(s.ui, craftingResult).Count() != 4 {
		t.Fatal("batch used a different ingredient source")
	}
	// A failed batch must restore both inventories, not consume the cursor.
	_ = s.ui.SetItem(0, item.NewStack(item.Stick{}, 10))
	run(false, auto)
	check(1)
	if read(s.inv, 9).Count() != 3 || read(s.ui, 0).Count() != 10 {
		t.Fatal("failed batch changed items")
	}
	// Spread a batch across two physical slots and deposit its output into
	// an empty linked slot in the very same request.
	_ = chest.SetItem(0, item.NewStack(item.Stick{}, 4))
	out := &protocol.PlaceStackRequestAction{}
	out.Source = slot(protocol.ContainerCreatedOutput, craftingResult, item.Stack{})
	out.Source.StackNetworkID = id - 1
	out.Destination = slot(protocol.ContainerCombinedHotBarAndInventory, 39, item.Stack{})
	out.Count = 4
	run(true, auto, out)
	check(0)
	if !read(chest, 0).Empty() || !read(s.inv, 9).Empty() || !read(chest, 1).Equal(coal) || !read(s.ui, craftingResult).Empty() {
		t.Fatal("batch did not consume and deposit exactly once")
	}
	s.closeWindow(true)
	contents(38)
	run(false, move)
	check(0)
}

// Bedrock 1.26.71 places the results description before the consume actions.
// A batch can reuse the ingredient slot for its output in this same request.
func TestBatchCraftReusesPredictedSlot(t *testing.T) {
	s := &Session{packets: make(chan packet.Packet, 32), inv: inventory.New(36, nil), ui: inventory.New(54, nil)}
	s.openedContainerID.Store(protocol.ContainerTypeWorkbench)
	h := &ItemStackRequestHandler{current: time.Now(), changes: map[byte]map[byte]changeInfo{}, responseChanges: map[int32]map[*inventory.Inventory]map[byte]responseChange{}}
	sticks := item.NewStack(item.Stick{}, 8)
	coal := item.NewStack(item.Coal{}, 1)
	s.recipes = map[uint32]recipe.Recipe{1: recipe.NewShapeless([]recipe.Item{sticks.Grow(-7), sticks.Grow(-7)}, coal, "crafting_table")}
	chest := inventory.New(27, nil)
	s.tail = []ExtendedSlot{{}, {}, {Inventory: chest}}
	_ = chest.SetItem(0, sticks)
	_ = s.inv.SetItem(9, sticks.Grow(0))
	slot := func(id, index byte, net int32) protocol.StackRequestSlotInfo {
		return protocol.StackRequestSlotInfo{Container: protocol.FullContainerName{ContainerID: id}, Slot: index, StackNetworkID: net}
	}
	auto := &protocol.AutoCraftRecipeStackRequestAction{RecipeNetworkID: 1, NumberOfCrafts: 4}
	first, second := &protocol.ConsumeStackRequestAction{}, &protocol.ConsumeStackRequestAction{}
	first.Source = slot(protocol.ContainerCombinedHotBarAndInventory, 38, item_id(sticks))
	second.Source = slot(protocol.ContainerCombinedHotBarAndInventory, 38, -1)
	first.Count, second.Count = 4, 4
	out := &protocol.PlaceStackRequestAction{}
	out.Source = slot(protocol.ContainerCreatedOutput, craftingResult, -1)
	out.Destination = second.Source
	out.Count = 4
	req := protocol.ItemStackRequest{RequestID: -1, Actions: []protocol.StackRequestAction{auto, &protocol.CraftResultsDeprecatedStackRequestAction{TimesCrafted: 4}, first, second, out}}
	if err := h.handleRequest(req, s, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := chest.Item(0); !got.Equal(coal.Grow(3)) {
		t.Fatal("wrong result in reused slot")
	}
	if got, _ := s.inv.Item(9); !got.Equal(sticks) {
		t.Fatal("wrong source consumed")
	}
}

func TestRejectedCraftReportsMissingMaterialsAfterRollback(t *testing.T) {
	s := &Session{packets: make(chan packet.Packet, 32), inv: inventory.New(36, nil), ui: inventory.New(54, nil)}
	s.openedContainerID.Store(protocol.ContainerTypeWorkbench)
	h := &ItemStackRequestHandler{current: time.Now(), changes: map[byte]map[byte]changeInfo{}, responseChanges: map[int32]map[*inventory.Inventory]map[byte]responseChange{}}
	stick := item.NewStack(item.Stick{}, 1)
	_ = s.inv.SetItem(9, stick)
	s.recipes = map[uint32]recipe.Recipe{1: recipe.NewShapeless([]recipe.Item{stick, stick}, item.NewStack(item.Coal{}, 1), "crafting_table")}
	reports := 0
	s.HandleCraftRejection(func(_ Controllable, err error) {
		reports++
		got, _ := s.inv.Item(9)
		if !errors.Is(err, ErrCraftMaterials) || !got.Equal(stick) {
			t.Fatalf("report %v after rollback: %v", err, got)
		}
	})
	req := protocol.ItemStackRequest{RequestID: -1, Actions: []protocol.StackRequestAction{&protocol.AutoCraftRecipeStackRequestAction{RecipeNetworkID: 1, NumberOfCrafts: 1}}}
	if h.handleRequest(req, s, nil, nil) == nil || reports != 1 {
		t.Fatal("expected one rejection")
	}
}
