package main

import (
	"fmt"
	"log"
	"net/http"
	"text/template"
)

type FormData struct {
	Text, Banner, Color, Result string
}

func main() {
	fs := http.FileServer(http.Dir("static"))

	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("GET /{$}", homeHandler)
	http.HandleFunc("POST /ascii-art", homeHandler)

	log.Println("Server is running on port :8087")

	err := http.ListenAndServe(":8087", nil)
	if err != nil {
		log.Fatal(err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("running")

	switch r.Method {

	case http.MethodGet:
		w.WriteHeader(http.StatusOK)

		renderTemplate(w, FormData{
			Banner: "standard",
			Color:  "green",
		})
		return

	case http.MethodPost:

		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		text := r.FormValue("ascii")
		banner := r.FormValue("fontstyle")
		color := r.FormValue("color")

		if text == "" || banner == "" {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		result := processor(text, banner)

		data := FormData{
			Text:   text,
			Banner: banner,
			Color:  color,

			Result: result,
		}

		fmt.Println(text, banner, color)

		w.WriteHeader(http.StatusOK)

		renderTemplate(w, data)
		return

	default:
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
}

func renderTemplate(w http.ResponseWriter, data FormData) {
	ts, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Println(err)
		http.Error(w, "Template Not Found", http.StatusNotFound)
		return
	}

	err = ts.Execute(w, data)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
