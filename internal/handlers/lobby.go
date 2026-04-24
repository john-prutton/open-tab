package handlers

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"go-test/internal/store"
	"go-test/views"
)

func (a *App) getLobby(w http.ResponseWriter, r *http.Request) (*store.Lobby, bool) {
	lobby, ok := a.Store.Get(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return nil, false
	}
	return lobby, true
}

func userSubtotal(items []*store.Item, userID string) int {
	total := 0
	for _, it := range items {
		total += it.Claims[userID] * it.Price
	}
	return total
}

func (a *App) LobbyPage(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.getLobby(w, r)
	if !ok {
		return
	}
	userID := UserID(r)
	if lobby.HostID != userID && !lobby.Open {
		http.Error(w, "lobby not open yet", http.StatusForbidden)
		return
	}
	members := lobby.SnapshotMembers()
	if _, joined := members[userID]; !joined {
		views.Join(lobby.ID).Render(r.Context(), w)
		return
	}
	items := lobby.SnapshotItems()
	payments := lobby.SnapshotPayments()
	if _, paid := payments[userID]; paid {
		views.Paid(lobby.ID, userID, items, members, payments).Render(r.Context(), w)
		return
	}
	views.Lobby(lobby.ID, userID, lobby.HostID == userID,
		items, members, payments).Render(r.Context(), w)
}

func (a *App) PaidSummary(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.getLobby(w, r)
	if !ok {
		return
	}
	userID := UserID(r)
	views.PaidSummary(lobby.ID, userID,
		lobby.SnapshotItems(), lobby.SnapshotMembers(), lobby.SnapshotPayments()).Render(r.Context(), w)
}

func (a *App) Join(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.getLobby(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	nickname := r.FormValue("nickname")
	if nickname == "" {
		http.Error(w, "nickname required", http.StatusBadRequest)
		return
	}
	lobby.SetMember(UserID(r), nickname)
	lobby.Broadcast(store.Event{Kind: "items_updated"})
	http.Redirect(w, r, "/lobby/"+lobby.ID, http.StatusSeeOther)
}

func (a *App) Claim(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.getLobby(w, r)
	if !ok {
		return
	}
	userID := UserID(r)
	if _, joined := lobby.SnapshotMembers()[userID]; !joined {
		http.Error(w, "join first", http.StatusForbidden)
		return
	}
	if _, paid := lobby.SnapshotPayments()[userID]; paid {
		http.Error(w, "you've already paid; undo payment to change claims", http.StatusForbidden)
		return
	}
	delta, _ := strconv.Atoi(r.URL.Query().Get("delta"))
	if delta == 0 {
		delta = 1
	}
	itemID := r.PathValue("itemID")
	if changed := lobby.AdjustClaim(itemID, userID, delta); changed {
		lobby.Broadcast(store.Event{Kind: "items_updated"})
	}
	a.renderItems(w, r, lobby, userID)
}

func (a *App) ItemsPartial(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.getLobby(w, r)
	if !ok {
		return
	}
	a.renderItems(w, r, lobby, UserID(r))
}

func (a *App) renderItems(w http.ResponseWriter, r *http.Request, lobby *store.Lobby, userID string) {
	views.ItemsPartial(lobby.ID, userID,
		lobby.SnapshotItems(), lobby.SnapshotMembers(), lobby.SnapshotPayments()).Render(r.Context(), w)
}

func (a *App) PayForm(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.getLobby(w, r)
	if !ok {
		return
	}
	userID := UserID(r)
	if _, joined := lobby.SnapshotMembers()[userID]; !joined {
		http.Error(w, "join first", http.StatusForbidden)
		return
	}
	subtotal := userSubtotal(lobby.SnapshotItems(), userID)
	views.PayForm(lobby.ID, subtotal).Render(r.Context(), w)
}

func (a *App) Pay(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.getLobby(w, r)
	if !ok {
		return
	}
	userID := UserID(r)
	if _, joined := lobby.SnapshotMembers()[userID]; !joined {
		http.Error(w, "join first", http.StatusForbidden)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	subtotal := userSubtotal(lobby.SnapshotItems(), userID)
	totalStr := strings.TrimSpace(r.FormValue("total"))
	pctStr := strings.TrimSpace(r.FormValue("tipPct"))

	var total, tip int
	if totalStr != "" {
		customTotal, ok := parsePriceCents(totalStr)
		if !ok {
			http.Error(w, "bad total", http.StatusBadRequest)
			return
		}
		total = customTotal
		tip = customTotal - subtotal
	} else {
		pct, err := strconv.ParseFloat(pctStr, 64)
		if err != nil && pctStr != "" {
			http.Error(w, "bad tip %", http.StatusBadRequest)
			return
		}
		tip = int(math.Round(float64(subtotal) * pct / 100))
		total = subtotal + tip
	}

	lobby.SetPayment(userID, total, tip)
	lobby.Broadcast(store.Event{Kind: "items_updated"})
	w.Header().Set("HX-Refresh", "true")
}

func (a *App) UnpayHandler(w http.ResponseWriter, r *http.Request) {
	lobby, ok := a.getLobby(w, r)
	if !ok {
		return
	}
	userID := UserID(r)
	if lobby.Unpay(userID) {
		lobby.Broadcast(store.Event{Kind: "items_updated"})
	}
	w.Header().Set("HX-Refresh", "true")
}
