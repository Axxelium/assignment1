package library

import (
	"bufio"
	"fmt"
	"strings"
)

func readLine(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return ""
	}
	return strings.TrimSpace(scanner.Text())
}

func (l *Library) RunLibraryMenu(scanner *bufio.Scanner) {
	for {
		fmt.Println("\n--- Library Menu ---")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")

		choice := readLine(scanner, "> ")

		switch choice {
		case "1":
			id := readLine(scanner, "ID: ")
			title := readLine(scanner, "Title: ")
			author := readLine(scanner, "Author: ")

			err := l.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added")
			}

		case "2":
			id := readLine(scanner, "ID: ")
			err := l.BorrowBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed")
			}

		case "3":
			id := readLine(scanner, "ID: ")
			err := l.ReturnBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned")
			}
		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
				continue
			}
			fmt.Println("Available books:")
			for _, b := range books {
				fmt.Printf("- [%s] %s by %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return

		default:
			fmt.Println("Invalid option, try again.")
		}
	}
}
