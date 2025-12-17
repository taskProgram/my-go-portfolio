package config

import (
	"log"

	inidata "gopkg.in/go-ini/ini.v1"
)

type ConfigList struct {
	Port      string
	SQLDriver string
	DbName    string
	LogFile   string
	Static    string
}

// グローバルに参照される設定オブジェクト
var Config ConfigList

func init() {
	// パッケージ読み込み時に設定だけはロードしておく
	LoadConfig()
}

func LoadConfig() {
	cfg, err := inidata.Load("config.ini")
	if err != nil {
		// 設定ファイルがないとアプリが動かないため、ここはFatallnでOK
		log.Printf("Failed to read config.ini: %v", err)
		return
	}

	Config = ConfigList{
		Port:      cfg.Section("web").Key("port").MustString("8080"),
		SQLDriver: cfg.Section("db").Key("driver").MustString("sqlite3"),
		DbName:    cfg.Section("db").Key("name").MustString("todo.sql"),
		LogFile:   cfg.Section("web").Key("logfile").MustString("todo.log"),
		Static:    cfg.Section("web").Key("static").MustString("app/views"),
	}
}
