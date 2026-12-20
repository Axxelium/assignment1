### Structure of modules and interactions between them:
    I separate functions, realizations and logics from main. 
    My first idea was just create logic on `library/library.go` and write CLI menu in `main.go`.
    But after I realized that will be make `main.go` structure more complex and bigger.
    And for a solution I made a facade `library/libmenu.go` where I contains
    all CLI logic

s
---

# Questions 

## 1. Map in `Library` vs. Slice in `BankAccount`

In `library/library.go`, `Library` stores books in `books map[string]Book` because almost every operation (`AddBook`, `BorrowBook`, and `ReturnBook`) looks up a book by its unique `ID`. A map provides O(1) average-time lookup and makes checking for duplicate or missing IDs straightforward. In `bank/bank.go`, `BankAccount` stores history in `Transactions []string` because transactions are sequential events that must stay in chronological order and can repeat identical amounts. If we swapped them, `Library` would need an O(n) linear scan through a slice on every borrow, return, or duplicate check. Meanwhile, storing bank transactions in a map would lose chronological ordering because Go randomizes map iteration, and we would have to invent artificial unique keys for each operation.

## 2. Method Requiring a Pointer Receiver

In `bank/bank.go`, `func (b *BankAccount) Deposit(amount float64) error` (as well as `Withdraw`) must use a pointer receiver so it modifies the actual `BankAccount` instance created in `main.go`. With a value receiver `(b BankAccount)`, Go passes a copy of the struct into `Deposit`, so updating `b.Balance` and appending to `b.Transactions` only mutates that temporary copy and is discarded as soon as the method returns. I verified this by temporarily removing `*` from `Deposit`, running `go run .`, and depositing `100` in `RunBankMenu` (`bank/bankmenu.go`). Although the menu printed `Deposited 100.00`, selecting option `3. Balance` still showed `0.00` and option `4. Transaction history` printed `No transactions yet.`. Restoring the `*BankAccount` pointer receiver fixed both immediately.

## 3. Polymorphism in `Company.ListEmployees()`

In `company/company.go`, the `Employee` interface declares a single method, `GetDetails() string`, which is satisfied implicitly by both `FullTimeEmployee` and `PartTimeEmployee` without an explicit `implements` keyword. Because both structs implement `Employee`, `Company` can store values of either type in the same `employees map[uint64]Employee` via `AddEmployee`. Inside `ListEmployees()`, the loop iterates over `c.employees` and calls `emp.GetDetails()` on each interface value without any type switch or concrete type check. At runtime, each interface value stores both the concrete type and its data, so Go uses dynamic dispatch to invoke either `FullTimeEmployee.GetDetails()` or `PartTimeEmployee.GetDetails()`.

## 4. Change Request: Preserving Insertion Order in `Library`

Currently, `ListAvailableBooks()` in `library/library.go` iterates over `l.books`, which gives non-deterministic order because Go randomizes map iteration. To list available books in the exact order they were added, I would add a second field `order []string` to the `Library` struct in `library/library.go` to keep book IDs in insertion order, and initialize it in `NewLibrary()`. In `AddBook(b Book) error`, after checking that `b.ID` does not already exist and storing `l.books[b.ID] = b`, I would append the new key with `l.order = append(l.order, b.ID)`. Then in `ListAvailableBooks() []Book`, I would loop over `l.order` instead of `l.books`, look up each entry via `book := l.books[id]`, and append it to `available` only if `!book.IsBorrowed`. This keeps O(1) lookups in `BorrowBook` and `ReturnBook` while guaranteeing deterministic insertion order when listing books.

## 5. Checkpoint / Self-Check

This was a self-check using all five checkpoint criteria from the assignment specification. Running `go run .` and `go vet ./...` confirmed that the top-level menu works cleanly and static analysis reports no issues, and the `3-4-5` triangle in `shapes/shapes.go` (`PrintShapes`) printed `area: 6.00` and `perimeter: 12.00`. During the checks, I caught and fixed three concrete bugs: a typo in the local variable name `avaiable` (renamed to `available`) and missing output loop in `library/libmenu.go` (`case "4"`), reversed and boundary comparison operators (`amount > 0` and `amount < 0` fixed to `amount <= 0`) in `bank/bank.go` (`Deposit` and `Withdraw`), and missing transaction logging for successful bank operations. For naming review, `ListAvailableBooks` in `library/library.go` is the clearest name because it states both the action and filter, whereas `readLine` in `library/libmenu.go` and `bank/bankmenu.go` is duplicated across two packages and slightly generic. After fixing the validation bugs and formatting with `gofmt -w .`, all edge cases (duplicate book IDs, missing book borrow, zero deposit, and overdraft withdrawal) behaved as required.









## Checkpoint – week 2 practice, 17.12.2026

Arnur, SE-2507. Reviewer: Nariman.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: not done.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | - | –    |
| 3   | Shapes 3-4-5         | - | –    |
| 4   | Bank edge cases      | - | –    |

- The clearest name, and why: IsBorrowed in Book struct – clearly shows it is a boolean flag indicating book status
- The least clear name, and why: b in AddBook – single-letter parameter name, could be more descriptive like book

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | -     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | -     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | -     | –    |
| C1  | Employee interface with GetDetails() string                                       | -     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | -     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | -     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | -     | –    |
| C5  | ListEmployees prints the details of every employee                                | -     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | -     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | -     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | -     | –    |
| B4  | GetBalance() returns the balance                                                  | -     | –    |
| B5  | Only successful operations go into the history                                    | -     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | -     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                  | Req. | Topic              | Result | My prediction                                                                       | Did what A1 asks |
| --------------------- | ---- | ------------------ | ------ | ----------------------------------------------------------------------------------- | ---------------- |
| Lowercase it          | P1   | Packages and names | ✓      | –                                                                                   | yes              |
| Same employee twice   | C4   | Maps               | ✓      | returns erroe if employee with that ID exist, key value type - uint64, value type - | yes              |
| One loop, four shapes | S3   | Interfaces         | ✓      | –                                                                                   | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                             | Result |
| ------------------------------------------------------------------------------ | ------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | []string transactions                 | ✓      |
| The exact error message when you borrow a book that does not exist.            | Error: book with ID X9 does not exist | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Withdraw and Deposit                  | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Structs                               | ✓      |
| Key type and value type of the map in Company.                                 | uint64 id and map[uint64]             | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)