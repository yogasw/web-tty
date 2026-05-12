package main

import (
	"fmt"
	"net/http"

	webtty "github.com/yogaaja22/web-tty"
)

func main() {
	tty := webtty.New(webtty.Config{Prefix: "/tty"})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		theme := r.URL.Query().Get("theme")
		if theme == "" {
			theme = "dark"
		}
		webtty.TerminalPage("/tty", theme).Render(r.Context(), w)
	})
	http.Handle("/tty/", tty.Handler())

	fmt.Println("server listening on :8080")
	http.ListenAndServe(":8080", nil)
}
