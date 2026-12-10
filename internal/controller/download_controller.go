package controller

import (
	"net/http"
)

type DownloadController interface {
	GetPresignedUrl(w http.ResponseWriter, r *http.Request)
}
