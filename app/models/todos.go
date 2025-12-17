package models

import (
	"time"
)

type Todo struct {
	ID        int
	Content   string
	UserID    int
	CreatedAt time.Time
}

func (u *User) CreateTodo(content string) error {
	cmd := `insert into todos (content, user_id, created_at) values (?, ?, ?)`
	_, err := Db.Exec(cmd, content, u.ID, time.Now())
	return err // エラーがあれば返し、なければnilが返る
}

func GetTodo(id int) (Todo, error) {
	cmd := `select id, content, user_id, created_at from todos where id = ?`
	var todo Todo
	err := Db.QueryRow(cmd, id).Scan(
		&todo.ID,
		&todo.Content,
		&todo.UserID,
		&todo.CreatedAt)

	return todo, err
}

func GetTodos() ([]Todo, error) {
	cmd := `select id, content, user_id, created_at from todos`
	rows, err := Db.Query(cmd)
	if err != nil {
		return nil, err
	}
	defer rows.Close() // 必ず関数終了時に閉じる

	var todos []Todo
	for rows.Next() {
		var todo Todo
		if err := rows.Scan(&todo.ID, &todo.Content, &todo.UserID, &todo.CreatedAt); err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}
	return todos, nil
}

func (u *User) GetTodosByUser() ([]Todo, error) {
	cmd := `select id, content, user_id, created_at from todos where user_id = ?`
	rows, err := Db.Query(cmd, u.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var todo Todo
		if err := rows.Scan(&todo.ID, &todo.Content, &todo.UserID, &todo.CreatedAt); err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}
	return todos, nil
}

func (t *Todo) UpdateTodo() error {
	cmd := `update todos set content = ?, user_id = ? where id = ?`
	_, err := Db.Exec(cmd, t.Content, t.UserID, t.ID)
	return err
}

func (t *Todo) DeleteTodo() error {
	cmd := `delete from todos where id = ?`
	_, err := Db.Exec(cmd, t.ID)
	return err
}
