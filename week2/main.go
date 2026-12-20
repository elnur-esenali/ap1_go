package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

type Counter struct{ n int }

func (c Counter) IncValue()    { c.n++ }
func (c *Counter) IncPointer() { c.n++ }

type Shelf struct{ titles []string }

func (s Shelf) AddValue(t string)    { s.titles = append(s.titles, t) }
func (s *Shelf) AddPointer(t string) { s.titles = append(s.titles, t) }
func (s *Shelf) Add(t string)        { s.titles = append(s.titles, t) }

type Describer interface {
	Describe() string
}

type Magazine struct {
	Name  string
	Issue int
}

func (m Magazine) Describe() string {
	return fmt.Sprintf("%s, issue %d", m.Name, m.Issue)
}

func printAll(items []Describer) {
	for _, it := range items {
		fmt.Println("-", it.Describe())
	}
}

func examples() {
	type bookFields catalog.Book
	b1 := catalog.Book{ID: 1, Title: "Sary Qazaq", Author: "Mukhtar Magauin", Year: 1991}
	b2 := catalog.Book{ID: 2, Title: "Atomic Habits"}
	var b3 catalog.Book
	b3.ID = 3
	b3.Title = "Mahabbat qyzyq mol jyldar"
	b4 := catalog.Book(bookFields{4, "Volakolamskoe Shosse", "Alesandr Bek", 1944})

	fmt.Printf("%+v\n", bookFields(b1))
	fmt.Printf("%+v\n", bookFields(b2))
	fmt.Printf("%+v\n", b3.Author)
	fmt.Printf("%+v\n", b4.Title)

	b5 := b1
	b5.Title = "Copy"

	fmt.Println(b1.Title, "|", b5.Title)

	p := &b1
	p.Year = 2021
	fmt.Println(b1.Year)

	var s []int
	for i := 1; i <= 5; i++ {
		s = append(s, i*10)
		fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
	}

	nums := []int{10, 20, 30, 40, 50}
	part := nums[1:3]
	part[0] = 99
	fmt.Println(nums)

	a := make([]int, 2, 4)
	b := append(a, 7)
	b[0] = 9
	fmt.Println(a, b)
	c := append(b, 8, 9)
	c[0] = 1
	fmt.Println(b, c)

	cp := make([]int, len(nums))
	copy(cp, nums)

	stock := map[string]int{"go": 3, "python": 0}
	byID := make(map[int]catalog.Book)
	byID[1] = b1
	book := byID[1]
	fmt.Println(book)
	delete(byID, 1)
	fmt.Println(len(byID))

	v, ok := stock["python"]
	fmt.Println(v, ok)
	v, ok = stock["rust"]
	fmt.Println(v, ok)

	if _, ok := byID[42]; !ok {
		fmt.Println("no book with ID 42")
	}

	counts := map[string]int{}
	for _, w := range []string{"go", "is", "go", "fun", "go"} {
		counts[w]++
	}
	fmt.Println(counts["go"], counts["rust"])

	fmt.Println(b1.Age(2026))

	counter := Counter{}
	counter.IncValue()
	fmt.Println(counter.n)
	counter.IncPointer()
	fmt.Println(counter.n)

	shelf := Shelf{}
	shelf.AddValue("Go")
	fmt.Println(len(shelf.titles))
	shelf.AddPointer("Go")
	fmt.Println(len(shelf.titles))

	var d Describer = catalog.Book{Title: "Learning Go", Year: 2024}
	fmt.Println(d.Describe())
	printAll([]Describer{
		catalog.Book{Title: "Let's Go", Year: 2022},
		Magazine{Name: "Go Weekly", Issue: 43},
	})
}

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{ID: id, Title: "Test Book", Author: "Nobody", Year: 2000}, nil
}

type Member struct {
	ID          int
	Name, Email string
}

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	result := make(map[string][]catalog.Book)
	for _, b := range books {
		result[b.Author] = append(result[b.Author], b)
	}
	return result
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

type SliceCatalog struct{ books []catalog.Book }

func (c SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, b := range c.books {
		if b.ID == id {
			return b, nil
		}
	}
	return catalog.Book{}, catalog.ErrNotFound
}

func exercises() {
	m1 := Member{ID: 1, Name: "Aigerim", Email: "aigerim@example.com"}
	var m2 Member
	m2.ID = 2
	m2.Name = "Daniyar"
	m2.Email = "daniyar@example.com"
	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)

	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]
		if !ok {
			fmt.Println(name, "no such student")
		} else if score == 0 {
			fmt.Println(name, "score 0 (present)")
		} else {
			fmt.Println(name, "score", score)
		}
	}

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2022},
	}
	byYear := make(map[int]int)
	for _, b := range books {
		byYear[b.Year]++
	}
	fmt.Println(byYear[2022])

	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))

	for _, b := range byAuthor(books)["Alex Edwards"] {
		fmt.Println(b.Title)
	}

	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)

	show(emptyFinder{}, 42)

	c := catalog.New()
	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}

	if err := c.Rename(1, "Go Programming"); err != nil {
		fmt.Println("error:", err)
	}
	show(c, 1)

	for _, b := range c.Search("GO") {
		fmt.Println(b)
	}

	if err := c.Remove(2); err != nil {
		fmt.Println("error:", err)
	}
	show(c, 3)

	show(SliceCatalog{books: books}, 3)
}

func main() {
	examples()

	c := catalog.New()
	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate Book", Author: "Someone", Year: 2020},
	}
	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("books in catalog:", c.Len())
	for i, b := range c.All() {
		fmt.Println(i+1, b)
	}

	show(c, 2)
	show(c, 42)

	_, err := c.FindByID(42)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))
	show(fakeFinder{}, 7)

	exercises()
}
