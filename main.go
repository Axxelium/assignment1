package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Axxelium/assignment1/bank"
	"github.com/Axxelium/assignment1/company"
	"github.com/Axxelium/assignment1/library"
	"github.com/Axxelium/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	account := &bank.BankAccount{
		AccountNumber: "KZ001",
		HolderName:    "Arnur",
	}

	for {
		fmt.Println("\n=== Main Menu ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			lib.RunLibraryMenu(scanner)
		case "2":
			shapes.PrintShapes()
		case "3":
			company.RunDemo()
		case "4":
			account.RunBankMenu(scanner)

		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option, try again.")
		}
	}
}
