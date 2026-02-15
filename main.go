package main

import (
	"fmt"
	"koda-b6-golang4/lib"
)


func main() {

	defer func ()  {
		if r := recover(); r!= nil {
			fmt.Println("Error,", r)
		}
		
	}()
	 
	fmt.Println("\n---KONVERSI SUHU---")

	lib.Start()

}
