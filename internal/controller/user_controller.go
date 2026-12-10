package controller

import (
	"net/http"
)

type UserController interface {
	Create(w http.ResponseWriter, r *http.Request)
	UpdateCurrent(w http.ResponseWriter, r *http.Request)
	GetCurrent(w http.ResponseWriter, r *http.Request)
	GetAll(w http.ResponseWriter, r *http.Request)
	UpdateById(w http.ResponseWriter, r *http.Request)
	DeleteById(w http.ResponseWriter, r *http.Request)
	BulkCreate(w http.ResponseWriter, r *http.Request)
	GeneratePassword(w http.ResponseWriter, r *http.Request)
}
