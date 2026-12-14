package constructor

import (
	"github.com/unknow9error/ap-assignment1/src/domain"
	"github.com/unknow9error/ap-assignment1/src/repository"
	"github.com/unknow9error/ap-assignment1/src/service"
	"github.com/unknow9error/ap-assignment1/src/transport"
)

type App struct {
	cli *transport.CLI
}

func NewApp() *App {
	books := []domain.Book{
		{ID: 1, Title: "The Gopher's Handbook", Year: 2026, Available: true},
		{ID: 2, Title: "Concurrency in Practice", Year: 2019, Available: false},
		{ID: 3, Title: "Web Apps with Gin", Year: 2024, Available: true},
		{ID: 4, Title: "Databases for Gophers", Year: 2021, Available: true},
		{ID: 5, Title: "Testing in Go", Year: 2018, Available: true},
		{ID: 6, Title: "Clean Go Code", Year: 2023, Available: false},
		{ID: 7, Title: "Go Patterns", Year: 2025, Available: true},
	}

	bookRepo := repository.NewInMemoryBookRepository(books)
	calcService := service.NewCalculatorService()
	catalogService := service.NewCatalogService(bookRepo)
	cli := transport.NewCLI(calcService, catalogService)

	return &App{cli: cli}
}

func (a *App) Run() {
	a.cli.Run()
}
