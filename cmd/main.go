package main

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

type ListItem struct {
	ItemName string
}

type PageDataHomePage struct {
	PageName string
	Items    []ListItem
}

type PageDataAboutPage struct {
	PageName string
	Message  string
}

func main() {
	// Assets
	fs := http.FileServer(http.Dir("internal/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Pages
	http.HandleFunc("/", handlerHomePage)
	http.HandleFunc("/about", handlerAboutPage)

	log.Println("Starting server on :8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}

func handlerHomePage(w http.ResponseWriter, r *http.Request) {
	// GET method only
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// ParseFiles
	path := filepath.Join("internal/templates", "index.html")
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w, "Error parsing template", http.StatusInternalServerError)
		log.Println("Error parsing template:", err)
		return
	}

	// PageData
	items := []ListItem{
		{ItemName: "First Item"},
		{ItemName: "Second Item"},
		{ItemName: "Third Item"},
	}
	pageData := PageDataHomePage{
		PageName: "Demo of GO's html/template",
		Items:    items,
	}

	// Execute
	err = tmpl.Execute(w, pageData)
	if err != nil {
		http.Error(w, "Error executing template", http.StatusInternalServerError)
		log.Println("Error executing template:", err)
		return
	}
}

func handlerAboutPage(w http.ResponseWriter, r *http.Request) {
	// GET method only
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// ParseFiles
	path := filepath.Join("internal/templates", "about.html")
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w, "Error parsing template", http.StatusInternalServerError)
		log.Println("Error parsing template:", err)
		return
	}

	// PageData
	pageData := PageDataAboutPage{
		PageName: "About page",
		Message:  "This is website for demonstratation on how to use Go's html/template package.",
	}

	// Execute
	err = tmpl.Execute(w, pageData)
	if err != nil {
		http.Error(w, "Error executing template", http.StatusInternalServerError)
		log.Println("Error executing template:", err)
		return
	}
}
