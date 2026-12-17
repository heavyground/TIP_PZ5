package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:wowghamebet1@localhost:5432/todo?sslmode=disable"
	}

	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("openDB error: %v", err)
	}
	defer db.Close()

	repo := NewRepo(db)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	titles := []string{"Сделать ПЗ №5", "Купить кофе", "Проверить отчёты"}
	for _, title := range titles {
		id, err := repo.CreateTask(ctx, title)
		if err != nil {
			log.Fatalf("CreateTask error: %v", err)
		}
		log.Printf("Inserted task id=%d (%s)", id, title)
	}

	// Проверочное задание 3: массовая вставка
	if err := repo.CreateMany(ctx, []string{"Массовая задача 1", "Массовая задача 2"}); err != nil {
		log.Fatalf("CreateMany error: %v", err)
	}
	log.Println("CreateMany: inserted 2 tasks")

	ctxList, cancelList := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelList()

	tasks, err := repo.ListTasks(ctxList)
	if err != nil {
		log.Fatalf("ListTasks error: %v", err)
	}

	fmt.Println("=== Tasks ===")
	for _, t := range tasks {
		fmt.Printf("#%d | %-24s | done=%-5v | %s\n",
			t.ID, t.Title, t.Done, t.CreatedAt.Format(time.RFC3339))
	}

	// Проверочное задание 1
	doneTasks, err := repo.ListDone(ctxList, true)
	if err != nil {
		log.Fatalf("ListDone error: %v", err)
	}
	fmt.Println("=== Done tasks ===")
	for _, t := range doneTasks {
		fmt.Printf("#%d | %s\n", t.ID, t.Title)
	}

	// Проверочное задание 2
	t, err := repo.FindByID(ctxList, 1)
	if err != nil {
		log.Fatalf("FindByID error: %v", err)
	}
	fmt.Printf("FindByID(1): #%d | %s | done=%v\n", t.ID, t.Title, t.Done)
}