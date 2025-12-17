package controllers

import (
	"log"
	"net/http"
	"time"
	"todo/app/models"
)

func signup(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		_, err := session(w, r)
		if err != nil {
			generateHTML(w, nil, "layout", "public_navbar", "signup")
		} else {
			http.Redirect(w, r, "/todos", http.StatusFound)
		}
	} else if r.Method == "POST" {
		if err := r.ParseForm(); err != nil {
			log.Println(err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		user := models.User{
			Name:     r.PostFormValue("name"),
			Email:    r.PostFormValue("email"),
			PassWord: r.PostFormValue("password"),
		}
		if err := user.CreateUser(); err != nil {
			log.Println(err)
			http.Redirect(w, r, "/signup", http.StatusFound)
			return
		}
		http.Redirect(w, r, "/login", http.StatusFound)
	}
}

func login(w http.ResponseWriter, r *http.Request) {
	_, err := session(w, r)
	if err != nil {
		generateHTML(w, nil, "layout", "public_navbar", "login")
	} else {
		http.Redirect(w, r, "/todos", http.StatusFound)
	}
}

func authenticate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	user, err := models.GetUserByEmail(r.PostFormValue("email"))
	if err != nil {
		log.Println(err)
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	// パスワード照合
	if user.PassWord == models.Encrypt(r.PostFormValue("password")) {
		session, err := user.CreateSession()
		if err != nil {
			log.Println(err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		cookie := http.Cookie{
			Name:     "_cookie",
			Value:    session.UUID,
			HttpOnly: true,
			Path:     "/", // 全てのパスで有効にする
		}
		http.SetCookie(w, &cookie)
		http.Redirect(w, r, "/todos", http.StatusFound)
	} else {
		http.Redirect(w, r, "/login", http.StatusFound)
	}
}

func logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("_cookie")
	if err != nil {
		// Cookieがない場合はログイン画面へ
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	// DBからセッションを削除
	session := models.Session{UUID: cookie.Value}
	session.DeleteSessionByUUID()

	// ブラウザのCookieを無効化（削除）
	newCookie := http.Cookie{
		Name:     "_cookie",
		Value:    "",
		HttpOnly: true,
		Expires:  time.Now().Add(-100 * time.Hour), // 過去の時間を設定
		MaxAge:   -1,
		Path:     "/",
	}
	http.SetCookie(w, &newCookie)

	http.Redirect(w, r, "/login", http.StatusFound)
}
