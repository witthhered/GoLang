package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/witthhered/GoLang/bank"
	"github.com/witthhered/GoLang/company"
	"github.com/witthhered/GoLang/library"
	"github.com/witthhered/GoLang/shapes"
)

func main() {

	//library.Runlib()
	//bank.Runbank()
	//shapes.Runshapes()
	scanner := bufio.NewScanner(os.Stdin)
	runing:=true
	for runing {
		fmt.Println("1. Company 2. Library 3. Bank 4. Shapes 5. exit")
		scanner.Scan()
		chose := scanner.Text()
		switch chose {
		case "1":
			company.Runcompany()
		case "2":
			library.Runlib()
		case "3":
			bank.Runbank()
		case "4":
			shapes.Runshapes()
		case "5":
			runing=false
			break
		}
	}
}
