package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"text/template"

	"ascii-art-web/art"
	"ascii-art-web/web/templates"
)

func HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		err := "the resource at " + r.URL.Path + " that you are trying to access is not found"
		handleNotFound(w, err)
		return
	}
	if r.Method != http.MethodGet {
		handleMethodNotAllowed(w, r)
		return
	}
	loadAsciiArtForm(w)
}

func HandleAsciiArt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		handleMethodNotAllowed(w, r)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxInputSize)

	err := r.ParseForm()
	if err != nil {
		handleBadRequest(w, "Malformed request")
		return
	}
	text := r.FormValue("text")
	if text == "" {
		handleBadRequest(w, "Input text is empty")
		return
	}

	banner := r.FormValue("banner")
	if banner == "" {
		banner = "standard"
	}

	font, err := art.LoadBanner(banner)
	if err != nil {
		log.Println("Failed to load banner", err)
		handleInternalError(w)
		return
	}

	result, err := art.RenderText(text, font)
	if err != nil {
		handleBadRequest(w, err.Error())
		return
	}

	hostname, err := os.Hostname()

	fmt.Printf("The hostname is: %#v\n", hostname)

	if err != nil {
		log.Println(err)
	}

	err = mainPageTemplate.Execute(w, struct {
		Result         string
		SelectedBanner string
		OldInput       string
		Hostname       string
	}{
		Result:         result,
		SelectedBanner: banner,
		OldInput:       text,
		Hostname:       hostname,
	})
	if err != nil {
		log.Println(err)
	}
}
func HandleExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		handleMethodNotAllowed(w, r)
		return
	}

	err := r.ParseForm()
	if err != nil {
		handleBadRequest(w, "Malformed export request")
		return
	}

	asciiArt := r.FormValue("ascii")
	if asciiArt == "" {
		handleBadRequest(w, "No ASCII art to export")
		return
	}

	fileContent := []byte(asciiArt)

	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Content-Disposition", "attachment; filename=ascii-art.txt")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(fileContent)))

	_, err = w.Write(fileContent)
	if err != nil {
		log.Println("Failed to write file to response:", err)
		handleInternalError(w)
	}
}

func HandleError(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	err := errorPageTemplate.Execute(w, struct {
		ErrorCode    int
		ErrorMessage string
	}{
		code, msg,
	})
	if err != nil {
		log.Println(err)
	}
}

func loadAsciiArtForm(w http.ResponseWriter) {
	hostname, err := os.Hostname()
	if err != nil {
		log.Println(err)
	}
	mainPageTemplate.Execute(w, struct {
		OldInput       string
		SelectedBanner string
		Result         string
		Hostname       string
	}{
		"",
		"standard",
		"",
		hostname,
	})
}

func handleMethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	str := "Method %s is not allowed"
	responseText := fmt.Sprintf(str, r.Method)
	HandleError(w, http.StatusMethodNotAllowed, responseText)
}

func handleBadRequest(w http.ResponseWriter, msg string) {
	responseText := "Bad request"
	if msg != "" {
		responseText += ": " + msg
	}
	HandleError(w, http.StatusBadRequest, responseText)
}

func handleNotFound(w http.ResponseWriter, msg string) {
	responseText := "Not found"
	if msg != "" {
		responseText += ": " + msg
	}
	HandleError(w, http.StatusNotFound, responseText)
}

func handleInternalError(w http.ResponseWriter) {
	responseText := "Internal server error"
	HandleError(w, http.StatusInternalServerError, responseText)
}

const (
	indexTemplatePath = "index.html"
	errorTemplatePath = "error.html"
	maxInputSize      = 1024
)

var (
	mainPageTemplate  = template.Must(template.ParseFS(templates.TemplatesFS, indexTemplatePath))
	errorPageTemplate = template.Must(template.ParseFS(templates.TemplatesFS, errorTemplatePath))
)
