# LogExtract

A high-performance, memory-safe concurrent Command-Line Interface (CLI) utility written in Go for lightning-fast text and keyword extraction across multiple files.

## 🚀 Overview

`LogExtract` is engineered to solve the "Concurrency Paradox" common in I/O-bound file operations. Instead of blindly launching a goroutine for every single file—which causes heavy context switching, disk thrashing, and potential "too many open files" system panics—this tool dynamically counts directory assets and utilizes a **Data Chunking (Batching)** pattern. 

Files are split into managed batches where individual workers process their assigned workload sequentially. Results are seamlessly combined using a thread-safe **Fan-In** architecture before being returned to the runtime environment.

## 🛠️ Key Architectural Features

- **Dynamic File Discovery:** Uses Go's native file system routines (`os.ReadDir` and `filepath.Join`) to scale up and scan directories dynamically based on CLI runtime variables.
- **Worker-Batch Pipeline:** Implements data slicing to give each goroutine a controlled batch of files to minimize scheduling weight and maximize resource efficiency.
- **Immediate File Resource Management:** Explicitly avoids the loop-defer trap by closing file descriptors immediately after a single file's scan cycle ends, preventing memory and OS resource exhaustion.
- **Resilient Error Bundling:** Replaces fatal processing panics with clean, non-blocking standard logging exceptions, ensuring corrupted or permission-restricted files do not halt the entire process.
- **Platform Agnostic Paths:** Leverages `path/filepath` over string manipulation to maintain compatibility across Unix-based distributions (Linux/macOS) and Windows.

## 📁 Project Structure

```text
.
├── main.go            # Core CLI parsing and batch orchestration
├── README.md          # Project documentation
└── Files/             # Sample directory containing targets to search (User-defined)
```
---

# ⚙️ Installation

To use this utility, you must have Go installed on your system.

1. Clone or copy the source files into your local environment.
2. Initialize a Go module (if you haven't already):

```bash
go mod init logextract
```

3. Compile the production-ready binary executable:

```bash
go build -o logextract main.go
```

---

# 💻 Usage & CLI Arguments

The tool relies on Go's internal flag evaluation engine to handle input runtime parameters.

## Available Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-filepath` | `"fileDir"` | The path to the folder containing target files to be searched. |
| `-text` | `"searchText"` | The target keyword or byte string sequence to look for. |

## Running the Program

Using `go run` directly:

```bash
go run main.go -path="./Files" -text="ERROR"
```



---

# 🔍 How It Works

1. **Discovery:** The program parses the folder input and aggregates file-only nodes while discarding nested sub-directories.
2. **Chunking:** The slice of filenames is segmented mathematically. For example, if 12 files are discovered, it chunks them into discrete indices (`[0:5]`, `[5:10]`, `[10:12]`).
3. **Concurrency:** Goroutines are spawned using a `sync.WaitGroup` framework. Each goroutine is handed an isolated chunk slice.
4. **Fan-In Harvesting:** As workers pinpoint byte matches, text records are funneled into a central channel (`resultsChan`) to prevent internal race conditions or slice memory corruption.
5. **Drainage:** Once the WaitGroup reaches zero, the central channel is safely closed, and the elements are drained into a unified slice string returned back to the console.