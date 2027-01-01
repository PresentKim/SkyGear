package invui

import (
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestRoomSlotStaysEmptyWhenTheInventoryIsSentAgain(t *testing.T) {
	full := func() []protocol.ItemInstance {
		items := make([]protocol.ItemInstance, 36)
		for i := range items {
			items[i].StackNetworkID = 1
		}
		return items
	}
	inv := &packet.InventoryContent{WindowID: protocol.WindowIDInventory, Content: full()}
	menu := &packet.InventoryContent{WindowID: 5, Content: full()}
	slot := &packet.InventorySlot{WindowID: protocol.WindowIDInventory, Slot: RoomSlot, NewItem: protocol.ItemInstance{StackNetworkID: 1}}
	for _, pk := range []packet.Packet{inv, menu, slot} {
		keepRoomEmpty(pk)
	}
	if inv.Content[RoomSlot].StackNetworkID != 0 || slot.NewItem.StackNetworkID != 0 {
		t.Error("the client sees an item in the room slot")
	}
	if inv.Content[RoomSlot-1].StackNetworkID != 1 || menu.Content[RoomSlot].StackNetworkID != 1 {
		t.Error("another slot was emptied")
	}
}

func TestMenuSourceIgnoresUnrelatedDrop(t *testing.T) {
	take := &protocol.TakeStackRequestAction{}
	take.Source.Container.ContainerID = protocol.ContainerLevelEntity
	take.Source.Slot = 42
	req := protocol.ItemStackRequest{Actions: []protocol.StackRequestAction{&protocol.DropStackRequestAction{}, take}}
	if slot, drop, ok := menuSource(req); !ok || slot != 42 || drop {
		t.Fatalf("source = %d drop = %v ok = %v", slot, drop, ok)
	}
}
