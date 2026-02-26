package storage

import (
	"database/sql"
	"log"
	"os"

	_ "modernc.org/sqlite" // драйвер SQLite
)

var DB *sql.DB // глобальный объект БД

// SQL для создания таблицы и индекса
const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL,
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

// InitDB открывает/создает БД и выполняет миграции
func InitDB(dbPath string) error {
	// Проверяем, существует ли файл БД
	_, err := os.Stat(dbPath)
	dbExists := err == nil // если err == nil, файл существует

	// Открываем БД
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}

	// Проверяем соединение
	if err = db.Ping(); err != nil {
		db.Close()
		return err
	}

	// Если файла не было, создаем таблицы
	if !dbExists {
		log.Println("Файл БД не найден, создаю новую БД со схемой...")
		if _, err = db.Exec(schema); err != nil {
			db.Close()
			return err
		}
		log.Println("Схема БД успешно создана")
	}

	DB = db // сохраняем глобально
	return nil
}

// Close закрывает соединение с БД
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
