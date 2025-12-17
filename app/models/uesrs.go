package models

import (
	"time"
)

type User struct {
	ID        int
	UUID      string
	Name      string
	Email     string
	PassWord  string
	CreatedAt time.Time
	Todos     []Todo
}

type Session struct {
	ID        int
	UUID      string
	Email     string
	UserID    int
	CreatedAt time.Time
}

func (u *User) CreateUser() error {
	cmd := `insert into users (uuid, name, email, password, created_at) values (?, ?, ?, ?, ?)`
	_, err := Db.Exec(cmd, CreateUUID(), u.Name, u.Email, Encrypt(u.PassWord), time.Now())
	return err
}

func GetUser(id int) (User, error) {
	var user User
	cmd := `select id, uuid, name, email, password, created_at from users where id = ?`
	err := Db.QueryRow(cmd, id).Scan(
		&user.ID, &user.UUID, &user.Name, &user.Email, &user.PassWord, &user.CreatedAt,
	)
	return user, err
}

func (u *User) UpdateUser() error {
	cmd := `update users set name = ?, email = ? where id = ?`
	_, err := Db.Exec(cmd, u.Name, u.Email, u.ID)
	return err
}

func (u *User) DeleteUser() error {
	cmd := `delete from users where id = ?`
	_, err := Db.Exec(cmd, u.ID)
	return err
}

func GetUserByEmail(email string) (User, error) {
	var user User
	cmd := `select id, uuid, name, email, password, created_at from users where email = ?`
	err := Db.QueryRow(cmd, email).Scan(
		&user.ID, &user.UUID, &user.Name, &user.Email, &user.PassWord, &user.CreatedAt,
	)
	return user, err
}

// --- Session 関連 ---

func (u *User) CreateSession() (Session, error) {
	var session Session
	uuid := CreateUUID().String() // 新しいUUIDを生成
	createdAt := time.Now()

	cmd := `insert into sessions (uuid, email, user_id, created_at) values (?, ?, ?, ?)`
	res, err := Db.Exec(cmd, uuid, u.Email, u.ID, createdAt)
	if err != nil {
		return session, err
	}

	// Insertした情報をそのまま構造体にセットして返す（Selectを省く）
	id, _ := res.LastInsertId()
	session = Session{
		ID:        int(id),
		UUID:      uuid,
		Email:     u.Email,
		UserID:    u.ID,
		CreatedAt: createdAt,
	}

	return session, nil
}

func (sess *Session) CheckSession() (bool, error) {
	cmd := `select id, uuid, email, user_id, created_at from sessions where uuid = ?`
	err := Db.QueryRow(cmd, sess.UUID).Scan(
		&sess.ID, &sess.UUID, &sess.Email, &sess.UserID, &sess.CreatedAt,
	)
	if err != nil {
		return false, err // 存在しない、またはエラー
	}
	return true, nil
}

func (sess *Session) DeleteSessionByUUID() error {
	cmd := `delete from sessions where uuid = ?`
	_, err := Db.Exec(cmd, sess.UUID)
	return err
}

func (sess *Session) GetUserBySession() (User, error) {
	var user User
	cmd := `select id, uuid, name, email, created_at FROM users where id = ?`
	err := Db.QueryRow(cmd, sess.UserID).Scan(
		&user.ID, &user.UUID, &user.Name, &user.Email, &user.CreatedAt,
	)
	return user, err
}
