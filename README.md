# File Organizer (Go CLI Tool)

A simple command-line file organizer written in Go.

This tool scans a selected folder and organizes files into categorized folders based on their file extensions.

---

## Status

Currently in development

The goal of this project is to create a simple and reliable file organization utility while learning Go system programming and filesystem operations.

---

## Features

- Scan a folder for files
- Detect file types using extensions
- Automatically categorize files
- Create folders when needed
- Move files into organized locations
- Handle duplicate file names
- Automatically rename files when conflicts happen
- Simple command-line interface

Current supported categories:

- Documents
- Images
- Videos
- Music
- Spreadsheets
- Other

---

## How It Works

The program follows this process:

1. User provides a folder path
2. The program checks that the path exists
3. The program scans files inside the folder
4. Each file extension is checked
5. The file is assigned to a category
6. The file is moved into the correct category folder

Note: The scanner currently only checks files inside the selected folder and does not scan sub-folders.

---

## Example

Before:

```text
Downloads/
├── notes.txt
├── photo.png
└── budget.csv
```

After:

```text
Downloads/
├── Documents/
│   └── notes.txt
│
├── Images/
│   └── photo.png
│
└── Spreadsheets/
    └── budget.csv
```

---

## Installation

Clone the repository:

```bash
git clone https://github.com/username/file-organizer.git
```

Move into the project folder:

```bash
cd file-organizer
```

Build the application:

```bash
go build
```

Run the application:

```bash
go run main.go <folder-path>
```

Example:

```bash
go run main.go ~/Downloads
```

---

## Project Structure

```text
FileOrganizer/
├── main.go
├── models/
│   └── extensions.go
├── src/
│   └── folder.go
├── utils/
│   └── helpers.go
├── go.mod
├── README.md
└── LICENSE
```

---

## Project Design

The application is separated into different responsibilities:

Function Scanner()

Found in:

```text
src/folder.go
```

Responsible for:

- Checking the provided path
- Reading files inside the current folder
- Finding files that need organization

Variable Categories

Found in:

```text
models/extensions.go
```

Categories stores extension-to-folder mappings.

Responsible for:

- Mapping file extensions to folder names

Example:

```text
.txt  → Documents
.png  → Images
.csv  → Spreadsheets
```

Function Cleanup()

Found In:

```text
src/folder.go
```

Responsible for:

- Creating category folders
- Moving files
- Handling file organization logic
- Checking for duplicate file names
- Renaming files when conflicts happen

---

## Technologies Used

- Go (Golang)
- Standard Library
- File System Operations

---

## What I Learned

This project helped me practice:

- Working with files and folders in Go
- Using os and filepath packages
- Directory scanning
- File extension handling
- Organizing code into separate responsibilities
- Building command-line utilities

---

## Future Improvements

Planned features:

- Dry-run mode (preview changes before moving files)
- Logging system
- Configuration file for custom categories
- GUI version

---

## Notes

This project is currently being developed as a learning project focused on Go system programming and automation.

Always test with a safe folder before organizing important files.
