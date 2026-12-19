package library

import (
	"errors"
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
