package piscine

func UltimateDivMod(a *int, b *int) {
	tmpa := *a
	*a = *a / *b
	*b = tmpa % *b
}
