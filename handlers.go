package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	json.NewEncoder(w).Encode(Response{Success: true, Data: data})
}

func sendError(w http.ResponseWriter, err string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(Response{Success: false, Error: err})
}

func RegisterCreatorHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Nickname string `json:"nickname"`
		Style    string `json:"style"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	req.Nickname = strings.TrimSpace(req.Nickname)
	if req.Nickname == "" {
		sendError(w, "Nickname is required", http.StatusBadRequest)
		return
	}

	if !ValidStyles[req.Style] {
		sendError(w, "Invalid style, must be one of: 欧式,美式,日式,中式,混合", http.StatusBadRequest)
		return
	}

	creator, err := CreateCreator(req.Nickname, req.Style)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			sendError(w, "Nickname already exists", http.StatusBadRequest)
			return
		}
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, creator)
}

func GetCreatorsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	creators, err := GetAllCreators()
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, creators)
}

func GetCreatorHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/creators/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, "Invalid creator ID", http.StatusBadRequest)
		return
	}

	creator, err := GetCreatorByID(id)
	if err != nil {
		sendError(w, "Creator not found", http.StatusNotFound)
		return
	}

	sendJSON(w, creator)
}

func CreateArtworkHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		CreatorID   int    `json:"creator_id"`
		Title       string `json:"title"`
		LeatherType string `json:"leather_type"`
		Craft       string `json:"craft"`
		ImageURL    string `json:"image_url"`
		Difficulty  string `json:"difficulty"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		sendError(w, "Title is required", http.StatusBadRequest)
		return
	}

	if req.CreatorID <= 0 {
		sendError(w, "Invalid creator ID", http.StatusBadRequest)
		return
	}

	if !ValidLeather[req.LeatherType] {
		sendError(w, "Invalid leather type, must be one of: 植鞣革,铬鞣革,混合革", http.StatusBadRequest)
		return
	}

	if !ValidCrafts[req.Craft] {
		sendError(w, "Invalid craft, must be one of: 雕刻,染色,编织,烫金,混合", http.StatusBadRequest)
		return
	}

	if !ValidDifficulty[req.Difficulty] {
		sendError(w, "Invalid difficulty, must be one of: 初级,中级,高级,大师级", http.StatusBadRequest)
		return
	}

	creator, err := GetCreatorByID(req.CreatorID)
	if err != nil {
		sendError(w, "Creator not found", http.StatusBadRequest)
		return
	}

	artwork, err := CreateArtwork(req.CreatorID, creator.Nickname, req.Title, req.LeatherType, req.Craft, req.ImageURL, req.Difficulty)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, artwork)
}

func GetArtworksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	artworks, err := GetAllArtworks()
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, artworks)
}

func GetCreatorArtworksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/creators/")
	idStr = strings.TrimSuffix(idStr, "/artworks")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, "Invalid creator ID", http.StatusBadRequest)
		return
	}

	artworks, err := GetArtworksByCreator(id)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, artworks)
}

func GetArtworkHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/artworks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, "Invalid artwork ID", http.StatusBadRequest)
		return
	}

	artwork, err := GetArtworkByID(id)
	if err != nil {
		sendError(w, "Artwork not found", http.StatusNotFound)
		return
	}

	sendJSON(w, artwork)
}

func CreateReviewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ArtworkID        int    `json:"artwork_id"`
		ReviewerID       int    `json:"reviewer_id"`
		ReviewerNickname string `json:"reviewer_nickname"`
		Quality          int    `json:"quality"`
		Creativity       int    `json:"creativity"`
		Practical        int    `json:"practical"`
		Comment          string `json:"comment"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.ArtworkID <= 0 || req.ReviewerID <= 0 {
		sendError(w, "Invalid IDs", http.StatusBadRequest)
		return
	}

	req.ReviewerNickname = strings.TrimSpace(req.ReviewerNickname)
	if req.ReviewerNickname == "" {
		sendError(w, "Reviewer nickname is required", http.StatusBadRequest)
		return
	}

	if req.Quality < 1 || req.Quality > 5 || req.Creativity < 1 || req.Creativity > 5 || req.Practical < 1 || req.Practical > 5 {
		sendError(w, "Scores must be between 1 and 5", http.StatusBadRequest)
		return
	}

	artwork, err := GetArtworkByID(req.ArtworkID)
	if err != nil {
		sendError(w, "Artwork not found", http.StatusNotFound)
		return
	}

	if artwork.CreatorNickname == req.ReviewerNickname {
		sendError(w, "Cannot review your own artwork", http.StatusBadRequest)
		return
	}

	hasReviewed, err := HasReviewed(req.ArtworkID, req.ReviewerNickname)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if hasReviewed {
		sendError(w, "You have already reviewed this artwork", http.StatusBadRequest)
		return
	}

	review, err := CreateReview(req.ArtworkID, req.ReviewerID, req.ReviewerNickname, req.Quality, req.Creativity, req.Practical, req.Comment)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			sendError(w, "You have already reviewed this artwork", http.StatusBadRequest)
			return
		}
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, review)
}

func GetReviewsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/artworks/")
	idStr = strings.TrimSuffix(idStr, "/reviews")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, "Invalid artwork ID", http.StatusBadRequest)
		return
	}

	reviews, err := GetReviewsByArtwork(id)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, reviews)
}

func GetCreatorStatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/creators/")
	idStr = strings.TrimSuffix(idStr, "/stats")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, "Invalid creator ID", http.StatusBadRequest)
		return
	}

	stats, err := GetCreatorStats(id)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, stats)
}

func CheckReviewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	artworkIDStr := r.URL.Query().Get("artwork_id")
	reviewerNickname := r.URL.Query().Get("reviewer_nickname")

	artworkID, err := strconv.Atoi(artworkIDStr)
	if err != nil {
		sendError(w, "Invalid artwork ID", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(reviewerNickname) == "" {
		sendError(w, "Reviewer nickname is required", http.StatusBadRequest)
		return
	}

	hasReviewed, err := HasReviewed(artworkID, reviewerNickname)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSON(w, map[string]bool{"has_reviewed": hasReviewed})
}

func SetupRoutes() {
	http.HandleFunc("/api/creators", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/creators" {
			if r.Method == "POST" {
				RegisterCreatorHandler(w, r)
			} else {
				GetCreatorsHandler(w, r)
			}
		} else if strings.HasSuffix(r.URL.Path, "/stats") {
			GetCreatorStatsHandler(w, r)
		} else if strings.HasSuffix(r.URL.Path, "/artworks") {
			GetCreatorArtworksHandler(w, r)
		} else {
			GetCreatorHandler(w, r)
		}
	})

	http.HandleFunc("/api/artworks", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/artworks" {
			if r.Method == "POST" {
				CreateArtworkHandler(w, r)
			} else {
				GetArtworksHandler(w, r)
			}
		} else if strings.HasSuffix(r.URL.Path, "/reviews") {
			if r.Method == "POST" {
				CreateReviewHandler(w, r)
			} else {
				GetReviewsHandler(w, r)
			}
		} else {
			GetArtworkHandler(w, r)
		}
	})

	http.HandleFunc("/api/reviews/check", CheckReviewHandler)
}
