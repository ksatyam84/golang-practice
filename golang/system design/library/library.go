// You can edit this code!
// Click here and start typing.
package main

import (
	"fmt"
	"time"
)

type Book struct {
	id        string
	name      string
	author    string
	count     int
	available int
}

type User struct {
	id    string
	name  string
	email string
}

type InfoBook struct {
	BookId     string
	UserId     string
	created    *time.Time
	modified   *time.Time
	deleted    *time.Time
	returndate *time.Time
}

type LibraryManager struct {
	Bookmap     map[string]Book
	UserMap     map[string]User
	InfobookMap map[string]map[string]InfoBook
}

func Initialize() *LibraryManager {
	lb := &LibraryManager{
		Bookmap:     make(map[string]Book),
		UserMap:     make(map[string]User),
		InfobookMap: make(map[string]map[string]InfoBook),
	}
	return lb
}

func (lb *LibraryManager) AddBook(book *Book) {
	if book != nil {
		lb.Bookmap[book.id] = *book
	}

}

func (lb *LibraryManager) SearchBook(id string) bool {
	_, ok := lb.Bookmap[id]
	if ok {
		return true
	}
	return false
}

func (lb *LibraryManager) RegisterUser(user *User) {
	lb.UserMap[user.id] = *user
}
func (lb *LibraryManager) GetBook(bookid string, userid string, day int) error {
	book := lb.Bookmap[bookid]
	if book.available == 0 {
		return fmt.Errorf("book not present")
	}
	book.available--
	lb.Bookmap[bookid] = book

	t := time.Now()
	rt := t.AddDate(0, 0, day)

	infoBook := &InfoBook{
		BookId:     bookid,
		UserId:     userid,
		created:    &t,
		modified:   &t,
		deleted:    nil,
		returndate: &rt,
	}
	if lb.InfobookMap[infoBook.UserId] == nil {
		lb.InfobookMap[infoBook.UserId] = make(map[string]InfoBook)
	}
	lb.InfobookMap[infoBook.UserId][bookid] = *infoBook
	return nil
}

func (lb *LibraryManager) ReturnBook(bookid string, userid string) error {
	book := lb.Bookmap[bookid]
	book.available++
	lb.Bookmap[bookid] = book

	delete(lb.InfobookMap[userid], bookid)
	return nil

}

func main() {
	lb := Initialize()
	book1 := &Book{
		id:        "1",
		name:      "abc",
		author:    "abc",
		count:     3,
		available: 3,
	}
	book2 := &Book{
		id:        "2",
		name:      "abc1",
		author:    "abc1",
		count:     3,
		available: 3,
	}
	lb.AddBook(book1)
	lb.AddBook(book2)

	user1 := &User{
		id:    "1",
		name:  "satyam",
		email: "123@gmail.com",
	}
	user2 := &User{
		id:    "2",
		name:  "rashi",
		email: "rashi@gmail.com",
	}
	lb.RegisterUser(user1)
	lb.RegisterUser(user2)

	if !lb.SearchBook("1") {
		fmt.Println("Book not avaliable")
	} else {
		fmt.Println("book available")
	}

	err := lb.GetBook("1", "1", 2)
	if err != nil {
		fmt.Printf("not available%v", fmt.Sprint(err))
	}

	err = lb.GetBook("2", "1", 2)
	if err != nil {
		fmt.Printf("not available%v", fmt.Sprint(err))
	}

	err = lb.ReturnBook("1", "1")
	if err != nil {
		fmt.Printf("not available%v", fmt.Sprint(err))
	}

}
