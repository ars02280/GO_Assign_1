# DECISIONS.md

### 1. Why does each collection fit its job?

In `library/library.go`, I use a map to store books, where the book ID is the key. This makes it easy to find a book by its ID and check if it already exists. In `bank/bank.go`, transactions are stored in a slice because their order matters and new transactions are added over time. If I swapped these collections, finding books by ID would become less convenient, and keeping transaction history in order would be harder.

### 2. Pointer receiver vs value receiver

The `AddBook()` method in `library/library.go` uses a pointer receiver because it changes the library's map. With a value receiver, the method would work with a copy of the `Library` struct, so changes to the map field itself, such as initializing it, would not update the original library. I checked this by using the library menu to add a book and then listing available books. The added book remained in the library.

### 3. How does ListEmployees print the right details?

In `company/company.go`, the `Company` struct stores employees in a map with values of type `Employee`. Both `FullTimeEmployee` and `PartTimeEmployee` implement the `GetDetails()` method. In `ListEmployees()`, I call `employee.GetDetails()` without checking the concrete type. Go automatically calls the correct method depending on the actual employee stored in the map.

### 4. How would you preserve the order of added books?

Go maps do not guarantee insertion order. I would add a slice of book IDs to the `Library` struct to remember the order in which books were added. In `AddBook()`, I would append the new ID to this slice after successfully adding the book to the map. Then `ListAvailableBooks()` would iterate over the ID slice and get each book from the map. This keeps fast lookup by ID and also preserves insertion order.

### 5. What did your reviewer find?

During development, I found and corrected several problems while testing the program and discussing the code with ChatGPT. For example, I corrected how `AddBook()` was called because it receives a `Book` object and returns an error. I also fixed the package structure and the main entry point after encountering Go compilation errors. I tested the library menu by adding, borrowing, returning, and listing books.