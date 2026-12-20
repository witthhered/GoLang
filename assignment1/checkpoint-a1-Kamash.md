## Checkpoint – week 2 practice, 16.12.2026

Kamash, SE-2502. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 3, ~ 2, ✗ 1), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Withdrawal limit – 3/3 tests in 1:27.
- Recall: 4 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                 |
| --- | -------------------- | ------ | -------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | saw menu, nothing, go vet doesnt want to talk to me                  |
| 2   | Library errors       | Passed | ID occupied, Wrong ID                                                |
| 3   | Shapes 3-4-5         | Failed | i forgot to make two digits after the number                         |
| 4   | Bank edge cases      | Passed | amount must be greater than 0, not enough money, History Deposit 100 |

- The clearest name, and why: all names are super readable and clear, AddBook was first so i will mention a func that adds book to bookmap
- The least clear name, and why: i think its Runbank/Run cuz it the only name that is not as clear as others

#### Requirements sweep

| ID  | Requirement                                                                       | Result  | Note                         |
| --- | --------------------------------------------------------------------------------- | ------- | ---------------------------- |
| P1  | Four lowercase packages; only main.go has package main                            | OK      | –                            |
| P2  | go run . works and go vet ./... is clean                                          | OK      | –                            |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK      | –                            |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK      | –                            |
| L3  | AddBook refuses a duplicate ID                                                    | OK      | –                            |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK      | –                            |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK      | –                            |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK      | –                            |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK      | –                            |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK      | –                            |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | Problem | no duble digits after number |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | Problem | no duble digits after number |
| C1  | Employee interface with GetDetails() string                                       | OK      | –                            |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK      | –                            |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK      | –                            |
| C4  | AddEmployee refuses a duplicate ID                                                | OK      | –                            |
| C5  | ListEmployees prints the details of every employee                                | OK      | –                            |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK      | –                            |
| B2  | Deposit refuses 0 and negative amounts                                            | OK      | –                            |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK      | –                            |
| B4  | GetBalance() returns the balance                                                  | OK      | –                            |
| B5  | Only successful operations go into the history                                    | OK      | –                            |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK      | –                            |

### Fix before Sunday 23:59

- [ ] L2 – i works just fine. but until the wirhout make thing _(Ping-pong: Forget make)_
- [ ] S2 – Shapes 3-4-5: i forgot to make two digits after the number _(Self-check)_
- [ ] S2 – no duble digits after number _(Self-check)_
- [ ] S3 – no duble digits after number _(Self-check)_

### Ping-pong cards I answered

| Card                    | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                                                                                                                              | Did what A1 asks |
| ----------------------- | ---- | --------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Forget make             | L2   | Maps                  | ✗      | return &Library{} will work without make tam budet ok false, but then it tries nil map, it panics                                                                                                                                                                                                                            | no               |
| Lowercase it            | P1   | Packages and names    | ✓      | did just fine. i dont have any other places where newlib is present                                                                                                                                                                                                                                                          | yes              |
| Which GetDetails?       | C5   | Interfaces            | ✓      | # github.com/witthhered/GoLang/company .\company.go:55:5: e.MonthlySalary undefined (type Employee has no field or method MonthlySalary)                                                                                                                                                                                     | yes              |
| Overdraft               | B3   | Errors and edge cases | ~      | Amount: 100 Deposited 1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back 2 Withdraw Amount: 150 not enough money 1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back 4 History Deposit 100 1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back                                       | yes              |
| Why a map, why a slice? | L2   | Maps                  | ✓      | books has more parameters, its not just a line of text like history is. it has its one name, id, and author. it is indeed possible to make them swapped, with some fix. i think bank will not be able to just print out the map, cuz we need to make a loop and a bookmap cannot store separate books, compare ids and other | yes              |
| go vet                  | P2   | Packages and names    | ~      | i do not think so yea, like it didnt PS C:\wthrd\githubrepos\GoLang\assignment1> go vet ./... main.go:13:14: fmt.Printf format %d has arg "x" of wrong type string okay it just brings up some mistake                                                                                                                       | yes              |

### Bug forecast – on my own

| Bug                    | My forecast                                                                                                                                                  | What I saw                                                                                                             | Result |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------- | ------ |
| Wrong key              | making not unique ids, by checking with title makes it posible to rewrite i think, like overwrite some books, but there wiil be no repetition with titles ig | i dont have EXACT line, but i do same vet is silent, and just like i said go run just overwrites the book with same id | ✓      |
| Borrowed but not saved | yea so, i did make such a mistake earlier, this b.borrowed just doesnt save anything, and doesnt change anything except the lil copy of book you made        | same as i said, vet still silent                                                                                       | ✓      |
| Lost side              | maybe it makes some parameters unused, and vet will rugatsya and most likely it just makes wrong calculation with it                                         | exact same as i said, vet is not here again                                                                            | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                               | Result |
| ------------------------------------------------------------------------------ | --------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | b.Transactions, or acc.Transations      | ✓      |
| The exact error message when you borrow a book that does not exist.            | wrong id                                | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | all methods, deposit, withdraw, history | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | check with switch case                  | ~      |
| Key type and value type of the map in Company.                                 | ID is uint64, values are string and int | ✓      |

### To revise before the Defence Quiz

- Interfaces – Lecture 2: implicit interfaces, the call goes to the stored concrete type.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)
