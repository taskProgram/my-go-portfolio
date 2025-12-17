package controllers

import (
	"log"
	"net/http"
	"todo/app/models"
)

// --- 画面表示系 (GET) ---

// top: 未ログイン時に表示されるトップページ（ランディングページ）
func top(w http.ResponseWriter, r *http.Request) {
	_, err := session(w, r)
	if err != nil {
		// セッションがなければトップを表示
		generateHTML(w, "HELLO", "layout", "public_navbar", "top")
	} else {
		// すでにログインしていれば一覧画面へ
		http.Redirect(w, r, "/todos", http.StatusFound)
	}
}

// index: ログインユーザーのTODO一覧を表示
func index(w http.ResponseWriter, r *http.Request) {
	sess, err := session(w, r)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	user, err := sess.GetUserBySession()
	if err != nil {
		log.Println(err)
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	// そのユーザーに紐づくTODOのみを取得
	todos, _ := user.GetTodosByUser()
	user.Todos = todos
	generateHTML(w, user, "layout", "private_navbar", "index")
}

// todoNew: TODO新規作成画面を表示
func todoNew(w http.ResponseWriter, r *http.Request) {
	_, err := session(w, r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	generateHTML(w, nil, "layout", "private_navbar", "todo_new")
}

// todoEdit: TODO編集画面を表示（ID指定）
func todoEdit(w http.ResponseWriter, r *http.Request, id int) {
	sess, err := session(w, r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	user, err := sess.GetUserBySession()
	if err != nil {
		log.Println(err)
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	t, err := models.GetTodo(id)
	// 【セキュリティ】他人のTODOをID指定で覗き見られないようにUserIDをチェック
	if err != nil || t.UserID != user.ID {
		log.Println("Access denied or not found")
		http.Redirect(w, r, "/todos", http.StatusFound)
		return
	}
	generateHTML(w, t, "layout", "private_navbar", "todo_edit")
}

// --- データ操作系 (POST) ---

// todoSave: 新規TODOをデータベースに保存
func todoSave(w http.ResponseWriter, r *http.Request) {
	sess, err := session(w, r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	user, err := sess.GetUserBySession()
	if err != nil {
		log.Println(err)
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	content := r.PostFormValue("content")
	if err := user.CreateTodo(content); err != nil {
		log.Println(err)
	}
	http.Redirect(w, r, "/todos", http.StatusFound)
}

// todoUpdate: 既存のTODOの内容を更新
func todoUpdate(w http.ResponseWriter, r *http.Request, id int) {
	sess, err := session(w, r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	user, err := sess.GetUserBySession()
	if err != nil {
		log.Println(err)
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	// 【重要】更新前にそのTODOがログインユーザーのものか再確認
	t, err := models.GetTodo(id)
	if err != nil || t.UserID != user.ID {
		http.Redirect(w, r, "/todos", http.StatusFound)
		return
	}

	if err := r.ParseForm(); err != nil {
		log.Println(err)
	}
	t.Content = r.PostFormValue("content")
	if err := t.UpdateTodo(); err != nil {
		log.Println(err)
	}
	http.Redirect(w, r, "/todos", http.StatusFound)
}

// todoDelete: 指定されたTODOを削除
func todoDelete(w http.ResponseWriter, r *http.Request, id int) {
	sess, err := session(w, r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	user, err := sess.GetUserBySession()
	if err != nil {
		log.Println(err)
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	// 【重要】削除前にそのTODOがログインユーザーのものか再確認
	t, err := models.GetTodo(id)
	if err != nil || t.UserID != user.ID {
		http.Redirect(w, r, "/todos", http.StatusFound)
		return
	}

	if err := t.DeleteTodo(); err != nil {
		log.Println(err)
	}
	http.Redirect(w, r, "/todos", http.StatusFound)
}
