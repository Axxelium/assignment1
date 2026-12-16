### Structure of modules and interactions between them:
    I separate functions, realizations and logics from main. 
    My first idea was just create logic on `library/library.go` and write CLI menu in `main.go`.
    But after I realized that will be make `main.go` structure more complex and bigger.
    And for a solution I made a facade `library/libmenu.go` where I contains
    all CLI logic

    
