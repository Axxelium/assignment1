package library

import "fmt"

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
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if b.ID == "" {
		return fmt.Errorf("book ID cannot be empty")
	}
	if _, exist := l.books[b.ID]; exist {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exist := l.books[id]
	if !exist {
		return fmt.Errorf("book with ID %s does not exist", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book with ID %s is borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exist := l.books[id]
	if !exist {
		return fmt.Errorf("book with ID %s does not exist", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book with ID %s is not borrowed", id)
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
