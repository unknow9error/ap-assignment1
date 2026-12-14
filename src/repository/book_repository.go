package repository

import "github.com/unknow9error/ap-assignment1/src/domain"

type InMemoryBookRepository struct {
	books []domain.Book
}

func NewInMemoryBookRepository(books []domain.Book) *InMemoryBookRepository {
	return &InMemoryBookRepository{books: books}
}

func (r *InMemoryBookRepository) GetAll() []domain.Book {
	return r.books
}
