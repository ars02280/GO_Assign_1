package libary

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
  lib := Library{}
  lib.books = make(map[string]Book)
  return &lib
}
func (l *Library) AddBook(b Book) error {
  _, exists := l.books[b.ID]
  if exists {
    return fmt.Errorf("book with ID %s already exists", b.ID)
  }
  l.books[b.ID] = b

  return nil
}

func (l *Library) BorrowBook(id string) error {
  _, exists := l.books[id]
  if !exists {
    return fmt.Errorf("book with id = %s does not exist", id)
  }
  if l.books[id].IsBorrowed {
    return fmt.Errorf("book with id = %s is already borrowed", id)
  }

  book := l.books[id]
  book.IsBorrowed = true
  l.books[id] = book
  return nil

}

func (l *Library) ReturnBook(id string) error {
  _, exists := l.books[id]
  if !exists {
    return fmt.Errorf("book with id = %s does not exist", id)
  }
  if !l.books[id].IsBorrowed {
    return fmt.Errorf("book with id = %s is not borrowed", id)
  }
  book := l.books[id]
  book.IsBorrowed = false
  l.books[id] = book
  return nil
}

func (l *Library) ListAvailableBooks() []Book {
  var availableBooks []Book

  for _, book := range l.books {
    if book.IsBorrowed {
      continue
    }
    availableBooks = append(availableBooks, book)
  }

  return availableBooks
}