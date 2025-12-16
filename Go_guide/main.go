package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Item represents a shopping list item
type Item struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Quantity  string `json:"quantity"`
	Completed bool   `json:"completed"`
}

// APIResponse is a standard response format for API endpoints
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

var (
	// items stores all shopping list items in memory
	items []Item

	// nextID tracks the next available ID
	nextID = 1

	// templates holds parsed HTML templates
	templates *template.Template
)

func init() {
	// Parse all templates when the program starts
	var err error
	templates, err = template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal("Error parsing templates:", err)
	}
}

func main() {
	fileServer := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fileServer))

	// Web interface routes (HTML)
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/delete/", deleteHandler)
	http.HandleFunc("/toggle/", toggleHandler)
	http.HandleFunc("/clear", clearHandler)

	// REST API routes (JSON)
	http.HandleFunc("/api/items", apiItemsHandler)          // GET all, POST new, DELETE all
	http.HandleFunc("/api/items/", apiItemHandler)          // GET, PUT, DELETE single item
	http.HandleFunc("/api/items/toggle/", apiToggleHandler) // POST to toggle

	// Print startup message
	log.Println("========================================")
	log.Println("Shopping List Application (Go)")

	// Start the HTTP server
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := struct {
		Items []Item
	}{
		Items: items,
	}

	err := templates.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		log.Println("Error rendering template:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	name := r.FormValue("item_name")
	quantity := r.FormValue("quantity")

	if name == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if quantity == "" {
		quantity = "1"
	}

	item := Item{
		ID:        nextID,
		Name:      name,
		Quantity:  quantity,
		Completed: false,
	}

	items = append(items, item)
	nextID++

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	idStr := r.URL.Path[len("/delete/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	newItems := []Item{}
	for _, item := range items {
		if item.ID != id {
			newItems = append(newItems, item)
		}
	}
	items = newItems

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func toggleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	idStr := r.URL.Path[len("/toggle/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	for i := range items {
		if items[i].ID == id {
			items[i].Completed = !items[i].Completed
			break
		}
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func clearHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	items = []Item{}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ============================================
// REST API HANDLERS (JSON)
// ============================================

func apiItemsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		// GET /api/items - Return all items
		response := APIResponse{
			Success: true,
			Data:    items,
		}
		json.NewEncoder(w).Encode(response)

	case http.MethodPost:
		// POST /api/items - Create new item
		var newItem Item
		err := json.NewDecoder(r.Body).Decode(&newItem)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "Invalid JSON format",
			})
			return
		}

		if newItem.Name == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "Item name is required",
			})
			return
		}

		if newItem.Quantity == "" {
			newItem.Quantity = "1"
		}

		newItem.ID = nextID
		newItem.Completed = false
		items = append(items, newItem)
		nextID++

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(APIResponse{
			Success: true,
			Message: "Item created successfully",
			Data:    newItem,
		})

	case http.MethodDelete:
		// DELETE /api/items - Clear all items
		count := len(items)
		items = []Item{}

		json.NewEncoder(w).Encode(APIResponse{
			Success: true,
			Message: "Cleared " + strconv.Itoa(count) + " items",
		})

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "Method not allowed",
		})
	}
}

func apiItemHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract ID from URL path
	// Path is like: /api/items/5
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/items/"), "/")
	if len(pathParts) == 0 || pathParts[0] == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "Item ID is required",
		})
		return
	}

	id, err := strconv.Atoi(pathParts[0])
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "Invalid item ID",
		})
		return
	}

	switch r.Method {
	case http.MethodGet:
		// GET /api/items/{id} - Get single item
		for _, item := range items {
			if item.ID == id {
				json.NewEncoder(w).Encode(APIResponse{
					Success: true,
					Data:    item,
				})
				return
			}
		}

		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "Item not found",
		})

	case http.MethodPut:
		// PUT /api/items/{id} - Update item
		var updatedItem Item
		err := json.NewDecoder(r.Body).Decode(&updatedItem)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "Invalid JSON format",
			})
			return
		}

		for i := range items {
			if items[i].ID == id {
				// Update fields if provided
				if updatedItem.Name != "" {
					items[i].Name = updatedItem.Name
				}
				if updatedItem.Quantity != "" {
					items[i].Quantity = updatedItem.Quantity
				}
				// Allow explicit completed status update
				items[i].Completed = updatedItem.Completed

				json.NewEncoder(w).Encode(APIResponse{
					Success: true,
					Message: "Item updated successfully",
					Data:    items[i],
				})
				return
			}
		}

		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "Item not found",
		})

	case http.MethodDelete:
		// DELETE /api/items/{id} - Delete item
		newItems := []Item{}
		found := false
		for _, item := range items {
			if item.ID == id {
				found = true
			} else {
				newItems = append(newItems, item)
			}
		}

		if !found {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "Item not found",
			})
			return
		}

		items = newItems
		json.NewEncoder(w).Encode(APIResponse{
			Success: true,
			Message: "Item deleted successfully",
		})

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "Method not allowed",
		})
	}
}

// apiToggleHandler handles /api/items/toggle/{id}
// POST - toggles the completed status
func apiToggleHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "Method not allowed",
		})
		return
	}

	// Extract ID from URL
	idStr := strings.TrimPrefix(r.URL.Path, "/api/items/toggle/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Message: "Invalid item ID",
		})
		return
	}

	for i := range items {
		if items[i].ID == id {
			items[i].Completed = !items[i].Completed
			json.NewEncoder(w).Encode(APIResponse{
				Success: true,
				Message: "Item toggled successfully",
				Data:    items[i],
			})
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(APIResponse{
		Success: false,
		Message: "Item not found",
	})
}
