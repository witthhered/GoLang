package library

import (
	"bufio"
	"fmt"
	"os"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Lib struct {
	books map[string]Book
}

func NewLib() *Lib {
	return &Lib{make(map[string]Book)}
}

func Runlib() {
	runing := true
	lib := NewLib()
	fmt.Println("go")
	reader := bufio.NewScanner(os.Stdin)
	fmt.Println("Library")
	lib.books["1"] = Book{ID: "1", Title: "1", Author: "1"}
	for runing {
		fmt.Println("1. Add 2. Borrow 3. Return 4. List available 0. Back")
		reader.Scan()
		read := reader.Text()
		switch read {
		case "1":
			println("Adding book")
			print("ID: ")
			reader.Scan()
			ID := reader.Text()
			_, ok := lib.books[ID]
			if ok {
				println("ID occupied")
				break
			}
			print("Title: ")
			reader.Scan()
			Title := reader.Text()
			print("Author: ")
			reader.Scan()
			Author := reader.Text()
			lib.books[ID] = Book{ID: ID, Title: Title, Author: Author, IsBorrowed: false}
			print("Book added")
		case "2":
			println("Borrowing book")
			print("ID: ")
			reader.Scan()
			ID := reader.Text()
			book, ok := lib.books[ID]
			if ok {
				if lib.books[ID].IsBorrowed {
					println("Book already borrowed")
				} else {
					book.IsBorrowed = true
					lib.books[ID] = book
					println("Book borrowed")
				}
			} else {
				println("No such ID")
			}
		case "3":
			println("Returning book")
			print("ID: ")
			reader.Scan()
			ID := reader.Text()
			book, ok := lib.books[ID]
			if ok {
				if !lib.books[ID].IsBorrowed {
					println("Book is not borrowed")
				} else {
					book.IsBorrowed = false
					lib.books[ID] = book
					println("Book returned")
				}
			} else {
				print("No such ID")
			}
		case "4":
			println("Listing")
			for ID, book := range lib.books {
				println(ID, book.Title, book.Author, book.IsBorrowed)
			}
		case "0":
			runing = false
			break
		}
	}
}
