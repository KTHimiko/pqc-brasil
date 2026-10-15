package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Adicione a url")
		os.Exit(1)
	}


	linkTest := os.Args[1]
	
	fmt.Printf("Testando:%s\n", linkTest)




}
