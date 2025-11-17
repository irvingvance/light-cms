package main

import (
	"html/template"
	"net/http"
)

func (a *app) defineRoutes() *http.ServeMux {

	mux := http.NewServeMux()

	a.templates = make(map[string]*template.Template)

	//Main page
	mux.HandleFunc("/", a.main)
	a.templates["main"] = template.Must(template.ParseFiles(
		"web/templates/user/main.html",
		"web/templates/user/header.html",
		"web/templates/base.html",
	))

	//All articles page
	mux.HandleFunc("/all", a.all)
	a.templates["allPages"] = template.Must(template.ParseFiles(
		"web/templates/user/all.html",
		"web/templates/user/card.html",
		"web/templates/user/header.html",
		"web/templates/base.html",
	))

	//View article page
	mux.HandleFunc("/view", a.view)
	a.templates["view"] = template.Must(template.ParseFiles(
		"web/templates/user/article.html",
		"web/templates/user/header.html",
		"web/templates/base.html",
	))
	//Login page
	mux.HandleFunc("/login", a.login)
	a.templates["login"] = template.Must(template.ParseFiles(
		"web/templates/user/login.html",
		"web/templates/user/header.html",
		"web/templates/base.html",
	))

	mux.HandleFunc("/logout", a.logout)

	//Admin main page
	mux.HandleFunc("/admin", a.admin)
	a.templates["admin"] = template.Must(template.ParseFiles(
		"web/templates/admin/main.html",
		"web/templates/admin/card.html",
		"web/templates/admin/sidebar.html",
		"web/templates/admin/header.html",
		"web/templates/base.html",
	))

	//Admin create arcticle page
	mux.HandleFunc("/admin/create", a.create)
	//Admin edit arcticle page
	mux.HandleFunc("/admin/edit", a.edit)

	a.templates["form"] = template.Must(template.ParseFiles(
		"web/templates/admin/form.html",
		"web/templates/admin/sidebar.html",
		"web/templates/admin/header.html",
		"web/templates/base.html",
	))

	//Admin change password page
	mux.HandleFunc("/admin/changePassword", a.changePassword)
	a.templates["chpass"] = template.Must(template.ParseFiles(
		"web/templates/admin/change_password.html",
		"web/templates/admin/sidebar.html",
		"web/templates/admin/header.html",
		"web/templates/base.html",
	))

	//POST forms
	mux.HandleFunc("/singin", a.singinPost)
	mux.HandleFunc("/admin/post", a.createPost)
	mux.HandleFunc("/admin/edit/post", a.editPost)
	mux.HandleFunc("/admin/delete", a.deletePost)
	mux.HandleFunc("/admin/changePassword/post", a.changePasswordPost)
	mux.HandleFunc("/admin/upload/post", a.uploadPost)

	//File server
	static := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static", static))

	//File server for uploads
	uploads := http.FileServer(http.Dir("web/uploads"))
	mux.Handle("/uploads/", http.StripPrefix("/uploads", uploads))
	return mux
}

func (a *app) loadTemplate(name string) (*template.Template, error) {
	a.mtx.Lock()
	defer a.mtx.Unlock()
	t, ok := a.templates[name]
	if !ok {
		return nil, appErrTemplateNotFound{name: name}
	}
	return t, nil
}
