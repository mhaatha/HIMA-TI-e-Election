package controller

import (
	"net/http"
)

type UploadController interface {
	GetPresignedUrl(w http.ResponseWriter, r *http.Request)
}
