package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var TaskNotFound = errors.New("task not found")

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	query := "INSERT INTO scheduler (date, title, comment, repeat) VALUES (:date, :title, :comment, :repeat)"
	res, err := db.Exec(
		query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
	)

	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

func Tasks(limit int, search string) ([]*Task, error) {
	search = strings.TrimSpace(search)
	var where string
	var args []any

	if search != "" {
		if date, err := time.Parse("02.01.2006", search); err == nil {
			where = " WHERE date = ?"
			args = append(args, date.Format("20060102"))
		} else {
			where = " WHERE title LIKE ? OR comment LIKE ?"
			like := "%" + search + "%"
			args = append(args, like, like)
		}
	}

	args = append(args, limit)
	query := "SELECT id, date, title, comment, repeat FROM scheduler" + where + " ORDER BY date LIMIT ?"

	rows, err := db.Query(query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	tasks := make([]*Task, 0)

	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}

		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func GetTask(id string) (*Task, error) {
	var task Task
	err := db.QueryRow(
		"SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?",
		id,
	).Scan(
		&task.ID,
		&task.Date,
		&task.Title,
		&task.Comment,
		&task.Repeat,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("task %q: %w", id, TaskNotFound)
		}

		return nil, err
	}

	return &task, nil
}

func UpdateTask(task *Task) error {
	query := "UPDATE scheduler SET date = :date, title = :title, comment = :comment, repeat = :repeat WHERE id = :id"

	res, err := db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
		sql.Named("id", task.ID),
	)

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("update task %q: %w", task.ID, TaskNotFound)
	}

	return nil
}

func DeleteTask(id string) error {
	res, err := db.Exec("DELETE FROM scheduler WHERE id = ?", id)

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("delete task %q: %w", id, TaskNotFound)
	}

	return nil
}

func UpdateDate(next string, id string) error {
	query := "UPDATE scheduler SET date = :next WHERE id = :id"

	res, err := db.Exec(query,
		sql.Named("next", next),
		sql.Named("id", id),
	)

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("update date task %q: %w", id, TaskNotFound)
	}

	return nil
}
