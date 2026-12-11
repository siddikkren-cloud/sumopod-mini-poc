package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type TopupRequest struct {
	UserID int   `json:"user_id"`
	Amount int64 `json:"amount"`
}

type DeployContainerRequest struct {
	UserID int    `json:"user_id"`
	Name   string `json:"name"`
	Image  string `json:"image"`
}

type ContainerItem struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	Name      string `json:"name"`
	Image     string `json:"image"`
	Status    string `json:"status"`
	Port      int    `json:"port"`
	CreatedAt string `json:"created_at"`
}

type AIChatRequest struct {
	UserID int    `json:"user_id"`
	Prompt string `json:"prompt"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func callGeminiAPI(prompt string) (string, error) {
	apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	if apiKey == "" {
		return "", fmt.Errorf("GEMINI_API_KEY belum diatur di file .env")
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/gemini-3.5-flash-lite:generateContent?key=%s", apiKey)

	payload := map[string]any{
		"contents": []map[string]any{
			{
				"parts": []map[string]string{
					{"text": prompt},
				},
			},
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Gemini API error (%d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", err
	}

	if len(result.Candidates) == 0 || len(result.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("tidak ada teks jawaban dari Gemini API")
	}

	return result.Candidates[0].Content.Parts[0].Text, nil
}

func getRedisCache(key string) (string, bool) {
	redisURL := strings.TrimSpace(os.Getenv("UPSTASH_REDIS_REST_URL"))
	redisToken := strings.TrimSpace(os.Getenv("UPSTASH_REDIS_REST_TOKEN"))
	if redisURL == "" || redisToken == "" {
		return "", false
	}

	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(redisURL, "/")+"/get/"+key, nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("Authorization", "Bearer "+redisToken)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()

	var body struct {
		Result *string `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Result == nil || *body.Result == "" {
		return "", false
	}
	return *body.Result, true
}

func setRedisCache(key string, value string, ttlSeconds int) {
	redisURL := strings.TrimSpace(os.Getenv("UPSTASH_REDIS_REST_URL"))
	redisToken := strings.TrimSpace(os.Getenv("UPSTASH_REDIS_REST_TOKEN"))
	if redisURL == "" || redisToken == "" {
		return
	}

	endpoint := fmt.Sprintf("%s/set/%s?EX=%d", strings.TrimRight(redisURL, "/"), key, ttlSeconds)
	req, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(value))
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+redisToken)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}

func deleteRedisCache(key string) {
	redisURL := strings.TrimSpace(os.Getenv("UPSTASH_REDIS_REST_URL"))
	redisToken := strings.TrimSpace(os.Getenv("UPSTASH_REDIS_REST_TOKEN"))
	if redisURL == "" || redisToken == "" {
		return
	}

	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(redisURL, "/")+"/del/"+key, nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+redisToken)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Gunakan metode POST"})
		return
	}

	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Email dan password wajib diisi"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memproses password"})
		return
	}

	var id int
	var balance int64
	query := `INSERT INTO users (email, password_hash, balance) VALUES ($1, $2, 0) RETURNING id, balance`
	err = db.QueryRow(query, req.Email, string(hashedPassword)).Scan(&id, &balance)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Email sudah terdaftar atau gagal menyimpan"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Registrasi berhasil",
		"user": map[string]any{
			"id":      id,
			"email":   req.Email,
			"balance": balance,
		},
	})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Gunakan metode POST"})
		return
	}

	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Email dan password wajib diisi"})
		return
	}

	var id int
	var passwordHash string
	var balance int64
	query := `SELECT id, password_hash, balance FROM users WHERE email = $1`
	err := db.QueryRow(query, req.Email).Scan(&id, &passwordHash, &balance)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Email atau password salah"})
		return
	} else if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Kesalahan server"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Email atau password salah"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Login berhasil",
		"user": map[string]any{
			"id":      id,
			"email":   req.Email,
			"balance": balance,
		},
	})
}

func topupHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Gunakan metode POST"})
		return
	}

	var req TopupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID <= 0 || req.Amount <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id dan amount (lebih dari 0) wajib diisi"})
		return
	}

	var newBalance int64
	query := `UPDATE users SET balance = balance + $1 WHERE id = $2 RETURNING balance`
	err := db.QueryRow(query, req.Amount, req.UserID).Scan(&newBalance)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "User tidak ditemukan"})
		return
	} else if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui saldo"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Top-up berhasil",
		"user_id": req.UserID,
		"added":   req.Amount,
		"balance": newBalance,
	})
}

func containersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		userIDParam := r.URL.Query().Get("user_id")
		cacheKey := "containers:all"
		if userIDParam != "" {
			cacheKey = "containers:user:" + userIDParam
		}

		if cached, ok := getRedisCache(cacheKey); ok {
			var cachedList []ContainerItem
			if err := json.Unmarshal([]byte(cached), &cachedList); err == nil {
				writeJSON(w, http.StatusOK, map[string]any{
					"containers": cachedList,
					"source":     "redis",
				})
				return
			}
		}

		var rows *sql.Rows
		var err error

		if userIDParam != "" {
			rows, err = db.Query(`SELECT id, user_id, name, image, status, port, created_at::text FROM containers WHERE user_id = $1 ORDER BY id DESC`, userIDParam)
		} else {
			rows, err = db.Query(`SELECT id, user_id, name, image, status, port, created_at::text FROM containers ORDER BY id DESC`)
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil daftar container"})
			return
		}
		defer rows.Close()

		list := []ContainerItem{}
		for rows.Next() {
			var item ContainerItem
			if err := rows.Scan(&item.ID, &item.UserID, &item.Name, &item.Image, &item.Status, &item.Port, &item.CreatedAt); err == nil {
				list = append(list, item)
			}
		}

		if rawJSON, err := json.Marshal(list); err == nil {
			setRedisCache(cacheKey, string(rawJSON), 30)
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"containers": list,
			"source":     "postgres",
		})

	case http.MethodPost:
		var req DeployContainerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID <= 0 || req.Name == "" || req.Image == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id, name, dan image wajib diisi"})
			return
		}

		const deployCost int64 = 5000

		tx, err := db.Begin()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memulai transaksi"})
			return
		}
		defer tx.Rollback()

		var remainingBalance int64
		err = tx.QueryRow(`UPDATE users SET balance = balance - $1 WHERE id = $2 AND balance >= $1 RETURNING balance`, deployCost, req.UserID).Scan(&remainingBalance)
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Saldo tidak mencukupi (butuh 5000) atau user tidak ada"})
			return
		} else if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memotong saldo"})
			return
		}

		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		assignedPort := 10000 + rng.Intn(50000)

		var c ContainerItem
		err = tx.QueryRow(
			`INSERT INTO containers (user_id, name, image, status, port) VALUES ($1, $2, $3, 'running', $4) RETURNING id, user_id, name, image, status, port, created_at::text`,
			req.UserID, req.Name, req.Image, assignedPort,
		).Scan(&c.ID, &c.UserID, &c.Name, &c.Image, &c.Status, &c.Port, &c.CreatedAt)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal membuat container"})
			return
		}

		if err := tx.Commit(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan transaksi"})
			return
		}

		deleteRedisCache("containers:all")
		deleteRedisCache(fmt.Sprintf("containers:user:%d", req.UserID))

		writeJSON(w, http.StatusCreated, map[string]any{
			"message":           "Container berhasil di-deploy",
			"cost":              deployCost,
			"remaining_balance": remainingBalance,
			"container":         c,
		})

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Gunakan metode GET atau POST"})
	}
}

func aiChatHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Gunakan metode POST"})
		return
	}

	var req AIChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID <= 0 || strings.TrimSpace(req.Prompt) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id dan prompt wajib diisi"})
		return
	}

	const chatCost int64 = 1000

	tx, err := db.Begin()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memulai transaksi"})
		return
	}
	defer tx.Rollback()

	var remainingBalance int64
	err = tx.QueryRow(`UPDATE users SET balance = balance - $1 WHERE id = $2 AND balance >= $1 RETURNING balance`, chatCost, req.UserID).Scan(&remainingBalance)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Saldo tidak mencukupi (butuh 1000) atau user tidak ada"})
		return
	} else if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memotong saldo"})
		return
	}

	reply, err := callGeminiAPI(req.Prompt)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan transaksi"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":           "Chat AI berhasil",
		"cost":              chatCost,
		"remaining_balance": remainingBalance,
		"reply":             reply,
	})
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Info: file .env tidak ditemukan, membaca environment system")
	}

	connStr := os.Getenv("DATABASE_URL")
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Gagal konfigurasi database:", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal("Gagal terhubung ke PostgreSQL Neon:", err)
	}
	fmt.Println("✅ Berhasil terhubung ke PostgreSQL Neon!")

	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		email VARCHAR(255) UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		balance BIGINT DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err := db.Exec(createUsersTable); err != nil {
		log.Fatal("Gagal membuat tabel users:", err)
	}

	createContainersTable := `
	CREATE TABLE IF NOT EXISTS containers (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL REFERENCES users(id),
		name VARCHAR(100) NOT NULL,
		image VARCHAR(150) NOT NULL,
		status VARCHAR(30) DEFAULT 'running',
		port INT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err := db.Exec(createContainersTable); err != nil {
		log.Fatal("Gagal membuat tabel containers:", err)
	}
	fmt.Println("✅ Tabel 'users' dan 'containers' siap digunakan!")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Backend Sumopod Mini + PostgreSQL Neon Terhubung!")
	})
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/topup", topupHandler)
	http.HandleFunc("/containers", containersHandler)
	http.HandleFunc("/ai/chat", aiChatHandler)

	handlerWithCORS := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		http.DefaultServeMux.ServeHTTP(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Server berjalan di http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, handlerWithCORS))
}