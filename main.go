package main

import (
	"log"
	"net/http"

	"go-test/internal/handlers"
	"go-test/internal/store"
)

func main() {
	app := &handlers.App{Store: store.New()}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.Home)
	mux.HandleFunc("POST /upload", app.Upload)

	mux.HandleFunc("GET /lobby/{id}/edit", app.EditPage)
	mux.HandleFunc("POST /lobby/{id}/items", app.AddItem)
	mux.HandleFunc("PATCH /lobby/{id}/items/{itemID}", app.UpdateItem)
	mux.HandleFunc("DELETE /lobby/{id}/items/{itemID}", app.DeleteItem)
	mux.HandleFunc("POST /lobby/{id}/items/{itemID}/split", app.SplitItem)
	mux.HandleFunc("POST /lobby/{id}/open", app.OpenLobby)

	mux.HandleFunc("GET /lobby/{id}", app.LobbyPage)
	mux.HandleFunc("POST /lobby/{id}/join", app.Join)
	mux.HandleFunc("POST /lobby/{id}/items/{itemID}/claim", app.Claim)
	mux.HandleFunc("GET /lobby/{id}/items", app.ItemsPartial)
	mux.HandleFunc("GET /lobby/{id}/events", app.Events)
	mux.HandleFunc("GET /lobby/{id}/pay-form", app.PayForm)
	mux.HandleFunc("POST /lobby/{id}/pay", app.Pay)
	mux.HandleFunc("POST /lobby/{id}/unpay", app.UnpayHandler)
	mux.HandleFunc("GET /lobby/{id}/paid-summary", app.PaidSummary)

	handler := handlers.EnsureUser(mux)

	log.Println("Listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe("0.0.0.0:8080", handler))
}
