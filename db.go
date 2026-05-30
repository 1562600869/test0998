package main

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

var (
	ValidStyles     = map[string]bool{"欧式": true, "美式": true, "日式": true, "中式": true, "混合": true}
	ValidLeather    = map[string]bool{"植鞣革": true, "铬鞣革": true, "混合革": true}
	ValidCrafts     = map[string]bool{"雕刻": true, "染色": true, "编织": true, "烫金": true, "混合": true}
	ValidDifficulty = map[string]bool{"初级": true, "中级": true, "高级": true, "大师级": true}
)

type Creator struct {
	ID       int    `json:"id"`
	Nickname string `json:"nickname"`
	Style    string `json:"style"`
}

type Artwork struct {
	ID              int    `json:"id"`
	CreatorID       int    `json:"creator_id"`
	CreatorNickname string `json:"creator_nickname"`
	Title           string `json:"title"`
	LeatherType     string `json:"leather_type"`
	Craft           string `json:"craft"`
	ImageURL        string `json:"image_url"`
	Difficulty      string `json:"difficulty"`
	CreatedAt       string `json:"created_at"`
}

type Review struct {
	ID                int    `json:"id"`
	ArtworkID         int    `json:"artwork_id"`
	ReviewerID        int    `json:"reviewer_id"`
	ReviewerNickname  string `json:"reviewer_nickname"`
	Quality           int    `json:"quality"`
	Creativity        int    `json:"creativity"`
	Practical         int    `json:"practical"`
	Comment           string `json:"comment"`
	CreatedAt         string `json:"created_at"`
}

var DB *sql.DB

func InitDB(dbPath string) error {
	var err error
	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	err = createTables()
	if err != nil {
		return err
	}

	return nil
}

func createTables() error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS creators (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nickname TEXT NOT NULL UNIQUE,
			style TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS artworks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			creator_id INTEGER NOT NULL,
			creator_nickname TEXT NOT NULL,
			title TEXT NOT NULL,
			leather_type TEXT NOT NULL,
			craft TEXT NOT NULL,
			image_url TEXT NOT NULL,
			difficulty TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (creator_id) REFERENCES creators(id)
		)`,
		`CREATE TABLE IF NOT EXISTS reviews (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			artwork_id INTEGER NOT NULL,
			reviewer_id INTEGER NOT NULL,
			reviewer_nickname TEXT NOT NULL,
			quality INTEGER NOT NULL CHECK (quality >= 1 AND quality <= 5),
			creativity INTEGER NOT NULL CHECK (creativity >= 1 AND creativity <= 5),
			practical INTEGER NOT NULL CHECK (practical >= 1 AND practical <= 5),
			comment TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (artwork_id) REFERENCES artworks(id),
			FOREIGN KEY (reviewer_id) REFERENCES creators(id),
			UNIQUE(artwork_id, reviewer_nickname)
		)`,
	}

	for _, stmt := range statements {
		_, err := DB.Exec(stmt)
		if err != nil {
			return err
		}
	}

	return nil
}

func GetCreatorByNickname(nickname string) (*Creator, error) {
	row := DB.QueryRow("SELECT id, nickname, style FROM creators WHERE nickname = ?", nickname)
	var c Creator
	err := row.Scan(&c.ID, &c.Nickname, &c.Style)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func CreateCreator(nickname, style string) (*Creator, error) {
	res, err := DB.Exec("INSERT INTO creators (nickname, style) VALUES (?, ?)", nickname, style)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &Creator{ID: int(id), Nickname: nickname, Style: style}, nil
}

func GetCreatorByID(id int) (*Creator, error) {
	row := DB.QueryRow("SELECT id, nickname, style FROM creators WHERE id = ?", id)
	var c Creator
	err := row.Scan(&c.ID, &c.Nickname, &c.Style)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func GetAllCreators() ([]Creator, error) {
	rows, err := DB.Query("SELECT id, nickname, style FROM creators ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var creators []Creator
	for rows.Next() {
		var c Creator
		err := rows.Scan(&c.ID, &c.Nickname, &c.Style)
		if err != nil {
			return nil, err
		}
		creators = append(creators, c)
	}
	return creators, nil
}

func CreateArtwork(creatorID int, creatorNickname, title, leatherType, craft, imageURL, difficulty string) (*Artwork, error) {
	res, err := DB.Exec(`
		INSERT INTO artworks (creator_id, creator_nickname, title, leather_type, craft, image_url, difficulty)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, creatorID, creatorNickname, title, leatherType, craft, imageURL, difficulty)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return GetArtworkByID(int(id))
}

func GetArtworkByID(id int) (*Artwork, error) {
	row := DB.QueryRow(`
		SELECT id, creator_id, creator_nickname, title, leather_type, craft, image_url, difficulty, created_at
		FROM artworks WHERE id = ?
	`, id)
	var a Artwork
	err := row.Scan(&a.ID, &a.CreatorID, &a.CreatorNickname, &a.Title, &a.LeatherType, &a.Craft, &a.ImageURL, &a.Difficulty, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func GetAllArtworks() ([]Artwork, error) {
	rows, err := DB.Query(`
		SELECT id, creator_id, creator_nickname, title, leather_type, craft, image_url, difficulty, created_at
		FROM artworks ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var artworks []Artwork
	for rows.Next() {
		var a Artwork
		err := rows.Scan(&a.ID, &a.CreatorID, &a.CreatorNickname, &a.Title, &a.LeatherType, &a.Craft, &a.ImageURL, &a.Difficulty, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		artworks = append(artworks, a)
	}
	return artworks, nil
}

func GetArtworksByCreator(creatorID int) ([]Artwork, error) {
	rows, err := DB.Query(`
		SELECT id, creator_id, creator_nickname, title, leather_type, craft, image_url, difficulty, created_at
		FROM artworks WHERE creator_id = ? ORDER BY created_at DESC
	`, creatorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var artworks []Artwork
	for rows.Next() {
		var a Artwork
		err := rows.Scan(&a.ID, &a.CreatorID, &a.CreatorNickname, &a.Title, &a.LeatherType, &a.Craft, &a.ImageURL, &a.Difficulty, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		artworks = append(artworks, a)
	}
	return artworks, nil
}

func CreateReview(artworkID, reviewerID int, reviewerNickname string, quality, creativity, practical int, comment string) (*Review, error) {
	res, err := DB.Exec(`
		INSERT INTO reviews (artwork_id, reviewer_id, reviewer_nickname, quality, creativity, practical, comment)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, artworkID, reviewerID, reviewerNickname, quality, creativity, practical, comment)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return GetReviewByID(int(id))
}

func GetReviewByID(id int) (*Review, error) {
	row := DB.QueryRow(`
		SELECT id, artwork_id, reviewer_id, reviewer_nickname, quality, creativity, practical, comment, created_at
		FROM reviews WHERE id = ?
	`, id)
	var r Review
	err := row.Scan(&r.ID, &r.ArtworkID, &r.ReviewerID, &r.ReviewerNickname, &r.Quality, &r.Creativity, &r.Practical, &r.Comment, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func GetReviewsByArtwork(artworkID int) ([]Review, error) {
	rows, err := DB.Query(`
		SELECT id, artwork_id, reviewer_id, reviewer_nickname, quality, creativity, practical, comment, created_at
		FROM reviews WHERE artwork_id = ? ORDER BY created_at DESC
	`, artworkID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []Review
	for rows.Next() {
		var r Review
		err := rows.Scan(&r.ID, &r.ArtworkID, &r.ReviewerID, &r.ReviewerNickname, &r.Quality, &r.Creativity, &r.Practical, &r.Comment, &r.CreatedAt)
		if err != nil {
			return nil, err
		}
		reviews = append(reviews, r)
	}
	return reviews, nil
}

func HasReviewed(artworkID int, reviewerNickname string) (bool, error) {
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM reviews WHERE artwork_id = ? AND reviewer_nickname = ?", artworkID, reviewerNickname).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

type CreatorStats struct {
	CreatorID     int     `json:"creator_id"`
	ArtworkCount  int     `json:"artwork_count"`
	AvgQuality    float64 `json:"avg_quality"`
	AvgCreativity float64 `json:"avg_creativity"`
	AvgPractical  float64 `json:"avg_practical"`
	AvgOverall    float64 `json:"avg_overall"`
}

func GetCreatorStats(creatorID int) (*CreatorStats, error) {
	var stats CreatorStats
	stats.CreatorID = creatorID

	err := DB.QueryRow("SELECT COUNT(*) FROM artworks WHERE creator_id = ?", creatorID).Scan(&stats.ArtworkCount)
	if err != nil {
		return nil, err
	}

	if stats.ArtworkCount == 0 {
		return &stats, nil
	}

	err = DB.QueryRow(`
		SELECT 
			COALESCE(AVG(r.quality), 0),
			COALESCE(AVG(r.creativity), 0),
			COALESCE(AVG(r.practical), 0)
		FROM reviews r
		JOIN artworks a ON r.artwork_id = a.id
		WHERE a.creator_id = ?
	`, creatorID).Scan(&stats.AvgQuality, &stats.AvgCreativity, &stats.AvgPractical)
	if err != nil {
		return nil, err
	}

	stats.AvgOverall = (stats.AvgQuality + stats.AvgCreativity + stats.AvgPractical) / 3

	return &stats, nil
}
