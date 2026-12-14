package service

import (
	"fmt"

	"github.com/unknow9error/ap-assignment1/src/domain"
)

type Book = domain.Book

type CatalogService struct {
	repo domain.BookRepository
}

func NewCatalogService(repo domain.BookRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) GetAll() []Book {
	return s.repo.GetAll()
}

func (s *CatalogService) Filter(books []Book, keep func(Book) bool) []Book {
	return Filter(books, keep)
}

func (s *CatalogService) Paginate(books []Book, page, size int) ([]Book, int, error) {
	return Paginate(books, page, size)
}

func (s *CatalogService) RemoveByID(books []Book, id int) ([]Book, bool) {
	return RemoveByID(books, id)
}

func (s *CatalogService) InsertAt(books []Book, i int, b Book) ([]Book, error) {
	return InsertAt(books, i, b)
}

func Filter(books []Book, keep func(Book) bool) []Book {
	res := make([]Book, 0)
	for _, b := range books {
		if keep(b) {
			res = append(res, b)
		}
	}
	return res
}

func Paginate(books []Book, page, size int) ([]Book, int, error) {
	if page < 1 || size < 1 {
		return nil, 0, fmt.Errorf("page and size must be positive, got page=%d size=%d", page, size)
	}

	totalPages := 1
	if len(books) > 0 {
		totalPages = (len(books) + size - 1) / size
	}

	if page > totalPages {
		return nil, 0, fmt.Errorf("page %d out of range 1-%d", page, totalPages)
	}

	lo := (page - 1) * size
	hi := min(lo+size, len(books))

	return books[lo:hi:hi], totalPages, nil
}

func RemoveByID(books []Book, id int) ([]Book, bool) {
	idx := -1

	for i, b := range books {
		if b.ID == id {
			idx = i
			break
		}
	}

	if idx == -1 {
		out := make([]Book, len(books))
		copy(out, books)
		return out, false
	}

	out := make([]Book, 0, len(books)-1)
	out = append(out, books[:idx]...)
	out = append(out, books[idx+1:]...)
	return out, true
}

func InsertAt(books []Book, i int, b Book) ([]Book, error) {
	if i < 0 || i > len(books) {
		return nil, fmt.Errorf("index %d out of range 0-%d", i, len(books))
	}

	out := make([]Book, 0, len(books)+1)
	out = append(out, books[:i]...)
	out = append(out, b)
	out = append(out, books[i:]...)
	return out, nil
}
