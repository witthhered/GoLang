package library

import (
	"bufio"
	"fmt"
	"os"
)

func Runlib() {
	runing := true
	lib := NewLibrary()
	reader := bufio.NewScanner(os.Stdin)
	fmt.Println("Library")
	lib.AddBook(Book{ID: "1", Title: "1", Author: "1"})
	for runing {
		fmt.Println("1. Add 2. Borrow 3. Return 4. List available 0. Back")
		reader.Scan()
		read := reader.Text()
		switch read {
		case "1":
			fmt.Println("Adding book")
			fmt.Print("ID: ")
			reader.Scan()
			ID := reader.Text()
			fmt.Print("Title: ")
			reader.Scan()
			Title := reader.Text()
			fmt.Print("Author: ")
			reader.Scan()
			Author := reader.Text()
			err := lib.AddBook(Book{ID: ID, Title: Title, Author: Author})
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book added")
			}
		case "2":
			fmt.Println("Borrowing book")
			fmt.Print("ID: ")
			reader.Scan()
			err := lib.BorrowBook(reader.Text())
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book borrowed")
			}
		case "3":
			fmt.Println("Returning book")
			fmt.Print("ID: ")
			reader.Scan()
			err := lib.ReturnBook(reader.Text())
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book returned")
			}
		case "4":
			fmt.Println("Listing")
			for _, book := range lib.ListAvailableBooks() {
				fmt.Printf("ID: %s Title: %s Author: %s\n", book.ID, book.Title, book.Author)
			}
		case "0":
			runing = false
		default:
			fmt.Println("wrong")
		}

	}
}
