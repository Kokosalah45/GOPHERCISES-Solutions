package main

import (
	"fmt"
	"net/http"
)

type OriginalPath string
type MappedPath string

type PathMap map[OriginalPath]MappedPath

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

func main() {
	mux := defaultMux()

	// Build the MapHandler using the mux as the fallback
	pathsToUrls := PathMap{
		"/urlshort-godoc": "https://godoc.org/github.com/gophercises/urlshort",
		"/yaml-godoc":     "https://godoc.org/gopkg.in/yaml.v2",
	}

	mapHandler := mapHandler(pathsToUrls, mux)

	// Build the YAMLHandler using the mapHandler as the
	// fallback
	// 	yaml := `
	// - path: /urlshort
	//   url: https://github.com/gophercises/urlshort
	// - path: /urlshort-final
	//   url: https://github.com/gophercises/urlshort/tree/solution
	// `
	// 	yamlHandler, err := urlshort.YAMLHandler([]byte(yaml), mapHandler)
	// 	if err != nil {
	// 		panic(err)
	// 	}
	fmt.Println("Starting the server on :8080")
	http.ListenAndServe(":8080", mapHandler)
}

func defaultMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", hello)
	return mux
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, world!")
}
