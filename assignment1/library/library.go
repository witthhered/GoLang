package library

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{make(map[string]Book)}
}
func (l *Library) AddBook(b Book) error {
	_, ok := l.books[b.ID]
	if ok {
		return errors.New("ID occupied")
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, ok := l.books[id]
	if !ok {
		return errors.New("Wrong ID")
	}
	if book.IsBorrowed {
		return errors.New("Book not here")
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, ok := l.books[id]
	if !ok {
		return errors.New("Wrong ID")
	}
	if !book.IsBorrowed {
		return errors.New("Book is in library")
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}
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
