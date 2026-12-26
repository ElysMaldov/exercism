package gross

// Units stores the Gross Store unit measurements.
func Units() map[string]int {
	measurements := map[string]int{
		"quarter_of_a_dozen": 3,
		"half_of_a_dozen": 6,
		"dozen": 12,
		"small_gross": 120,
		"gross": 144,
		"great_gross": 1728,
	}

	return measurements
}

// NewBill creates a new bill.
func NewBill() map[string]int {
	bill := map[string]int{}

	return bill
}

// AddItem adds an item to customer bill.
func AddItem(bill, units map[string]int, item, unit string) bool {
	val, exists := units[unit]
	if (exists == false) {
		return false
	}

	bill[item] = bill[item] + val

	return true
}

// RemoveItem removes an item from customer bill.
func RemoveItem(bill, units map[string]int, item, unit string) bool {
	qty, qExists := bill[item]
	if (qExists == false) {
		return false
	}

	value, uExists := units[unit]
	if (uExists == false) {
		return false
	}

	nQty := qty - value
	if (nQty < 0) {
		return false
	}

	if (nQty == 0) {
		delete(bill, item)
		return true
	}

	bill[item] = nQty

	return true
}

// GetItem returns the quantity of an item that the customer has in his/her bill.
func GetItem(bill map[string]int, item string) (int, bool) {
	qty, qExists := bill[item]
	if (qExists == false) {
		return 0, false
	}

	return qty, true
}
