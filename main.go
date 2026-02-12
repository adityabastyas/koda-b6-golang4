package main

import "fmt"

func showMenu () {
	MAIN_MENU := []string{
		"Fahrenhet",
		"Reamur",
		"Kelvin",
	}

	fmt.Println("\nPilih Target Konversi")

	for x := range MAIN_MENU {
		fmt.Printf("%d. %s\n", x+1, MAIN_MENU[x])
	}
}

func main() {

	defer func ()  {
		if r := recover(); r!= nil {
			fmt.Println("Error,", r)
		}
		
	}()

	fmt.Println("\n---KONVERSI SUHU---")


	var c float64
	fmt.Print("\nMasukkan Suhu (c) : ")
	fmt.Scanln(&c)

	showMenu()

	var code string
	fmt.Print("Masukkan pilihan: ")
	fmt.Scanln(&code)

	switch code {
	case "1":
		f := (9.0/5.0)*c +32
		fmt.Println("--Hasil Konversi Celcius ke Fahrenheit :", f)

	case "2":
		r := (4.0/5.0)*c
		fmt.Println("--Hasil Konversi Celcius ke Reamur :", r)

	case "3":
		k := c + 273.15
		fmt.Println("--Hasil Konversi Celcius ke Kelvin :", k)

	default :
	panic("Pilihan tidak ada.")
		
	}
	

	



	

}
