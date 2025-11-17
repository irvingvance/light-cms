package main

import (
	"fmt"
)

// Полный бардак

type appErrBadPassword struct {
	user string
}

func (err appErrBadPassword) Error() string {
	return fmt.Sprintf("bad password for user: %v", err.user)
}

type appErrMissingFormValues struct {
	missing string
}

func (err appErrMissingFormValues) Error() string {
	return fmt.Sprintf("no form value for field: %v", err.missing)
}

type appErrWrongUploadType struct {
	mime string
}

func (err appErrWrongUploadType) Error() string {
	return fmt.Sprintf("wrong MIME file type: %v", err.mime)
}

type appErrBadIntQuery struct {
	query string
}

func (err appErrBadIntQuery) Error() string {
	return fmt.Sprintf("bad integer: %v", err.query)
}

type appErrTemplateNotFound struct {
	name string
}

func (err appErrTemplateNotFound) Error() string {
	return fmt.Sprintf("template not found: %v", err.name)
}

type appErrBadCSRF struct{}

func (err appErrBadCSRF) Error() string {
	return "bad CSRF"
}
