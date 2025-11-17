package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strconv"

	sqlmodel "github.com/irvingvance/diploma/project/pkg/sql"
)

type allpage struct {
	Content []*sqlmodel.Card
	Pages   []int
}

// For html forms
type form struct {
	Card   *sqlmodel.Card
	Action string
	CSRF   string
}

// Page for users
func (a *app) main(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", fmt.Errorf("not found"))
		http.NotFound(w, r)
		return
	}
	t, err := a.loadTemplate("main")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if err := t.Execute(w, nil); err != nil {
		a.serverError(w, r, err)
	}
}

func (a *app) all(w http.ResponseWriter, r *http.Request) {
	page, err := a.genPage(r.FormValue("page"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", err)
			http.NotFound(w, r)
			return
		}
		a.serverError(w, r, err)
		return
	}

	t, err := a.loadTemplate("allPages")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if err := t.Execute(w, page); err != nil {
		a.serverError(w, r, err)
	}
}

func (a *app) view(w http.ResponseWriter, r *http.Request) {
	id, err := a.getInt(r.FormValue("id"))
	if err != nil {
		a.badReq(w, r, err)
		return
	}

	card, err := a.model.QueryArticle(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", err)
			http.NotFound(w, r)
			return
		}
		a.serverError(w, r, err)
		return
	}
	card.Content = template.HTML(parseToHTML(string(card.Content)))

	t, err := a.loadTemplate("view")
	if err != nil {
		a.serverError(w, r, err)
		return
	}

	if err := t.Execute(w, card); err != nil {
		a.serverError(w, r, err)
	}
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	if a.sessions.IsAuth(r) {
		http.Redirect(w, r, "/admin", http.StatusFound)
		return
	}

	t, err := a.loadTemplate("login")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if err := t.Execute(w, nil); err != nil {
		a.serverError(w, r, err)
	}
}

func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	a.sessions.DeleteCookie(r)
	http.Redirect(w, r, "/login", http.StatusFound)
}

// Administration
func (a *app) admin(w http.ResponseWriter, r *http.Request) {
	if !a.sessions.IsAuth(r) {
		a.unathorized(w, r)
		return
	}

	page, err := a.genPage(r.FormValue("page"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", err)
			http.NotFound(w, r)
			return
		}

		a.serverError(w, r, err)
		return
	}

	t, err := a.loadTemplate("admin")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if err := t.Execute(w, page); err != nil {
		a.serverError(w, r, err)
	}
}

func (a *app) create(w http.ResponseWriter, r *http.Request) {
	if !a.sessions.IsAuth(r) {
		a.unathorized(w, r)
		return
	}
	csrf, err := r.Cookie("CSRF")
	if err != nil {
		a.unathorized(w, r)
		return
	}

	formPage := &form{
		Card:   &sqlmodel.Card{},
		Action: "/admin/post",
		CSRF:   csrf.Value,
	}

	t, err := a.loadTemplate("form")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if err := t.Execute(w, formPage); err != nil {
		a.serverError(w, r, err)
		return
	}
}

func (a *app) edit(w http.ResponseWriter, r *http.Request) {
	if !a.sessions.IsAuth(r) {
		a.unathorized(w, r)
		return
	}

	csrf, err := r.Cookie("CSRF")
	if err != nil {
		a.unathorized(w, r)
		return
	}

	id, err := a.getInt(r.FormValue("id"))
	if err != nil {
		a.badReq(w, r, err)
		return
	}
	card, err := a.model.QueryArticle(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", err)
			http.NotFound(w, r)
			return
		}
		a.serverError(w, r, err)
		return
	}
	formPage := &form{
		Card:   card,
		Action: "/admin/edit/post",
		CSRF:   csrf.Value,
	}
	t, err := a.loadTemplate("form")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if err := t.Execute(w, formPage); err != nil {
		a.serverError(w, r, err)
	}

}

func (a *app) changePassword(w http.ResponseWriter, r *http.Request) {
	if !a.sessions.IsAuth(r) {
		a.unathorized(w, r)
		return
	}

	csrf, err := r.Cookie("CSRF")
	if err != nil {
		a.unathorized(w, r)
		return
	}

	t, err := a.loadTemplate("chpass")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if err := t.Execute(w, csrf.Value); err != nil {
		a.serverError(w, r, err)
	}
}

func (a *app) singinPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", "wrong method")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		http.Error(w, "405", http.StatusMethodNotAllowed)
		return
	}

	err := a.model.ValidUser(r.FormValue("username"), r.FormValue("password"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			a.badReq(w, r, appErrBadPassword{r.FormValue("username")})
			return
		}
		a.serverError(w, r, err)
		return
	}
	tk, csrf := a.sessions.NewToken()
	http.SetCookie(
		w,
		&http.Cookie{
			Name:     "token",
			Value:    tk,
			HttpOnly: true,
		},
	)
	http.SetCookie(
		w,
		&http.Cookie{
			Name:  "CSRF",
			Value: csrf,
			// HttpOnly: true,
		},
	)

	http.Redirect(w, r, "/admin", http.StatusFound)
}

func (a *app) createPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", "wrong method")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		http.Error(w, "405", http.StatusMethodNotAllowed)
		return
	}

	if !a.sessions.IsAuth(r) {
		a.unathorized(w, r)
		return
	}

	if !a.sessions.CSRFVaild(r) {
		a.badReq(w, r, appErrBadCSRF{})
		return
	}

	query, err := a.parseForm(r, true)
	if err != nil {
		switch err.(type) {
		case appErrMissingFormValues:
			a.badReq(w, r, err)
			return
		case appErrWrongUploadType:
			a.badReq(w, r, err)
			return
		default:
			a.serverError(w, r, err)
			return
		}
	}

	query.ID, err = a.model.AppendEntry(query.ImgPath, query.Header, string(query.Content))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/view?id="+strconv.Itoa(query.ID), http.StatusPermanentRedirect)

}

func (a *app) editPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", "wrong method")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		http.Error(w, "405", http.StatusMethodNotAllowed)
		return
	}

	if !a.sessions.IsAuth(r) {
		a.unathorized(w, r)
		return
	}

	if !a.sessions.CSRFVaild(r) {
		a.badReq(w, r, appErrBadCSRF{})
		return
	}

	query, err := a.parseForm(r, false)
	if err != nil {
		switch err.(type) {
		case appErrMissingFormValues:
			a.badReq(w, r, err)
			return
		case appErrWrongUploadType:
			a.badReq(w, r, err)
			return
		default:
			a.serverError(w, r, err)
			return
		}
	}
	if err := a.model.Edit(query.ID, query.ImgPath, query.Header, string(query.Content)); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusPermanentRedirect)

}

func (a *app) deletePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", "wrong method")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		// Моё счастье на три части расчленило торооооооооооооооооооооооооооооо ооооооооооооо  ооооооом аааааааааааа аааааааааааааааааааааааааааа аааааааааааааааааааааааааа
		http.Error(w, "405", http.StatusMethodNotAllowed)
		return
	}

	if !a.sessions.IsAuth(r) {
		a.unathorized(w, r)
		return
	}

	if !a.sessions.CSRFVaild(r) {
		a.badReq(w, r, appErrBadCSRF{})
		return
	}

	id, err := a.getInt(r.FormValue("id"))
	if err != nil {
		a.badReq(w, r, err)
		return
	}
	if err := a.model.DeleteArticle(id); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusPermanentRedirect)
}

func (a *app) changePasswordPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", "wrong method")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		http.Error(w, "405", http.StatusMethodNotAllowed)
		return
	}

	if !a.sessions.IsAuth(r) {
		a.unathorized(w, r)
		return
	}
	if !a.sessions.CSRFVaild(r) {
		a.badReq(w, r, appErrBadCSRF{})
		return
	}
	pass := r.FormValue("new-password")
	if pass == "" {
		a.badReq(w, r, appErrMissingFormValues{"new-password"})
		return
	}
	if err := a.model.ChangePassword(pass); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.sessions.DeleteCookie(r)
	http.Redirect(w, r, "/login", http.StatusFound)
}

func (a *app) uploadPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", "wrong method")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		http.Error(w, "405", http.StatusMethodNotAllowed)
		return
	}

	if !a.sessions.IsAuth(r) {
		a.unathorized(w, r)
		return
	}
	if !a.sessions.CSRFVaild(r) {
		a.badReq(w, r, appErrBadCSRF{})
		return
	}

	path, err := saveFile(a.filemtx, r)
	if err != nil {
		switch err.(type) {
		case appErrMissingFormValues:
			a.badReq(w, r, err)
			return
		case appErrWrongUploadType:
			a.badReq(w, r, err)
			return
		default:
			a.serverError(w, r, err)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	rspn := make(map[string]string, 1)
	rspn["path"] = path
	jsonRespone, err := json.Marshal(rspn)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if _, err := w.Write(jsonRespone); err != nil {
		a.serverError(w, r, err)
		return
	}
}

func (a *app) serverError(w http.ResponseWriter, r *http.Request, err error) {
	a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", err)
	http.Error(w, "500 internal server error", http.StatusInternalServerError)
}

func (a *app) badReq(w http.ResponseWriter, r *http.Request, err error) {
	a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", err)
	escaped := template.HTMLEscapeString(err.Error())
	http.Error(w, "400 "+escaped, http.StatusBadRequest)
}

func (a *app) unathorized(w http.ResponseWriter, r *http.Request) {
	a.logger.Println("IP: ", r.RemoteAddr, "\tURL: ", r.RequestURI, "\tPARAMS: ", r.Header, "\tERROR: ", fmt.Errorf("unauthorized access"))
	http.Redirect(w, r, "/login", http.StatusFound)
}
