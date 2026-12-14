package transport

import (
	"fmt"

	"github.com/unknow9error/ap-assignment1/src/domain"
)

type CLI struct {
	calculator domain.CalculatorService
	catalog    domain.CatalogService
}

func NewCLI(calculator domain.CalculatorService, catalog domain.CatalogService) *CLI {
	return &CLI{
		calculator: calculator,
		catalog:    catalog,
	}
}

func (c *CLI) Run() {
	fmt.Println("=== Task 1 ===")
	c.runCalculatorDemo()

	fmt.Println()

	fmt.Println("=== Task 2 ===")
	c.runCatalogDemo()
}

func (c *CLI) runCalculatorDemo() {
	ops := []domain.Operation{
		{A: 7, Op: "+", B: 5},
		{A: 7, Op: "-", B: 12},
		{A: 7, Op: "*", B: 6},
		{A: 7, Op: "/", B: 2},
		{A: 7, Op: "/", B: 0},
		{A: 7, Op: "%", B: 0},
		{A: 2, Op: "^", B: 10},
		{A: 2, Op: "^", B: -1},
		{A: 7, Op: "?", B: 5},
	}

	for _, tc := range ops {
		res, err := c.calculator.Calc(tc.A, tc.Op, tc.B)
		if err != nil {
			fmt.Printf("%d %s %d -> error: %v\n", tc.A, tc.Op, tc.B, err)
			continue
		}
		fmt.Printf("%d %s %d = %d\n", tc.A, tc.Op, tc.B, res)
	}
	fmt.Println("calculator still running")
}

func (c *CLI) runCatalogDemo() {
	books := c.catalog.GetAll()

	availableSince2020 := c.catalog.Filter(books, func(b domain.Book) bool {
		return b.Available && b.Year >= 2020
	})
	fmt.Printf("available since 2020: %v\n", domain.BookIDs(availableSince2020))

	for p := 1; p <= 4; p++ {
		items, total, err := c.catalog.Paginate(books, p, 3)
		if err != nil {
			fmt.Printf("error: %v\n", err)
			continue
		}
		fmt.Printf("page %d/%d: %v\n", p, total, domain.BookIDs(items))
	}

	if _, _, err := c.catalog.Paginate(books, 1, 0); err != nil {
		fmt.Printf("error: %v\n", err)
	}

	page1, _, err := c.catalog.Paginate(books, 1, 3)
	if err != nil {
		fmt.Printf("error: %v\n", err)
	} else {
		page1 = append(page1, domain.Book{ID: 99, Title: "Extra Book", Year: 2026, Available: true})
		fmt.Printf("after append to page 1, books[3].ID = %d | page: %v\n", books[3].ID, domain.BookIDs(page1))
	}

	without4, removed := c.catalog.RemoveByID(books, 4)
	fmt.Printf("remove 4: %v %v | original: %v\n", domain.BookIDs(without4), removed, domain.BookIDs(books))

	_, found42 := c.catalog.RemoveByID(books, 42)
	fmt.Printf("remove 42 found: %v\n", found42)

	inserted, err := c.catalog.InsertAt(books, 0, domain.Book{ID: 0, Title: "Go Primer", Year: 2020, Available: true})
	if err != nil {
		fmt.Printf("error: %v\n", err)
	} else {
		fmt.Printf("insert at 0: %v\n", domain.BookIDs(inserted))
	}

	if _, err := c.catalog.InsertAt(books, 9, domain.Book{ID: 99, Title: "Invalid Index", Year: 2026, Available: false}); err != nil {
		fmt.Printf("error: %v\n", err)
	}
}
