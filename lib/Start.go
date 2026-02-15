package lib

import (
	"fmt"
	"os"
)


func Start () {
	var c float64
	fmt.Print("\nMasukkan Suhu (c) : ")
	fmt.Scanln(&c)

	ShowMenu()

	var code string
	fmt.Print("\nMasukkan pilihan: ")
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

	fmt.Println()

	Remenu()

	var reCode string
	fmt.Print("\nMasukkan pilihan: ")
	fmt.Scanln(&reCode)



	switch reCode {
	case "1":
		Start()

	case "2":
		fmt.Println("Mengakhiri program...")
		os.Exit(0)
	
	default:
		panic("Pilihan tidak ada.")


	}

}