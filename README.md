# ASCII Art Generator

A simple and efficient Go application that converts plain text into stylized ASCII art using a custom font template (`standard.txt`).

## Features

* **Custom Text Rendering** — Converts English letters, numbers, and symbols into large 8-line ASCII representations.
* **Multi-line Support** — Correctly handles escaped newline characters (`\n`) inside input strings.
* **Modular Architecture** — Clean project structure with separated parsing and rendering responsibilities.

---

## Project Structure

```text
.
├── internal/
│   ├── parsers/           # Parses the font template file
│   └── renderer/          # Converts input text into ASCII art
├── main.go                # Application entry point
└── standard.txt           # ASCII font template
```

---

## Requirements

* Go **1.25.7** or higher

---

## Installation

### 1. Clone the repository

```bash
git clone <repository-url>
cd <project-folder>
```

Or extract the project archive into your Go workspace.

### 2. Run the application

Pass the text to render as a command-line argument:

```bash
go run main.go "Hello"
```

Example output:

```text
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                              
                                
```

---

## Multi-line Input

Use `\n` inside the string to create multiple lines:

```bash
go run main.go "Hello\nWorld"
```

---

## Configuration

The application requires a file named `standard.txt` in the root directory.

### Font File Format

* Character mapping starts from ASCII code **32** (`Space`)
* Each character is represented by **8 rows**
* Every symbol must contain exactly **8 lines** in the template

---

## How It Works

1. Load and parse `standard.txt`
2. Build a map of ASCII character patterns
3. Process input text
4. Render the final ASCII output line by line

---