package main

import (
	"fmt"
	"net/http"

	webtty "github.com/yogaaja22/web-tty"
)

func main() {
	tty := webtty.New(webtty.Config{Prefix: "/tty"})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		webtty.TerminalPage("/tty").Render(r.Context(), w)
	})
	http.Handle("/tty/", tty.Handler())

	fmt.Println("server listening on :8080")
	http.ListenAndServe(":8080", nil)
}
