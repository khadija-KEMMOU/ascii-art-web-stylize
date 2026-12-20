package handlers

import (
	"asciiweb/helpers"
	"bytes" // for bytes.Buffer, a scratch pad in memory
	"errors"
	"html/template" // fills the HTML placeholders and escapes < > &
	"net/http"      // Go's web package
	"os"
)

// the data we pass to the template: {{.Art}} in the HTML is this field
// (capital A, so the template package can see it)
type PageData struct {
	Art    string
	Text   string
	Banner string
	Error  string
}

// builds the page and sends it with the given status code
// w = where we write the answer to the browser
func render(w http.ResponseWriter, status int, data PageData) {
	// read the HTML file, a missing file is a 404 (the subject says so)
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "404 template not found", http.StatusNotFound)
		return
	}

	// fill the template into the buffer first, not straight to the browser.
	// if it fails halfway, nothing was sent yet and we can still answer 500
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		http.Error(w, "500 internal server error", http.StatusInternalServerError)
		return
	}

	// the order matters: headers, then the status code, then the body
	w.Header().Set("Content-Type", "text/html; charset=utf-8") // it's an HTML page
	w.WriteHeader(status)                                      // 200, 400...
	buf.WriteTo(w)                                             // send the finished page
}

// handles GET /, the main page
// r = the request: everything the browser sent us (method, path, form data)
func Home(w http.ResponseWriter, r *http.Request) {
	// "/" also matches every unknown path (like /hello), so we reject those ourselves
	if r.URL.Path != "/" {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}
	// this page is only for GET (just looking at the page)
	if r.Method != http.MethodGet {
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// all good: send the page with an empty result (200)
	render(w, http.StatusOK, PageData{})
}

// handles POST /ascii-art, reads the form, makes the art, sends the page
func Art(w http.ResponseWriter, r *http.Request) {
	// this endpoint only accepts POST (what the form sends)
	if r.Method != http.MethodPost {
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// the names must match name="text" and name="banner" in the HTML
	text := r.FormValue("text")
	bannerName := r.FormValue("banner")

	art, err := helpers.GenerateArt(text, bannerName)
	if err != nil {
		// the kind of error decides the status code
		switch {
		case errors.Is(err, helpers.ErrBadInput):
			// the user's mistake: show the form again with the message,
			// keep their text and banner, and still answer with status 400
			render(w, http.StatusBadRequest, PageData{Text: text, Banner: bannerName, Error: err.Error()})
		case errors.Is(err, os.ErrNotExist):
			http.Error(w, "404 banner not found", http.StatusNotFound) // missing file
		default:
			http.Error(w, "500 internal server error", http.StatusInternalServerError) // our fault
		}
		return
	}

	// all good: send the page with the art in the result spot (200)
	render(w, http.StatusOK, PageData{Art: art, Text: text, Banner: bannerName})
}

// handles GET /static/style.css, sends the stylesheet file as it is
func Style(w http.ResponseWriter, r *http.Request) {
	// only GET, same rule as the other handlers
	if r.Method != http.MethodGet {
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// ServeFile sets the content type from the .css extention,
	// and answers 404 by itself if the file doesn't exist
	http.ServeFile(w, r, "static/style.css")
}
