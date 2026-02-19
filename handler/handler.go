package handler

import (
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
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
		bytes, err := io.ReadAll(file)
		if err != nil {
			fmt.Printf("failed to read file %s: %v\n", fileToShare, err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Add("Content-Disposition", "attachment; filename=\""+filepath.Base(fileToShare)+"\"")
		w.WriteHeader(http.StatusOK)
		written, err := w.Write(bytes)
		if err != nil {
			fmt.Printf("failed to write file %s: (%d bytes written)\n%v\n", fileToShare, written, err)
			fmt.Println("failed to write response:", err)
		}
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
