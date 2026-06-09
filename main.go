package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func findText(searchText string, dirPath string) []string {
	// 1. DYNAMICALLY READ ALL ENTRIES IN THE FOLDER
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		log.Printf("Error reading directory %s: %v\n", dirPath, err)
		return nil
	}

	// Filter entries to collect only actual files
	var allFiles []string
	for _, entry := range entries {
		if !entry.IsDir() {
			allFiles = append(allFiles, entry.Name())
		}
	}

	fileCount := len(allFiles)
	if fileCount == 0 {
		return nil
	}

	// 2. SET UP CONCURRENCY TOOLS
	var wg sync.WaitGroup
	batchSize := fileCount / 9 // Adjust as needed
	if batchSize == 0 {
		batchSize = 1 // Ensure at least 1 file per worker
	}
	// Thread-safe channel to collect strings from all concurrent workers
	// Using a mutex on a slice is also an option, but a buffered channel is idiomatic here
	resultsChan := make(chan string, 1000)

	// 3. SPLIT FILES INTO BATCHES 
	for i := 0; i < fileCount; i += batchSize {
		end := i + batchSize
		if end > fileCount {
			end = fileCount
		}

		// Grab a slice window of files
		fileBatch := allFiles[i:end]

		wg.Add(1)
		// Spin up a worker goroutine for this batch
		go func(batch []string) {
			defer wg.Done()

			textByte := []byte(searchText)

			// This worker processes its assigned files sequentially
			for _, fileN := range batch {
				fileDir := filepath.Join(dirPath, fileN)

				file, err := os.Open(fileDir)
				if err != nil {
					log.Printf("Not found or couldn't open file: %v \n", fileN)
					continue // Skip this bad file instead of crashing the whole app
				}

				scanner := bufio.NewScanner(file)
				lineNumber := 0

				for scanner.Scan() {
					lineNumber++
					line := scanner.Bytes()

					if bytes.Contains(line, textByte) {
						result := fmt.Sprintf("Found in file %v and on line %d: %s\n", fileN, lineNumber, string(line))
						resultsChan <- result // Send to the central channel
					}
				}

				file.Close() // FIX: Close file immediately here, NOT using defer!
			}
		}(fileBatch)
	}

	// 4. WAIT FOR WORKERS AND DRAIN CHANNEL INTO THE FINAL SLICE
	wg.Wait()
	close(resultsChan)

	var finalResults []string
	for res := range resultsChan {
		finalResults = append(finalResults, res)
	}

	return finalResults
}

func main() {
	dirPath := flag.String("path", "folderDir", "dir_path")
	searchWord := flag.String("text", "searchText", "searchword")

	flag.Parse()
	start := time.Now()
	results := findText(*searchWord, *dirPath)
	fmt.Println(results)
	t := time.Now()
	elapsed := t.Sub(start)
	fmt.Println("Time taken:", elapsed)
}
