package main

import "net/http"

// Project describes one project shown on the portfolio.
type Project struct {
	Name        string
	Description string
	URL         string
	Status      string
}

// PageData is the information passed to each page template.
type PageData struct {
	Title    string
	Projects []Project
}

var projects = []Project{
	{
		Name:        "Bible Arena",
		Description: "A multilingual Bible reading and study application in active development, with Scripture reading, study tools, bookmarks, notes, and devotional features.",
		URL:         "https://github.com/ejembiedwin36-oss/bible-arena",
		Status:      "Active development",
	},
	{
		Name:        "Mystery Island",
		Description: "A Python terminal adventure game with five locations, energy management, inventory, item-based challenges, replay support, and automated tests.",
		URL:         "https://github.com/ejembiedwin36-oss/mystery-island",
		Status:      "Built with Python",
	},
	{
		Name:        "CampusFlow Next",
		Description: "Team project. Contributed as Engineer A to validation, data integrity, safe JSON storage, and follow-up note functionality.",
		URL:         "https://github.com/ejembi45/Campusworkflow-next",
		Status:      "Team contribution",
	},
	{
		Name:        "PaddyCredit",
		Description: "Team-built microloan platform. Contributed to repayment and borrower-support functionality, including repayment confirmation and verification work.",
		URL:         "https://github.com/tayande/paddycredit",
		Status:      "Team contribution",
	},
	{
		Name:        "ASCII-Art-web",
		Description: "A Go web application where users enter text, choose shadow, standard, or thinkertoy style, and generate ASCII art.",
		URL:         "https://github.com/ejembiedwin36-oss/ASCII-Art-web",
		Status:      "Built with Go",
	},
	{
		Name:        "Go-Reload",
		Description: "A modular Go text-processing project with number conversion, case transformations, article correction, punctuation spacing, and quote formatting.",
		URL:         "https://github.com/ejembiedwin36-oss/Go-Reload",
		Status:      "Built with Go",
	},
	{
		Name:        "AI Engineering Journey",
		Description: "A learning repository documenting my AI Engineering studies through notes, exercises, small experiments, and practice.",
		URL:         "https://github.com/ejembiedwin36-oss/ai-engineering-journey",
		Status:      "Learning in progress",
	},
}

// Home shows a short introduction and five selected projects.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	renderPage(w, "home.html", PageData{
		Title:    "Home",
		Projects: projects[:5],
	})
}

// About explains my background and current learning focus.
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	renderPage(w, "about.html", PageData{Title: "About"})
}

// Projects lists the projects and team contributions in more detail.
func projectsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	renderPage(w, "projects.html", PageData{
		Title:    "Projects",
		Projects: projects,
	})
}

// Contact shows the existing contact details.
func contactHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	renderPage(w, "contact.html", PageData{Title: "Contact"})
}
