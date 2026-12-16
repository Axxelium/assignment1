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
			id := readLine(scanner, "ID")
			title := readLine(scanner, "Title")
			author := readLine(scanner, "Author")

			err := l.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added")
			}

		case "2":
		case "3":
		case "4":
		case "0":
			return

		default:
			fmt.Println("Invalid option, try again.")
		}
	}
}
