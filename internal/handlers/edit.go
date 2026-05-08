package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"go-test/internal/store"
	"go-test/views"
)

func parsePriceCents(s string) (int, bool) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "$"))
	if s == "" {
		return 0, false
	}
	if !strings.Contains(s, ".") {
		n, err := strconv.Atoi(s)
		if err != nil {
			return 0, false
		}
		return n * 100, true
	}
	parts := strings.SplitN(s, ".", 2)
	whole, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, false
	}
	frac := parts[1]
	if len(frac) == 1 {
		frac += "0"
	}
	if len(frac) > 2 {
		frac = frac[:2]
	}
	f, err := strconv.Atoi(frac)
	if err != nil {
		return 0, false
	}
	return whole*100 + f, true
}

func (a *App) requireHost(w http.ResponseWriter, r *http.Request) (*store.Lobby, bool) {
	lobbyID := r.PathValue("id")
	lobby, ok := a.Store.Get(lobbyID)
	if !ok {
		http.NotFound(w, r)
		return nil, false
	}
	if lobby.HostID != UserID(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return nil, false
	}
	return lobby, true
}

func (a *App) EditPage(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.requireHost(w, r)
	if !ok {
		return
	}
	var open bool
	lobby.WithLock(func() { open = lobby.Open })
	views.Edit(lobby.ID, lobby.SnapshotItems(), open).Render(r.Context(), w)
}

func (a *App) AddItem(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.requireHost(w, r)
	if !ok {
		return
	}
	it := lobby.AddItem("New item", 0, 1)
	lobby.Broadcast(store.Event{Kind: "items_updated"})
	views.EditRow(lobby.ID, it).Render(r.Context(), w)
}

func (a *App) UpdateItem(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.requireHost(w, r)
	if !ok {
		return
	}
	itemID := r.PathValue("itemID")
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	name := r.FormValue("name")
	price, _ := parsePriceCents(r.FormValue("price"))
	quantity, _ := strconv.Atoi(r.FormValue("quantity"))
	if quantity < 1 {
		quantity = 1
	}
	if !lobby.UpdateItem(itemID, name, price, quantity) {
		http.NotFound(w, r)
		return
	}
	lobby.Broadcast(store.Event{Kind: "items_updated"})
	for _, it := range lobby.SnapshotItems() {
		if it.ID == itemID {
			views.EditRow(lobby.ID, it).Render(r.Context(), w)
			return
		}
	}
}

func (a *App) SplitItem(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.requireHost(w, r)
	if !ok {
		return
	}
	itemID := r.PathValue("itemID")
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	quantity, _ := strconv.Atoi(r.FormValue("quantity"))
	if !lobby.SplitItem(itemID, quantity) {
		http.NotFound(w, r)
		return
	}
	lobby.Broadcast(store.Event{Kind: "items_updated"})
	for _, it := range lobby.SnapshotItems() {
		if it.ID == itemID {
			views.EditRow(lobby.ID, it).Render(r.Context(), w)
			return
		}
	}
}

func (a *App) DeleteItem(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.requireHost(w, r)
	if !ok {
		return
	}
	itemID := r.PathValue("itemID")
	if !lobby.DeleteItem(itemID) {
		http.NotFound(w, r)
		return
	}
	lobby.Broadcast(store.Event{Kind: "items_updated"})
	w.WriteHeader(http.StatusOK)
}

func (a *App) OpenLobby(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.requireHost(w, r)
	if !ok {
		return
	}
	lobby.WithLock(func() { lobby.Open = true })
	http.Redirect(w, r, "/lobby/"+lobby.ID, http.StatusSeeOther)
}
