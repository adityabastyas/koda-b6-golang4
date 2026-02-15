package lib

import "fmt"

func Remenu ()  {
		REMENU := []string {
			"Kembali ke Input",
			"Akhiri Program",
		}

		for x := range REMENU{
			fmt.Printf("%d. %s\n", x+1, REMENU[x])
		}
		
	}