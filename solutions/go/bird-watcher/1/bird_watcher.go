package birdwatcher

// TotalBirdCount return the total bird count by summing
// the individual day's counts.
func TotalBirdCount(birdsPerDay []int) int {
	total := 0

	for i := 0; i < len(birdsPerDay); i++ {
		total += birdsPerDay[i]
	}
	
	return total
}

// BirdsInWeek returns the total bird count by summing
// only the items belonging to the given week.
func BirdsInWeek(birdsPerDay []int, week int) int {
	total := 0
	max := 7 * week
	min := max - 7

	for i := min; i < max; i++ {
		total += birdsPerDay[i]
	}
	
	return total
}

// FixBirdCountLog returns the bird counts after correcting
// the bird counts for alternate days.
func FixBirdCountLog(birdsPerDay []int) []int {
	fixedBirdsPerDay := birdsPerDay

	for i := 0; i < len(birdsPerDay); i += 2 {
		fixedBirdsPerDay[i]++
	} 

	return fixedBirdsPerDay
}
