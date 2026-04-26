package piscine

func Enigma(a ***int, b *int, c *******int, d ****int) {
	// 1. Capture the actual integer values currently held at the end of each pointer chain.
	// We use the correct number of asterisks to "reach" the int.
	valA := ***a
	valB := *b
	valC := *******c
	valD := ****d

	// 2. Reassign the values according to the instructions.
	// a into c
	*******c = valA

	// c into d
	****d = valC

	// d into b
	*b = valD

	// b into a
	***a = valB
}
