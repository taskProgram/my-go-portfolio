package main

import (
	"fmt"
	"todo/app/controllers"
	"todo/app/models"
	"todo/config"
	"todo/utils"
)

func main() {
	// 1. ログの設定
	// configから読み込んだファイル名を使って、ログの出力先を初期化します
	utils.LoggingSettings(config.Config.LogFile)

	// 2. データベースの初期化
	// base.goで修正したInitDBを呼び出し、テーブル作成まで確実に行います
	models.InitDB()

	// 3. サーバーの起動
	// サーバーを起動し、エラーがあれば表示します
	fmt.Println("Starting server...")
	if err := controllers.StartMainServer(); err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
	}
}
