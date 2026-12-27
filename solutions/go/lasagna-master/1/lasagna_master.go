package lasagnamaster

func PreparationTime(layers []string, prepTime int) (avgTime int) {	
	avgTime = 0
	
	if (prepTime == 0) {
		prepTime = 2
	}

	for range layers {
		avgTime += prepTime 
	} 

	return avgTime
}

const NoodlePerLayer int = 50
const SaucePerLayer float64 = 0.2

func Quantities(layers []string) (noodles int, sauce float64) {
	noodles = 0
	sauce = 0

	for _, layer := range layers {
		switch layer {
		case "noodles":
			noodles += NoodlePerLayer
		case "sauce":
			sauce += SaucePerLayer
		}
	}

	return noodles, sauce
}

func AddSecretIngredient(secretIngredients []string, ownIngredients []string) {
	ownIngredients[len(ownIngredients) - 1] = secretIngredients[len(secretIngredients) - 1]
}

func ScaleRecipe(portions []float64, count int) (scaled []float64) {
	scaled = []float64{}

	for i := range portions {
		scaled = append(scaled, portions[i] * float64(count) / 2)
	}

	return scaled
}

