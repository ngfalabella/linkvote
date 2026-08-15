package handlers

import (
	"fmt"
	"log"
	"net/http"
)

func HandlersPoll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		log.Println("Metodo no disponible")

	}
	fmt.Fprintln(w, "Handler de poll")
}

func HandlersPolls(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		log.Println("Metodo no disponible")
	}
	fmt.Fprintln(w, "Handler de polls")
}
