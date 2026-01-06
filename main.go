package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed static/*
var embeddedFs embed.FS

func readAllEmbeddedFiles(fo fs.FS, dir string) {
	// Walk through the embedded filesystem
	err := fs.WalkDir(fo, dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories, only read files
		if d.IsDir() {
			return nil
		}

		// Print out the file name and its contents (you could also process the data here)
		fmt.Printf("File: %s\n", path)

		return nil
	})

	if err != nil {
		log.Fatalf("Error walking through embedded files: %v", err)
	}
}

func main() {
	

	sub, err := fs.Sub(embeddedFs, "static")
	if err != nil {
		panic(err)
	}

	//check all files included
	readAllEmbeddedFiles(sub,".")


	// Your code here
	sv := gin.Default()
	sv.Group("/gin-static").Static("", "./static")
	sv.Group("/gin-staticfs").StaticFS("", http.FS(sub))

	sv.Run(":20000")
}
