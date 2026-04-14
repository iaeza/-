package main

import (
	"archive/zip"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func makeZip(writer io.Writer) {
	zipWriter := zip.NewWriter(writer)
	defer zipWriter.Close()

	filepath.Walk("work", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		zipFile, err := zipWriter.Create(info.Name())
		if err != nil {
			return err
		}

		_, err = io.Copy(zipFile, file)
		return err
	})
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	files, err := os.ReadDir("work")
	if err != nil {
		http.Error(w, "лох обосанный", 500)
		return
	}

	if len(files) == 1 {
		w.Header().Set("Content-Disposition", "attachment; filename="+files[0].Name())
		http.ServeFile(w, r, "work/"+files[0].Name())
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=files.zip")

	makeZip(w)
}

func main() {
	http.HandleFunc("/", handleRequest)

	http.ListenAndServe("127.0.0.1:8787", nil)
}
