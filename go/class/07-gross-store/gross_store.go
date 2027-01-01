package gross

// Units returns a map from unit name to the number of pieces in that unit:
//
//	quarter_of_a_dozen    3
//	half_of_a_dozen       6
//	dozen                12
//	small_gross         120
//	gross               144
//	great_gross        1728
func Units() map[string]int {
	return map[string]int{
		"quarter_of_a_dozen": 3,
		"half_of_a_dozen":    6,
		"dozen":              12,
		"small_gross":        120,
		"gross":              144,
		"great_gross":        1728,
	}
}

// NewBill returns a new, empty bill. Callers must be able to add items to it.
func NewBill() map[string]int {
	return map[string]int{}
}

// AddItem adds one unit of item to the bill and returns true.
// The bill stores pieces, so adding a "dozen" of an item adds 12.
//
//   - unit is not in units: return false and leave the bill unchanged.
//   - item is already in the bill: increase its quantity.
func AddItem(bill, units map[string]int, item, unit string) bool {
	// First check if given unit is not in units
	u, ok := units[unit]
	if !ok {
		return false
	}

	bill[item] += u
	return true
}

// RemoveItem takes one unit of item off the bill and returns true.
//
//   - item is not in the bill: return false.
//   - unit is not in units: return false.
//   - the new quantity would be below 0: return false.
//   - the new quantity is exactly 0: remove the item from the bill entirely.
//
// Whenever it returns false, the bill is unchanged.
func RemoveItem(bill, units map[string]int, item, unit string) bool {
	// Check if item is not in the bill
	qty, ok := bill[item]
	if !ok {
		return false
	}
	// Check if unit is not in the units
	size, ok := units[unit]
	if !ok {
		return false
	}
	amountLeft := qty - size
	// Check if new quantity would be below 0
	if amountLeft < 0 {
		return false
	}
	// If exactly 0, we remove the item
	if amountLeft == 0 {
		delete(bill, item)
		return true
	}
	// Otherwise just remove it
	bill[item] = amountLeft
	return true
}

// GetItem returns the quantity of item in the bill, and true.
// If item is not in the bill, it returns 0 and false.
func GetItem(bill map[string]int, item string) (int, bool) {
	if _, ok := bill[item]; !ok {
		return 0, false
	}
	return bill[item], true
}
