package models

import (
	"crypto/sha1"
	"database/sql"
	"fmt"
	"log"
	"todo/config"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

var Db *sql.DB

const (
	tableNameUser    = "users"
	tableNameTodo    = "todos"
	tableNameSession = "sessions"
)

// init() はパッケージをインポートしただけで実行されてしまうため
// initではなく、mainから呼ぶための関数にする
// 意図しないエラーの書き換えを防ぐためvar err error を削除:
func InitDB() {
	var err error
	Db, err = sql.Open(config.Config.SQLDriver, config.Config.DbName)
	if err != nil {
		log.Fatalln(err)
	}

	// 各テーブル作成。エラーがあればログに出して終了する
	if err := createTables(); err != nil {
		log.Fatalln(err)
	}
}

func createTables() error {
	cmdU := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		uuid STRING NOT NULL UNIQUE,
		name STRING,
		email STRING,
		password STRING,
		created_at DATETIME)`, tableNameUser)
	if _, err := Db.Exec(cmdU); err != nil {
		return fmt.Errorf("failed to create user table: %w", err)
	}

	cmdT := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		content TEXT,
		user_id INTEGER,
		created_at DATETIME)`, tableNameTodo)
	if _, err := Db.Exec(cmdT); err != nil {
		return fmt.Errorf("failed to create todo table: %w", err)
	}

	cmdS := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		uuid STRING NOT NULL UNIQUE,
		email STRING,
		user_id INTEGER,
		created_at DATETIME)`, tableNameSession)
	if _, err := Db.Exec(cmdS); err != nil {
		return fmt.Errorf("failed to create session table: %w", err)
	}
	return nil
}

func CreateUUID() (uuidobj uuid.UUID) {
	uuidobj, _ = uuid.NewUUID()
	return uuidobj
}

func Encrypt(plaintext string) (cryptext string) {
	cryptext = fmt.Sprintf("%x", sha1.Sum([]byte(plaintext)))
	return cryptext
}
