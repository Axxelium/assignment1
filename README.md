# Assignment 1 – Go Basics

A Go module (`github.com/Axxelium/assignment1`) with a top-level console menu in `main.go` and four domain packages: `library`, `shapes`, `company`, and `bank`.

## How to Run

Need Go 1.26+ installed. From the `assignment1` directory, run:

```bash
go run . 
```


## Sample seesions:

### Exercise 1 - Library: 
```
=== Main Menu ===
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 1

--- Library Menu ---
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added

--- Library Menu ---
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: Duplicate Book
Author: Author
Error: book with ID B1 already exists

--- Library Menu ---
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 2
ID: B7
Error: book with ID B7 does not exist

--- Library Menu ---
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 2
ID: B1
Book borrowed

--- Library Menu ---
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 4
No available books.

--- Library Menu ---
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 3
ID: B1
Book returned

--- Library Menu ---
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 4
Available books:
- [B1] The Go Programming Language by Donovan

--- Library Menu ---
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 0
```

### Exercise 2 - Shapes: 
```
=== Main Menu ===
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 2

--- Shapes ---
Rectangle  | area: 12.00 | perimeter: 14.00
Circle     | area:  3.14 | perimeter:  6.28
Square     | area:  4.00 | perimeter:  8.00
Triangle   | area:  6.00 | perimeter: 12.00

```

### Exercise 3 - Company:
```
=== Main Menu ===
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 3

--- Company ---
Expected error: employee with ID 1 already exists

Employee list:
[Full-Time] ID: 1 | Name: Alice | Monthly Salary: 500000.00
[Part-Time] ID: 2 | Name: Bob | Rate: 3000.00 x 80.0 h = 240000.00

```

### Exercise 4 - Bank:
```
=== Main Menu ===
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 4

--- Bank Menu ---
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 0
Error: deposit amount must be greater than 0

--- Bank Menu ---
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 100
Deposited 100.00

--- Bank Menu ---
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 2
Amount: 500
Error: insufficient funds: balance is 100.00

--- Bank Menu ---
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 2
Amount: 40
Withdrew 40.00

--- Bank Menu ---
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 3
Account KZ001 (Arnur) — Balance: 60.00

--- Bank Menu ---
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 4
Transaction history:
1. Deposit: +100.00 (Balance: 100.00)
2. Withdraw: -40.00 (Balance: 60.00)

--- Bank Menu ---
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 0

```
