package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type item struct {
	Id string `json:"id"`
	Name string `json:"name"`
	ShortName string `json:"shortName"`
}

type itemsData struct {
	Items []item `json:"items"`
}

type itemsResponse struct {
	Data itemsData `json:"data"`
}
const PORT = 8080

func getItems() itemsResponse {

	query := `{"query": "{items {id name shortName}}"}`
	resp, err := http.Post("https://api.tarkov.dev/graphql", "application/json", bytes.NewBuffer([]byte(query)))
	
	// Process the response and extract items
	if err != nil {
		fmt.Println("Error making POST request:", err)
		return itemsResponse{}
	}
	defer resp.Body.Close()
	var result itemsResponse
    err = json.NewDecoder(resp.Body).Decode(&result)
    if err != nil {
        fmt.Println("Error decoding response:", err)
        return itemsResponse{}
    }
    return result
}

func getItemByName(name string) *item {
	return nil
}
func handleRequest(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Handling request...")
	w.Header().Set("Access-Control-Allow-Origin","*")
	w.Header().Set("Access-Control-Allow-Methods","GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers","Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method == http.MethodGet {
		switch r.URL.Path {
			case "/items":
				items := getItems()
				w.Header().Set("Content-Type","application/json")
				jsonData,_ := json.Marshal(items)
				w.Write(jsonData)
			case "/item":
				name := r.URL.Query().Get("name")
				item := getItemByName(name)
				w.Header().Set("Content-Type", "application/json")
				jsonData,_:= json.Marshal(item)
				w.Write(jsonData)
			default:
				http.NotFound(w, r)
		}
	
	}
	
}
func main() {
	fmt.Println("Starting server on :8080")
	http.ListenAndServe(fmt.Sprintf(":%d", PORT), http.HandlerFunc(handleRequest))

}