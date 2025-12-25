package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// dataStore := map[string][]

type PostDTO struct {
	URL string 
}
type ShortenResponse struct {
	ShortCode string 
}

func main(){
	store := InMemoryShortCodeStore{
		store: map[string]string{},
	}
	http.HandleFunc("/shorten", func (w http.ResponseWriter, r *http.Request)  {
		if r.Method != http.MethodPost{
			http.Error(w, "Method not Allowed", http.StatusMethodNotAllowed)
			return
		}	

		body, err := io.ReadAll(r.Body)
		if err!= nil{
			http.Error(w, "Error reading the rquest body", http.StatusInternalServerError)
			return 
		}
		defer r.Body.Close()
		var data PostDTO
		err = json.Unmarshal(body, &data)
		if err != nil {
			http.Error(w, "Error unmarshelling JSON", http.StatusBadRequest)
			return
		}
		fmt.Printf("Recieved data: URL=%s\n",data.URL)

		shortCode :=store.GenerateAndStoreShortCode(data.URL)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ShortenResponse{ShortCode: shortCode,})
	})

	http.HandleFunc("/{shortCode}", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet{
			http.Error(w, "Method not Allowed", http.StatusMethodNotAllowed)
			return
		}

		shortCode := strings.Trim(r.PathValue("shortCode"),"")
		fmt.Println("Recieved redirect request: ", shortCode)
		url := store.FetchUrl(shortCode)
		if url == ""{
			http.Error(w, "Error short code invalid", http.StatusNotFound)
			return 
		}

		http.Redirect(w, r, url, http.StatusMovedPermanently)
	})
	http.ListenAndServe(":8080", nil)
}