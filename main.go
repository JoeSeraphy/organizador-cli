package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	pathPtr := flag.String("path", ".", "Directory to organize")
	//listPtr := flag.Bool("list", false, "List files without moving them")
	flag.Parse()

	if *pathPtr == "" {
		fmt.Println("Please provide a directory path using the -path flag.")
		flag.PrintDefaults()
		os.Exit(1)
	}

	folderMap := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".pdf":  "document",
		".docx": "document",
		".text": "document",
		".mp3":  "music",
		".rar":  "archive",
	}

	archives, err := os.ReadDir(*pathPtr)
	if err != nil {
		fmt.Printf("Error reading directory: %v\n", err)
		return
	}
	fmt.Printf("Erro ao abrir pasta: %v\n", *pathPtr)

	for _, archive := range archives {
		if archive.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(archive.Name()))
		destinyFolder, ok := folderMap[ext]

		if ok {
			dirFolder := filepath.Join(*pathPtr, destinyFolder)
			os.MkdirAll(dirFolder, os.ModePerm)

			orige := filepath.Join(*pathPtr, archive.Name())
			destiny := filepath.Join(*pathPtr, archive.Name())

			err := os.Rename(orige, destiny)
			if err != nil {
				fmt.Printf("Error moving file %s: %v\n", archive.Name(), err)
			} else {
				fmt.Printf("Moved file %s to %s\n", archive.Name(), destinyFolder)
			}
		}

	}

}
