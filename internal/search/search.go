package search

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"github.com/gorilla/mux"
	"github.com/lib/pq"
	"io"
	"net/http"
	"os"
)

func SearchByTag(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tag, ok := vars["tag"]
	if !ok || tag == "" {
		http.Error(w, "Missing tag parameter", http.StatusBadRequest)
		return
	}

	dsn := os.Getenv("POSTGRES_DSN")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		http.Error(w, "DB connection error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	rows, err := db.Query(`SELECT id, title, content, tags, created_at FROM posts WHERE tags @> ARRAY[$1]::text[]`, tag)
	if err != nil {
		http.Error(w, "Query error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var id int
		var title, content string
		var tags []string
		var createdAt string
		err := rows.Scan(&id, &title, &content, pq.Array(&tags), &createdAt)
		if err != nil {
			http.Error(w, "Scan error", http.StatusInternalServerError)
			return
		}
		results = append(results, map[string]interface{}{
			"id":         id,
			"title":      title,
			"content":    content,
			"tags":       tags,
			"created_at": createdAt,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func SearchPosts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		http.Error(w, "Missing q parameter", http.StatusBadRequest)
		return
	}

	esClient := GetESClient()
	var buf bytes.Buffer
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  q,
				"fields": []string{"title", "content"},
			},
		},
	}
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		http.Error(w, "Query encoding error", http.StatusInternalServerError)
		return
	}
	res, err := esClient.Search(
		esClient.Search.WithIndex("posts"),
		esClient.Search.WithBody(&buf),
		esClient.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		http.Error(w, "Elasticsearch error", http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()
	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		if bytes.Contains(body, []byte("index_not_found_exception")) {
			esClient := GetESClient()
			esClient.Indices.Create("posts")
		}
		http.Error(w, "Query error: "+string(body), http.StatusInternalServerError)
		return
	}
	var esResp struct {
		Hits struct {
			Hits []struct {
				Source map[string]interface{} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(res.Body).Decode(&esResp); err != nil {
		http.Error(w, "Decode error", http.StatusInternalServerError)
		return
	}
	var results []map[string]interface{}
	for _, hit := range esResp.Hits.Hits {
		results = append(results, hit.Source)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
