package lib

import "fmt"

func ShowMenu () {
	MAIN_MENU := []string{
		"Fahrenheit",
		"Reamur",
		"Kelvin",
	}

	fmt.Println("\nPilih Target Konversi")

	for x := range MAIN_MENU {
		fmt.Printf("%d. %s\n", x+1, MAIN_MENU[x])
	}
}