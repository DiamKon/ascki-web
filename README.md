# 🎨 ASCII Art Web stylize Project


# Project Overview
An interactive web application built with Go that transforms plain text into stylized ASCII Art. Users can choose between multiple banner styles (Standard, Shadow, Thinkertoy) and customize the visual output with a real-time color picker.
## ✨ Key Features
- Dynamic Generation: Real-time text-to-ASCII conversion powered by a Go backend.
- Visual Customization: Integrated color picker to change the art's appearance before or after generation.
- Modern UI/UX: Smooth "Welcome Screen" animations, glassmorphism effects, and responsive design.
- Robust Error Handling: Custom pages for 400 (Bad Request), 404 (Not Found), 405 (Method Not Allowed), and 500 (Internal Server Error).
- Unit Tested: Comprehensive test suite ensuring logic reliability and template safety.
## 🛠️ Getting Started
- Prerequisites
**Go (1.20+ recommended)**

## Installation & Execution

- Clone the repository

```
git clone https://github.com
cd stylize
```
## Run the server:

```
go run main.go
```
## Access the app:
- Open your browser and navigate to http://localhost:8080


## 🧪 Testing

- The project includes a dedicated utils package with unit tests for the core logic and HTTP handlers.
```
 Run all tests with detailed output
go test -v ./utils/...

Check code coverage
go test -cover ./utils/...
```

## 📂 Project Structure
```
.
├── banners/          # ASCII character templates (.txt)
├── static/           # CSS styles, JS scripts, and assets
├── templates/        # HTML Go templates
├── utils/            # Core logic, HTTP Handlers, and Unit Tests
├── main.go           # Server entry point & routing
└── README.md         # Documentation
```

## Authors

**Tassos Alexandros**, **repo : https://platform.zone01.gr/git/atassos/stylize.git**