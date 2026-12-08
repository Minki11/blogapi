package repository_test

import (
	"blogapi/internal/repository"
	"context"
	"database/sql"
	"log"
	"os"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	// 1. Запускаем временный контейнер PostgreSQL
	pgContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:16"),
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(5*time.Second)),
	)
	if err != nil {
		log.Fatalf("Не удалось запустить контейнер: %s", err)
	}

	// 2. Получаем строку подключения
	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	// 3. Подключаемся к БД
	testDB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	// 4. Применяем миграции (путь к папке migrations)
	// ВАЖНО: Путь "../../migrations" зависит от того, откуда запускается тест!
	migrator, err := migrate.New("file://../../migrations", connStr) // ← две переменные: migrator и err
	if err != nil {
		log.Fatal(err)
	}

	// Вызываем Up() у migrator, а не у m
	if err := migrator.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal(err)
	}
	// 5. Запускаем тесты
	code := m.Run()

	// 6. Очистка после тестов
	testDB.Close()
	pgContainer.Terminate(ctx)
	os.Exit(code)
}

func TestUserRepo_CreateAndGet(t *testing.T) {
	repo := repository.NewUserRepo(testDB)

	user, err := repo.Create("Integration Test", "integration@test.com")
	if err != nil {
		t.Fatalf("Ошибка создания: %v", err)
	}

	if user.ID == 0 {
		t.Errorf("Ожидали ID > 0, получили 0")
	}

	foundUser, err := repo.GetByID(user.ID)
	if err != nil {
		t.Fatalf("Ошибка поиска: %v", err)
	}

	if foundUser.Name != "Integration Test" {
		t.Errorf("Ожидали имя 'Integration Test', получили '%s'", foundUser.Name)
	}

	_, err = repo.Create("Duplicate", "integration@test.com")
	if err == nil {
		t.Errorf("Ожидали ошибку дубликата, но её не было")
	}
}
