package session

// skygear patch: a client-only tail on window zero. Never grow the player's
// real inventory, which is also used by pickups, death drops and persistence.
import (
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

// InventoryExtension builds a tail for the current world transaction.
// The position is non-nil only at an open workbench.
type InventoryExtension func(*world.Tx, *cube.Pos) []ExtendedSlot

// ExtendedSlot is either a button, or a live crafting source.
type ExtendedSlot struct {
	Icon      item.Stack
	Press     func(*world.Tx, Controllable)
	Inventory *inventory.Inventory
	Slot      int
}

func (e ExtendedSlot) stack() item.Stack {
	if e.Inventory == nil {
		return e.Icon
	}
	it, _ := e.Inventory.Item(e.Slot)
	return it
}

// SetInventoryExtension installs or clears the player's extension.
func (s *Session) SetInventoryExtension(tx *world.Tx, f InventoryExtension) {
	if s == Nop {
		return
	}
	s.extension = f
	s.tail = nil
	s.tailIDs = nil
	if f != nil {
		s.tail = f(tx, nil)
	}
	s.sendInv(s.inv, protocol.WindowIDInventory)
}

func (s *Session) refreshTail(tx *world.Tx) {
	if s.extension == nil || !s.containerOpened.Load() || s.openedContainerID.Load() != protocol.ContainerTypeWorkbench {
		return
	}
	s.tail = s.extension(tx, s.openedPos.Load())
	if len(s.tail) != len(s.tailIDs) {
		s.sendInv(s.inv, protocol.WindowIDInventory)
		return
	}
	for i, slot := range s.tail {
		it := slot.stack()
		if id := item_id(it); id != s.tailIDs[i] {
			s.tailIDs[i] = id
			s.sendItem(it, s.inv.Size()+i, protocol.WindowIDInventory)
		}
	}
}

func (s *Session) extended(index int) (ExtendedSlot, bool) {
	i := index - s.inv.Size()
	if i < 0 || i >= len(s.tail) {
		return ExtendedSlot{}, false
	}
	return s.tail[i], true
}

func (s *Session) tailSlot(slot protocol.StackRequestSlotInfo) bool {
	switch slot.Container.ContainerID {
	case protocol.ContainerHotBar, protocol.ContainerInventory, protocol.ContainerCombinedHotBarAndInventory:
		return int(slot.Slot) >= s.inv.Size()
	}
	return false
}

// Only direct moves into the workbench grid may take from a linked slot.
// Reject even valid button drops so the client undoes the predicted decrement.
func (s *Session) rejectTail(req protocol.ItemStackRequest, tx *world.Tx, c Controllable) bool {
	for _, action := range req.Actions {
		var from, to protocol.StackRequestSlotInfo
		switch a := action.(type) {
		case *protocol.DropStackRequestAction:
			if !s.tailSlot(a.Source) {
				continue
			}
			e, ok := s.extended(int(a.Source.Slot))
			if ok && e.Press != nil && len(req.Actions) == 1 && a.Count == 1 && a.Source.StackNetworkID == item_id(e.Icon) {
				s.inTransaction.Store(false)
				defer s.inTransaction.Store(true)
				e.Press(tx, c)
			}
			return true
		case *protocol.TakeStackRequestAction:
			from, to = a.Source, a.Destination
		case *protocol.PlaceStackRequestAction:
			from, to = a.Source, a.Destination
		case *protocol.SwapStackRequestAction:
			if s.tailSlot(a.Source) || s.tailSlot(a.Destination) {
				return true
			}
			continue
		case *protocol.DestroyStackRequestAction:
			if s.tailSlot(a.Source) {
				return true
			}
			continue
		case *protocol.MineBlockStackRequestAction:
			if a.HotbarSlot >= int32(s.inv.Size()) {
				return true
			}
			continue
		default:
			continue
		}
		if s.tailSlot(to) {
			return true
		}
		if s.tailSlot(from) {
			e, ok := s.extended(int(from.Slot))
			if !ok || e.Inventory == nil || to.Container.ContainerID != protocol.ContainerCraftingInput || to.Slot < craftingGridLargeOffset || to.Slot >= craftingGridLargeOffset+craftingGridSizeLarge {
				return true
			}
		}
	}
	return false
}

type physicalSlot struct {
	inv   *inventory.Inventory
	index int
}

// Keep protocol indices for predictions and response packets. Only actual
// inventory reads, writes, take events and rollback use the physical index.
func (s *Session) physical(inv *inventory.Inventory, i int) (*inventory.Inventory, int) {
	if inv == s.inv && i >= inv.Size() {
		if e, ok := s.extended(i); ok && e.Inventory != nil {
			return e.Inventory, e.Slot
		}
	}
	return inv, i
}
