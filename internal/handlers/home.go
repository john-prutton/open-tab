package handlers

import (
	"io"
	"net/http"

	"go-test/internal/ocr"
	"go-test/internal/store"
	"go-test/views"
)

type App struct {
	Store *store.Store
}

func (a *App) Home(w http.ResponseWriter, r *http.Request) {
	views.Home().Render(r.Context(), w)
}

func (a *App) Upload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "upload too large", http.StatusBadRequest)
		return
	}
	nickname := r.FormValue("nickname")
	if nickname == "" {
		http.Error(w, "nickname required", http.StatusBadRequest)
		return
	}
	file, _, err := r.FormFile("receipt")
	if err != nil {
		http.Error(w, "receipt required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	img, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "read failed", http.StatusInternalServerError)
		return
	}

	userID := UserID(r)
	items, err := ocr.Extract(r.Context(), img)
	if err != nil {
		http.Error(w, "ocr failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	lobby := a.Store.CreateLobby(userID, img, items)
	lobby.SetMember(userID, nickname)

	http.Redirect(w, r, "/lobby/"+lobby.ID+"/edit", http.StatusSeeOther)
}
