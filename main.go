package main

import (
	"fmt"
	"koda-b6-golang3/search"
)

func main() {

	data := []string{
		"John",
		"Mark",
		"Stark",
		"Wanda",
		"Parker",
		"Johan",
	}

	var inputName string
	fmt.Print("Masukan nama yang ingin dicari: ")
	fmt.Scanln(&inputName)
	fmt.Printf("Nama: %s\n", inputName)

	result := search.SearchName(data, inputName)

	if len(result) == 0 {
		fmt.Println("Nama tidak ada")
	} else {
		fmt.Println("Hasil pencarian:")
		for _, name := range result {
			fmt.Println(name)
		}
	}

}
