## Checkpoint – week 2 practice, 20.12.2026

Arsenii, SE-2518. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 3, ~ 3, ✗ 0), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Hexagon – 3/3 tests in 1:46.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                 |
| --- | -------------------- | ------ | ------------------------------------------------------------------------------------ |
| 1   | go run, menu, go vet | Passed | all good all working, exept additional messeges in concole                           |
| 2   | Library errors       | Passed | Error: book with id = 1 is already borrowed ; Error: book with id = 9 does not exist |
| 3   | Shapes 3-4-5         | Passed | Triangle: Area = 6.00, Perimeter = 12.00                                             |
| 4   | Bank edge cases      | Passed | Withdrew 1000.00 Deposited 100.00                                                    |

- The clearest name, and why: type Triangle struct { Side1 float64
- The least clear name, and why: dep in deposit. may be confusing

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
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

- [ ] B2 – fogot to fwrite message to concole _(Ping-pong: Zero and minus)_

### Ping-pong cards I answered

| Card                  | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                    | Did what A1 asks |
| --------------------- | ---- | --------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------- |
| Which GetDetails?     | C5   | Interfaces            | ✓      | becauce of different extentions of interface GetDetails(). company\company.go:55:49: employee.MonthlySalary undefined (type Employee has no field or method MonthlySalary)                                         | yes              |
| Remove one star       | B2   | Pointer receivers     | ✓      | it will create copy of bank account so original not changes.and depo still old one                                                                                                                                 | yes              |
| Zero and minus        | B2   | Errors and edge cases | ~      | deposit amount must be positive     for both.my programm works, but no output with such messages                                                                                                                   | no               |
| x = append(x, …)      | B5   | Slices and append     | ✓      | because we must make new list. and append to it. not just old one .                                                                                                                                                | yes              |
| One loop, four shapes | S3   | Interfaces            | ~      | by identifing its type . Square{Side: 25},                                                                                                                                                                         | yes              |
| Who prints the error? | L4   | Errors and edge cases | ~      | if !exists { return fmt.Errorf("book with id = %s does not exist", id) } if l.books[id].IsBorrowed { return fmt.Errorf("book with id = %s is already borrowed", id) } for better usage and ability to catch errors | yes              |

### Bug forecast – on my own

| Bug                    | My forecast                                                                                                    | What I saw                               | Result |
| ---------------------- | -------------------------------------------------------------------------------------------------------------- | ---------------------------------------- | ------ |
| Borrowed but not saved | it will not change the actual book,, but its copy. we will see it when try to borrow it again and it allows it | as i said. it shows up it list available | ✓      |
| Friendly overdraft     | now we can borrow money.100 exstra. will see it in show balance                                                | now i can have -100 on balance           | ✓      |
| Lost side              | now it wont show actual perementr.can see that in output for triangles perimetr                                | changed perementr wrongly                | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                | Result |
| ------------------------------------------------------------------------------ | ---------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | transactionHistory: []string{},          | ✓      |
| The exact error message when you borrow a book that does not exist.            | ("book with id = %s does not exist", id) | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | all exept NewBancAccount                 | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | becausee case Circle or Rectangle do it  | ✓      |
| Key type and value type of the map in Company.                                 | key uint val Employee                    | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

changed the output messae in console

