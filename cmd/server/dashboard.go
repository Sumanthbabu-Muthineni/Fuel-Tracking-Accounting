package main

import (
	"html/template"
	"net/http"
	"path/filepath"
)

type DashboardHandler struct {
	templates *template.Template
}

func NewDashboardHandler() (*DashboardHandler, error) {
	// Parse all templates
	tmpl, err := template.ParseGlob(filepath.Join("templates", "*.html"))
	if err != nil {
		return nil, err
	}

	return &DashboardHandler{
		templates: tmpl,
	}, nil
}

// ServeIndex serves the main dashboard page
func (h *DashboardHandler) ServeIndex(w http.ResponseWriter, r *http.Request) {
	err := h.templates.ExecuteTemplate(w, "dashboard.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// ServeTransactions serves the transactions page
func (h *DashboardHandler) ServeTransactions(w http.ResponseWriter, r *http.Request) {
	err := h.templates.ExecuteTemplate(w, "transactions.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// ServeSyncLogs serves the sync logs page
func (h *DashboardHandler) ServeSyncLogs(w http.ResponseWriter, r *http.Request) {
	err := h.templates.ExecuteTemplate(w, "sync_logs.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
