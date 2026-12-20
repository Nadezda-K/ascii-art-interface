package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	
	"web-decoder/codec"
)

// example form https://go.dev/doc/articles/wiki/
// look to https://dev.to/andyjessop/building-a-basic-http-server-in-go-a-step-by-step-tutorial-ma4
// as well
// and web.deb/learn/html/overview for HTML
type Page struct {
	Input string
	Output string
}

func renderTemplate(w http.ResponseWriter, tmpl string, p *Page, status int) {
	t, err := template.ParseFiles(tmpl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	err = t.Execute(w, p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func homeHandler(w http.ResponseWriter, req *http.Request) {
	// w.WriteHeader(http.StatusOK) // go do it automatically
	renderTemplate(w, "html/index.html", &Page{}, http.StatusOK)
}

func aboutHandler(w http.ResponseWriter, req *http.Request) {
	renderTemplate(w, "html/about.html", nil, http.StatusOK)
}

func modeHandler(w http.ResponseWriter, req *http.Request) {
	var output string
	var err error // ?? string?
	
	input := req.FormValue("inputText")
	mode := req.FormValue("mode")
	status := http.StatusAccepted

	switch mode {
	case "decode":
		output, err = codec.Decode(input)
	case "encode":
		output, err = codec.Encode(input)
	default:
		http.Error(w, "Invalid mode", http.StatusBadRequest)
		return
	}

	if err != nil {
		output = err.Error()
		status = http.StatusBadRequest
	}
	
	p := &Page{
		Input: input,
		Output: output,
	}

	renderTemplate(w, "html/decoded.html", p, status)
} 


func main() {
	http.Handle("GET /static/", 
				http.StripPrefix("/static/", http.FileServer(http.Dir("static")),
				))

	http.HandleFunc("GET /{$}", homeHandler)
	http.HandleFunc("GET /about", aboutHandler)
	http.HandleFunc("POST /decoder", modeHandler)

	fmt.Println("Server is running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
