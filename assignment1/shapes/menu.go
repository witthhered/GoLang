package shapes

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
)

func readFloat(reader *bufio.Scanner, text string) (float64, error) {
	fmt.Print(text)
	reader.Scan()
	value, err := strconv.ParseFloat(reader.Text(), 64)
	if err != nil {
		return 0, errors.New("wrong number")
	}
	if value <= 0 {
		return 0, errors.New("must be positive")
	}
	return value, nil
}

func Runshapes() {
	runing := true
	var shapes []Shape
	reader := bufio.NewScanner(os.Stdin)
	fmt.Println("Shapes")
	for runing {
		fmt.Println("1. Rectangle 2. Circle 3. Square 4. Triangle 5. List 0. Back")
		reader.Scan()
		read := reader.Text()
		switch read {
		case "1":
			fmt.Println("Adding rectangle")
			width, err := readFloat(reader, "Width: ")
			if err != nil {
				fmt.Println(err)
				continue
			}
			height, err := readFloat(reader, "Height: ")
			if err != nil {
				fmt.Println(err)
				continue
			}
			shapes = append(shapes, Rectangle{Width: width, Height: height})
			fmt.Println("Rectangle added")
		case "2":
			fmt.Println("Adding circle")
			radius, err := readFloat(reader, "Radius: ")
			if err != nil {
				fmt.Println(err)
				continue
			}
			shapes = append(shapes, Circle{Radius: radius})
			fmt.Println("Circle added")
		case "3":
			fmt.Println("Adding square")
			side, err := readFloat(reader, "Side: ")
			if err != nil {
				fmt.Println(err)
				continue
			}
			shapes = append(shapes, Square{Side: side})
			fmt.Println("Square added")
		case "4":
			fmt.Println("Adding triangle")
			sideA, err := readFloat(reader, "Side A: ")
			if err != nil {
				fmt.Println(err)
				continue
			}
			sideB, err := readFloat(reader, "Side B: ")
			if err != nil {
				fmt.Println(err)
				continue
			}
			sideC, err := readFloat(reader, "Side C: ")
			if err != nil {
				fmt.Println(err)
				continue
			}
			if sideA+sideB <= sideC || sideA+sideC <= sideB || sideB+sideC <= sideA {
				fmt.Println("triangle does not exist")
				continue
			}
			shapes = append(shapes, Triangle{SideA: sideA, SideB: sideB, SideC: sideC})
			fmt.Println("Triangle added")
		case "5":
			fmt.Println("Listing")
			for _, shape := range shapes {
				var kind string
				switch shape.(type) {
				case Rectangle:
					kind = "Rectangle"
				case Circle:
					kind = "Circle"
				case Square:
					kind = "Square"
				case Triangle:
					kind = "Triangle"
				}
				fmt.Printf("%s Area: %.2f Perimeter: %.2f\n", kind, shape.Area(), shape.Perimeter())
			}
		case "0":
			runing = false
		default:
			fmt.Println("wrong")
		}

	}
}
