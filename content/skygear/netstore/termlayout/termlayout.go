// Package termlayout is the slots of the storage network terminal's window,
// which the server (netstore) fills and the pack (tools/termuigen) draws.
//
// Each cell has an empty deposit target, a real stack for withdrawals,
// and an independent picture showing the total. Deposit targets come first
// for quick moves. A separate slot holds the page counter.
package termlayout

const (
	Insert0 = 0
	Inserts = Kinds
	Take0   = Insert0 + Inserts
	Kinds   = 9 * 5
	Show0   = Take0 + Kinds
	Page    = Show0 + Kinds
	Button0 = Page + 1
	Buttons = 9
	Size    = Button0 + Buttons
)

// The buttons, in the order of their column.
const (
	Prev = Button0 + iota
	Search
	Sort
	Info
	Grid
	Tasks
	TakeMatching
	PutAll
	Next
)
