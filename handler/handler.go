package handler

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
)

func CreateHandler(fileToShare, shortPath string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /"+shortPath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, err := os.OpenFile(fileToShare, os.O_RDONLY, 0644)
		if err != nil {
			fmt.Printf("failed to open file %s: %v\n", fileToShare, err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer file.Close()
		stats, err := file.Stat()
		if err != nil {
			fmt.Printf("failed to stat file %s: %v\n", fileToShare, err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Add("Content-Disposition", "attachment; filename=\""+stats.Name()+"\"")
		http.ServeContent(w, r, stats.Name(), stats.ModTime(), file)
	}))

	return mux
}

const shortPathLen = 4

func GenerateShortPath() string {
	strBuilder := strings.Builder{}
	strBuilder.Grow(shortPathLen)
	for i := 0; i < shortPathLen; i++ {
		rndU := byte(65 + rand.Int32N(90-65))
		rndL := byte(97 + rand.Int32N(122-97))
		if rand.Int()%2 == 0 {
			strBuilder.WriteByte(rndU)
		} else {
			strBuilder.WriteByte(rndL)
		}
	}
	return strBuilder.String()
}
