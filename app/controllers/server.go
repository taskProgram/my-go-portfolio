package controllers

import (
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"strconv"
	"todo/app/models"
	"todo/config"
)

// generateHTML: 指定されたHTMLテンプレートを組み合わせてクライアントに返す
func generateHTML(writer http.ResponseWriter, data interface{}, filenames ...string) {
	var files []string
	for _, file := range filenames {
		// パスを整形してスライスに追加
		files = append(files, fmt.Sprintf("app/views/templates/%s.html", file))
	}

	// テンプレートのパース
	// ※本来はグローバル変数などでキャッシュするとより高速になります
	templates := template.Must(template.ParseFiles(files...))

	// layoutテンプレートを実行し、内部にdataを流し込む
	err := templates.ExecuteTemplate(writer, "layout", data)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
	}
}

// session: クッキーからセッションを取得し、有効性を確認する共通関数
func session(writer http.ResponseWriter, request *http.Request) (sess models.Session, err error) {
	cookie, err := request.Cookie("_cookie")
	if err == nil {
		// クッキーがあればDBに問い合わせて有効かチェック
		sess = models.Session{UUID: cookie.Value}
		if ok, _ := sess.CheckSession(); !ok {
			err = fmt.Errorf("invalid session")
		}
	}
	return sess, err
}

// URLからIDを抽出するための正規表現（edit, update, delete用）
var validPath = regexp.MustCompile("^/todos/(edit|update|delete)/([0-9]+)$")

// parseURL: URLの末尾にあるIDを取得し、int型に変換して各ハンドラに渡すラッパー関数
func parseURL(fn func(http.ResponseWriter, *http.Request, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// URLパスを正規表現で解析
		q := validPath.FindStringSubmatch(r.URL.Path)
		if q == nil {
			http.NotFound(w, r)
			return
		}
		// ID部分（グループ2）を数値に変換
		qi, err := strconv.Atoi(q[2])
		if err != nil {
			http.NotFound(w, r)
			return
		}
		// 本来の処理（todoEditなど）を実行
		fn(w, r, qi)
	}
}

// StartMainServer: サーバーの起動とルーティングの設定
func StartMainServer() error {
	// 静的ファイル（CSS/JS）の配信設定
	files := http.FileServer(http.Dir(config.Config.Static))
	http.Handle("/static/", http.StripPrefix("/static/", files))

	// --- ルーティング設定 ---

	// 認証・ユーザー関連
	http.HandleFunc("/", top)
	http.HandleFunc("/signup", signup)
	http.HandleFunc("/login", login)
	http.HandleFunc("/authenticate", authenticate)
	http.HandleFunc("/logout", logout)

	// TODO操作関連
	http.HandleFunc("/todos", index)
	http.HandleFunc("/todos/new", todoNew)
	http.HandleFunc("/todos/save", todoSave) // saveはID不要なのでparseURLを通さない

	// IDを伴うTODO操作（parseURLでIDを抽出してから各関数へ）
	http.HandleFunc("/todos/edit/", parseURL(todoEdit))
	http.HandleFunc("/todos/update/", parseURL(todoUpdate))
	http.HandleFunc("/todos/delete/", parseURL(todoDelete))

	// サーバー起動
	fmt.Printf("Server started on port %s...\n", config.Config.Port)
	return http.ListenAndServe(":"+config.Config.Port, nil)
}
