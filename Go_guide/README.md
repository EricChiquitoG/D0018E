# Go tutorial for D0018E

This file serves as a brief guide for the setup of a small shopping list web app using Golang. The purpose of this tutorial is to facilitate the understanding and development of the initial prototype of your project.

## Tech Stack

- **Backend**: Go (standard library `net/http`)
- **Frontend**: HTML, Go templates
- **Web Server**: Built-in Go HTTP server

## Project Structure

```
shopping-list-go/
├── main.go                    # Main application with web + API routes
├── go.mod                     # Go module file
├── README.md                  # This file
├── templates/
│   └── index.html             # HTML template
```

## Quick Start

### Prerequisites

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install golang-go
```
**What this does:**
- Installs the Go compiler and tools
- No virtual environments needed - Go manages dependencies differently
- No separate web server needed - Go includes one

**macOS:**
```bash
brew install go
```

**Verify installation:**
```bash
go version
# Should show: go version go1.21.x or higher
```

### Installation

1. **Clone the repository:**
   ```bash
   git clone https://github.com/EricChiquitoG/D0018E.git
   cd Go_guide
   ```

2. **Initialize Go module:**
   ```bash
   go mod init shopping-list
   ```
   **What this does:**
   - Creates a `go.mod` file (like Python's `requirements.txt`)
   - Manages dependencies (though this app has none - uses only standard library!)
   - Defines the module name for imports

3. **Run the application:**
   ```bash
   go run main.go
   ```
   **What this does:**
   - Compiles the code on-the-fly
   - Starts the built-in HTTP server on port 8080
   - **This is already production-ready!** (unlike Flask's dev server)
   - Uses goroutines to handle concurrent requests automatically

4. **Open your browser:**
   Visit `http://localhost:8080`

### Build for Production

```bash
go build -o shopping-list main.go
```

**Run the binary:**
```bash
./shopping-list
```

## Production Deployment (Simple - No Extra Tools!)

### Option 1: Direct Deployment (Recommended for Go)

This is the simplest and most common way to deploy Go applications.

#### Ubuntu/Debian

**1. Clone and build:**
```bash
cd ~
git clone https://github.com/yourusername/shopping-list-go.git
cd shopping-list-go
go mod init shopping-list
go build -o shopping-list main.go
```
**What this does:**
- Compiles your Go code into a single binary
- Binary is ~10-20 MB (includes everything needed)
- No runtime dependencies required

**2. Test it works:**
```bash
./shopping-list
```
**What this does:**
- Runs your application on port 8080
- Handles concurrent connections automatically
- Production-ready immediately!

Visit `http://localhost:8080` to verify.

#### macOS

**1. Clone and build:**
```bash
cd ~
git clone https://github.com/EricChiquitoG/D0018E.git
cd shopping-list-go
go mod init shopping-list
go build -o shopping-list main.go
```

**2. Run directly:**
```bash
./shopping-list
```

## Understanding main.go

Let's break down the Go code structure:

### Package and Imports

```go
package main

import (
    "html/template"  // For rendering HTML templates
    "log"           // For logging errors
    "net/http"      // Built-in HTTP server - production ready!
    "strconv"       // String to integer conversion
    "sync"          // Thread-safe data structures
)
```

**No external dependencies!** Everything is in Go's standard library.

### Data Structures

```go
type Item struct {
    ID        int
    Name      string
    Quantity  string
    Completed bool
}

var (
    items     []Item              // Slice (dynamic array) of items
    nextID    = 1                 // Next available ID
    templates *template.Template  // Parsed HTML templates
)
```

### The HTTP Server

```go
func main() {
    // Serve static files
    fs := http.FileServer(http.Dir("static"))
    http.Handle("/static/", http.StripPrefix("/static/", fs))
    
    // Web routes (HTML)
    http.HandleFunc("/", indexHandler)
    http.HandleFunc("/add", addHandler)
    // ... more routes
    
    // API routes (JSON)
    http.HandleFunc("/api/items", apiItemsHandler)
    http.HandleFunc("/api/items/", apiItemHandler)
    // ... more API routes
    
    // Start production-ready server
    log.Println("Server starting on :8080...")
    if err := http.ListenAndServe(":8080", nil); err != nil {
        log.Fatal(err)
    }
}
```

**Why different routes?:**
- **Two interfaces, same data**: Web UI and REST API share the same `items` slice
- **Modular design**: By having JSON API routes separate from the web logic, you can use different technologies to develop your solution e.g., Go backend and JavaScript frontend.

**What `http.ListenAndServe` does:**
- Binds to port 8080 on all interfaces (0.0.0.0:8080)
- Starts accepting HTTP connections
- **Automatically spawns a goroutine for each request** (concurrent!)
- Production-ready: handles keep-alive, timeouts, etc.
- Never returns unless there's an error

### Handler Functions

```go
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
```

**How it handles concurrency:**
- Each request runs in its own goroutine (lightweight thread)
- Multiple users can use the app simultaneously
- Go's scheduler manages thousands of goroutines efficiently
- For this simple app, we accept the tiny risk of race conditions
- In production with critical data, you'd add mutex locks
