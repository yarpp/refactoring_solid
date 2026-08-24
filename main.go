package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

//  Модели данных

type Order struct {
	ID       int
	Customer string
	Products string
	Total    float64
	Status   string
}

//  Интерфейсы

// RepositoryWriter - интерфейс для записи заказов
type RepositoryWriter interface {
	SaveOrder(order Order) error
}

// RepositoryInitializer - интерфейс для инициализации БД
type RepositoryInitializer interface {
	InitSchema() error
}

// Notifier - интерфейс для отправки уведомлений
type Notifier interface {
	Send(customer string, message string) error
}

// Реализации репозиториев

// SQLiteRepository - реализация для SQLite
type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// SaveOrder реализует RepositoryWriter
func (r *SQLiteRepository) SaveOrder(order Order) error {
	_, err := r.db.Exec(
		"INSERT INTO orders (customer, products, total, status) VALUES (?, ?, ?, ?)",
		order.Customer,
		order.Products,
		order.Total,
		order.Status,
	)
	return err
}

// InitSchema реализует RepositoryInitializer
func (r *SQLiteRepository) InitSchema() error {
	_, err := r.db.Exec(`
        CREATE TABLE IF NOT EXISTS orders (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            customer TEXT NOT NULL,
            products TEXT NOT NULL,
            total REAL NOT NULL,
            status TEXT NOT NULL
        )`)
	return err
}

// PostgreSQLRepository - пример расширяемости
type PostgreSQLRepository struct {
	// db *sql.DB
}

func NewPostgreSQLRepository() *PostgreSQLRepository {
	return &PostgreSQLRepository{}
}

func (r *PostgreSQLRepository) SaveOrder(order Order) error {
	// Реализация для PostgreSQL
	fmt.Printf("Сохранение заказа в PostgreSQL: %+v\n", order)
	return nil
}

func (r *PostgreSQLRepository) InitSchema() error {
	// Реализация для PostgreSQL
	fmt.Println("\nИнициализация схемы PostgreSQL")
	return nil
}

// Реализации уведомлений

// EmailSender - отправка уведомлений по email
type EmailSender struct {
	SMTPHost string
	SMTPPort int
}

func NewEmailSender() *EmailSender {
	return &EmailSender{
		SMTPHost: "smtp.example.com",
		SMTPPort: 587,
	}
}

func (n *EmailSender) Send(customer string, message string) error {
	// Реальная логика отправки email
	fmt.Printf("Email уведомление для %s: %s\n", customer, message)
	return nil
}

// SMSSender - отправка уведомлений по SMS
type SMSSender struct {
	APIKey    string
	PhoneFrom string
}

func NewSMSSender() *SMSSender {
	return &SMSSender{
		APIKey:    "your-api-key",
		PhoneFrom: "+1234567890",
	}
}

func (n *SMSSender) Send(customer string, message string) error {
	// Реальная логика отправки SMS
	fmt.Printf("SMS уведомление для %s: %s\n", customer, message)
	return nil
}

// Бизнес-логика

// OrderService - сервис управления заказами
type OrderService struct {
	repository RepositoryWriter
	notifier   Notifier
}

// NewOrderService - конструктор с внедрением зависимостей
func NewOrderService(repo RepositoryWriter, notifier Notifier) *OrderService {
	return &OrderService{
		repository: repo,
		notifier:   notifier,
	}
}

// CreateOrder - создание заказа
func (s *OrderService) CreateOrder(customer string, products []string, total float64) error {
	// Бизнес-логика: подготовка заказа
	order := Order{
		Customer: customer,
		Products: fmt.Sprintf("%v", products),
		Total:    total,
		Status:   "pending",
	}

	// Делегирование сохранения репозиторию
	if err := s.repository.SaveOrder(order); err != nil {
		return fmt.Errorf("ошибка сохранения заказа: %w", err)
	}

	// Делегирование отправки уведомления нотификатору
	message := fmt.Sprintf("Ваш заказ на сумму %.2f создан. Статус: %s", total, order.Status)
	if err := s.notifier.Send(customer, message); err != nil {
		return fmt.Errorf("ошибка отправки уведомления: %w", err)
	}

	return nil
}

// ==================== Основная программа ====================

func main() {
	// Инициализация БД
	db, err := sql.Open("sqlite3", "orders.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Создание репозитория SQLite
	sqliteRepo := NewSQLiteRepository(db)

	// Инициализация схемы
	if err := sqliteRepo.InitSchema(); err != nil {
		log.Fatal(err)
	}

	// Демонстрация работы с разными типами уведомлений
	demonstrateOrderService(sqliteRepo, NewEmailSender(), "Иван", []string{"apple", "banana"}, 10.5)
	demonstrateOrderService(sqliteRepo, NewSMSSender(), "Андрей", []string{"orange", "grape"}, 15.75)

	// Демонстрация работы с другим типом БД (PostgreSQL)
	postgresRepo := NewPostgreSQLRepository()
	if err := postgresRepo.InitSchema(); err != nil {
		log.Fatal(err)
	}
	demonstrateOrderService(postgresRepo, NewEmailSender(), "Мария", []string{"cheese", "wine"}, 25.50)
}

// Вспомогательная функция для демонстрации работы сервиса с разными зависимостями
func demonstrateOrderService(repo RepositoryWriter, notifier Notifier, customer string, products []string, total float64) {
	fmt.Printf("\nДемонстрация заказа для пользователя %s \n", customer)

	service := NewOrderService(repo, notifier)

	if err := service.CreateOrder(customer, products, total); err != nil {
		log.Printf("Ошибка: %v\n", err)
	}
}
