package domain

type Book struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Year      int    `json:"year"`
	Available bool   `json:"available"`
}

type BookRepository interface {
	GetAll() []Book
}

type CatalogService interface {
	GetAll() []Book
	Filter(books []Book, keep func(Book) bool) []Book
	Paginate(books []Book, page, size int) ([]Book, int, error)
	RemoveByID(books []Book, id int) ([]Book, bool)
	InsertAt(books []Book, i int, b Book) ([]Book, error)
}

func BookIDs(books []Book) []int {
	ids := make([]int, len(books))
	for i, b := range books {
		ids[i] = b.ID
	}
	return ids
}
