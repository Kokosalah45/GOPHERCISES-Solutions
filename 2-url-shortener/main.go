package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/goccy/go-yaml"
	"github.com/kokosalah45/array"
)

type OriginalPath string
type MappedPath string

type PathMap map[OriginalPath]MappedPath

type PathEntry struct {
	Path string `yaml:"path"`
	URL  string `yaml:"url"`
}

type PathEntries []PathEntry

func mapHandler(pathMap PathMap, mux *http.ServeMux) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		url := OriginalPath(r.URL.Path)
		if mappedPath, ok := pathMap[url]; ok {
			http.Redirect(w, r, string(mappedPath), http.StatusMovedPermanently)
			return
		}
		mux.ServeHTTP(w, r)
	}

}

func YAMLHandler(filePath string, mapHandler http.HandlerFunc) (http.HandlerFunc, error) {

	yamlFile, err := os.OpenFile(filePath, os.O_RDONLY, 0100)

	if err != nil {
		return nil, err
	}

	pathEntries := new(PathEntries)

	yamlParser := yaml.NewDecoder(yamlFile)

	decodeErr := yamlParser.Decode(pathEntries)

	if decodeErr != nil {
		return nil, decodeErr
	}

	fmt.Printf("%+v\n", pathEntries)

	pathMap := array.Reduce(*pathEntries, func(acc PathMap, curr PathEntry, _ int, _ []PathEntry) PathMap {
		acc[OriginalPath(curr.Path)] = MappedPath(curr.URL)
		return acc
	}, make(PathMap))

	return func(w http.ResponseWriter, r *http.Request) {
		url := OriginalPath(r.URL.Path)
		fmt.Printf("path map: %v", pathMap)
		if mappedPath, ok := pathMap[url]; ok {
			fmt.Printf("original: %+v mapped: %+v\n ", url, mappedPath)
			http.Redirect(w, r, string(mappedPath), http.StatusMovedPermanently)
			return
		}
		mapHandler(w, r)
	}, nil

}

func main() {
	mux := defaultMux()

	pathsToUrls := PathMap{
		"/urlshort-godoc": "https://godoc.org/github.com/gophercises/urlshort",
		"/yaml-godoc":     "https://godoc.org/gopkg.in/yaml.v2",
	}

	mapHandler := mapHandler(pathsToUrls, mux)
	yamlHandler, err := YAMLHandler("./urls.yaml", mapHandler)

	if err != nil {
		panic(err)
	}
	fmt.Println("Starting the server on :8080")
	http.ListenAndServe(":8080", yamlHandler)
}

func defaultMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", hello)
	return mux
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, world!")
}
