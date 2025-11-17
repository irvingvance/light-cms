package auth

import (
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

type token struct {
	expiry time.Time
	CSRF   string
}

type Auth struct {
	tokens map[string]*token
	mtx    *sync.Mutex
}

func NewAuth() *Auth {

	//REMOVE BEFORE PROD!!!
	// return &Auth{
	// 	map[string]*token{
	// 		"f4775549-14ab-4a15-99cd-f89c5c61b585": &token{
	// 			expiry: time.Now().Add(6 * time.Hour),
	// 			CSRF:   "5ed9fc4e-3d95-4e5d-94c6-3b9c3b9fd3a7",
	// 		},
	// 	},
	// 	&sync.Mutex{},
	// }
	return &Auth{make(map[string]*token), &sync.Mutex{}}
}

func (a *Auth) IsAuth(r *http.Request) bool {
	a.mtx.Lock()
	defer a.mtx.Unlock()

	cookie, err := r.Cookie("token")
	if err != nil {
		return false
	}
	token, ok := a.tokens[cookie.Value]
	if !ok {
		return false
	}
	if token.expiry.Before(time.Now()) {
		delete(a.tokens, cookie.Value)
		return false
	}
	//Cookie updating here
	token.expiry = time.Now().Add(6 * time.Hour)
	return true
}

func (a *Auth) CSRFVaild(r *http.Request) bool {
	a.mtx.Lock()
	defer a.mtx.Unlock()
	cookie, err := r.Cookie("token")
	if err != nil {
		return false
	}
	token, ok := a.tokens[cookie.Value]
	if !ok {
		return false
	}
	if r.FormValue("CSRF") != token.CSRF {
		return false
	}
	return true
}

func (a *Auth) cleanOld() {
	a.mtx.Lock()
	defer a.mtx.Unlock()
	for id, v := range a.tokens {
		if v.expiry.Before(time.Now()) {
			delete(a.tokens, id)
		}
	}
}

func (a *Auth) NewToken() (string, string) {
	a.mtx.Lock()
	defer a.mtx.Unlock()
	tk := uuid.NewString()
	csrf := uuid.NewString()
	expires := time.Now().Add(6 * time.Hour)
	a.tokens[tk] = &token{expires, csrf}
	go a.cleanOld()
	return tk, csrf
}

func (a *Auth) DeleteCookie(r *http.Request) {
	a.mtx.Lock()
	defer a.mtx.Unlock()
	token, err := r.Cookie("token")
	if err != nil {
		return
	}
	delete(a.tokens, token.Value)
}
