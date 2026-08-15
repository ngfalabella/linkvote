package main

import (
	"fmt"
	"log"
	"net/http"
)

func handlerHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintln(w, "LinkVote is running")
}

func main() {

	const port int = 8080
	mux := http.NewServeMux()
	addr := fmt.Sprintf(":%d", port)

	mux.HandleFunc("/health", handlerHealth)
	mux.HandleFunc(())

	log.Println("Servidor corriendo en puerto:", port)
	err := http.ListenAndServe(addr, mux)

	if err != nil {
		log.Println("Ocurrio un error al lanzar el servidor : ", err)
	}
}
