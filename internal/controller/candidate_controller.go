package controller

import (
	"net/http"
)

type CandidateController interface {
	Create(w http.ResponseWriter, r *http.Request)
	GetCandidates(w http.ResponseWriter, r *http.Request)
	GetCandidateById(w http.ResponseWriter, r *http.Request)
	UpdateCandidateById(w http.ResponseWriter, r *http.Request)
	DeleteCandidateById(w http.ResponseWriter, r *http.Request)
}
