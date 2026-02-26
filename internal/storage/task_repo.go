package storage

import (
	"TODO-list/internal/storage/models"
	"database/sql"
	"fmt"
	"strconv"
)

// DeleteTask удаляет задачу по ID
func DeleteTask(id string) error {
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("некорректный ID задачи: %w", err)
	}

	query := `DELETE FROM scheduler WHERE id = ?`

	result, err := DB.Exec(query, taskID)
	if err != nil {
		return fmt.Errorf("ошибка удаления задачи: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения количества удаленных строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("задача с ID %s не найдена", id)
	}

	return nil
}

// UpdateTaskDate обновляет только дату задачи (для done-обработчика)
func UpdateTaskDate(id string, newDate string) error {
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("некорректный ID задачи: %w", err)
	}

	query := `UPDATE scheduler SET date = ? WHERE id = ?`

	result, err := DB.Exec(query, newDate, taskID)
	if err != nil {
		return fmt.Errorf("ошибка обновления даты задачи: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения количества обновленных строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("задача с ID %s не найдена", id)
	}

	return nil
}

// UpdateTask обновляет существующую задачу
func UpdateTask(task *models.Task) error {
	// Конвертируем ID из строки в число
	id, err := strconv.ParseInt(task.ID, 10, 64)
	if err != nil {
		return fmt.Errorf("некорректный ID задачи: %w", err)
	}

	query := `
		UPDATE scheduler 
		SET date = ?, title = ?, comment = ?, repeat = ?
		WHERE id = ?
	`

	result, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, id)
	if err != nil {
		return fmt.Errorf("ошибка обновления задачи: %w", err)
	}

	// Проверяем, была ли обновлена запись
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения количества обновленных строк: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("задача с ID %s не найдена", task.ID)
	}

	return nil
}

// GetTasks возвращает список задач, отсортированных по дате (от ближайших)
func GetTasks(limit int) ([]*models.Task, error) {
	query := `
		SELECT id, date, title, comment, repeat 
		FROM scheduler 
		ORDER BY date ASC 
		LIMIT ?
	`

	rows, err := DB.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения задач: %w", err)
	}
	defer rows.Close()

	var tasks []*models.Task

	for rows.Next() {
		var task models.Task
		var id int64

		err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования задачи: %w", err)
		}

		task.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, &task)
	}

	// Проверяем ошибки после завершения итерации
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при итерации по задачам: %w", err)
	}

	// Возвращаем пустой слайс, а не nil, чтобы JSON был [], а не null
	if tasks == nil {
		tasks = make([]*models.Task, 0)
	}

	return tasks, nil
}

// AddTask добавляет новую задачу в БД
func AddTask(task *models.Task) (int64, error) {
	query := `
		INSERT INTO scheduler (date, title, comment, repeat)
		VALUES (?, ?, ?, ?)
	`

	result, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("ошибка добавления задачи: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ошибка получения ID: %w", err)
	}

	return id, nil
}

// GetTask возвращает задачу по ID
func GetTask(id string) (*models.Task, error) {
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("некорректный ID: %w", err)
	}

	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`

	var task models.Task
	var dbID int64

	err = DB.QueryRow(query, taskID).Scan(&dbID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("задача с ID %d не найдена", taskID)
		}
		return nil, fmt.Errorf("ошибка получения задачи: %w", err)
	}

	task.ID = strconv.FormatInt(dbID, 10) // конвертируем int64 в строку для JSON
	return &task, nil
}
