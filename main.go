package main

import (
    "context"
    "database/sql"
    "encoding/json"
    "log"
    "net/http"
    "time"

    "github.com/rs/cors"
    "github.com/redis/go-redis/v9"
    _ "github.com/go-sql-driver/mysql"
)

var (
    db    *sql.DB
    redisClient *redis.Client
    ctx = context.Background()
)

type keyResponse struct {
    Key string `json:"key"`
    Requests int `json:"requests"`
    Impressions int `json:"impressions"`
    Clicks int `json:"clicks"`
    Revenue int `json:"revenue"`
    Entrate int `json:"entrate"`
}

func init() {
    var err error
    dsn := os.Getenv("DB_DSN")
    db, err = sql.Open("mysql", dsn)
    if err != nil {
        log.Fatal("Database connection error:", err)
    }

    redisClient = redis.NewClient(&redis.Options{
        Addr:     "localhost:6379", // Redis server address
        Password: "",               // No password by default
        DB:       0,                // Default DB
    })

    _, err = redisClient.Ping(ctx).Result()
    if err != nil {
        log.Fatal("Redis connection error:", err)
    }
}

func getDataByDomainHandler(w http.ResponseWriter, r *http.Request) {
    // Example parameters
    userId := r.FormValue("userId")
    dateFrom := r.FormValue("dateFrom")
    dateTo := r.FormValue("dateTo")
    inventory := r.FormValue("inventory")

    if userId == "" || dateFrom == "" || dateTo == ""  {
        http.Error(w, "Missing required parameters", http.StatusNotFound)
        return
    }

    if inventory == "" {
        inventory = "totali"
    }

    cacheKey := "domain:" + userId + "_" + dateFrom + "_" + dateTo + "_" + inventory

    cachedData, err := redisClient.Get(ctx, cacheKey).Result()
    if err == nil {
        log.Println("Cache hit for:", cacheKey)
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(cachedData))
        return
    }

    log.Println("Cache miss for:", cacheKey)

    rows, err := db.Query("CALL getDomainData(?, ?, ?, ?)", userId, dateFrom, dateTo, inventory)
    if err != nil {
        http.Error(w, "Query error", http.StatusInternalServerError)
        log.Println("Query error:", err)
        return
    }
    defer rows.Close()

    results := []keyResponse{}

    for rows.Next() {
        var res keyResponse
        if err := rows.Scan(&res.Key, &res.Requests, &res.Impressions, &res.Clicks, &res.Revenue, &res.Entrate); err != nil {
            log.Println("Error scanning row:", err)
            http.Error(w, "Internal server error", http.StatusInternalServerError)
            return
        }
        results = append(results, res)
    }

    jsonResponse, err := json.Marshal(results)
    if err != nil {
        log.Println("Error encoding JSON:", err)
        http.Error(w, "Internal server error 123", http.StatusInternalServerError)
        return
    }

    // Store result in Redis cache (expires after 5 minutes)
    redisClient.Set(ctx, cacheKey, jsonResponse, 5*time.Minute)

    w.Header().Set("Content-Type", "application/json")
    w.Write(jsonResponse)
}

func getDataByDateHandler(w http.ResponseWriter, r *http.Request) {
    // Example parameters
    userId := r.FormValue("userId")
    dateFrom := r.FormValue("dateFrom")
    dateTo := r.FormValue("dateTo")
    inventory := r.FormValue("inventory")

    if userId == "" || dateFrom == "" || dateTo == ""  {
        http.Error(w, "Missing required parameters", http.StatusNotFound)
        return
    }

    if inventory == "" {
        inventory = "totali"
    }

    cacheKey := "date:" + userId + "_" + dateFrom + "_" + dateTo + "_" + inventory

    cachedData, err := redisClient.Get(ctx, cacheKey).Result()
    if err == nil {
        log.Println("Cache hit for:", cacheKey)
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(cachedData))
        return
    }

    log.Println("Cache miss for:", cacheKey)

    rows, err := db.Query("CALL getDateData(?, ?, ?, ?)", userId, dateFrom, dateTo, inventory)
    if err != nil {
        http.Error(w, "Query error", http.StatusInternalServerError)
        log.Println("Query error:", err)
        return
    }
    defer rows.Close()

    results := []keyResponse{}

    for rows.Next() {
        var res keyResponse
        if err := rows.Scan(&res.Key, &res.Requests, &res.Impressions, &res.Clicks, &res.Revenue, &res.Entrate); err != nil {
            log.Println("Error scanning row:", err)
            http.Error(w, "Internal server error", http.StatusInternalServerError)
            return
        }
        results = append(results, res)
    }

    jsonResponse, err := json.Marshal(results)
    if err != nil {
        log.Println("Error encoding JSON:", err)
        http.Error(w, "Internal server error 123", http.StatusInternalServerError)
        return
    }

    // Store result in Redis cache (expires after 5 minutes)
    redisClient.Set(ctx, cacheKey, jsonResponse, 5*time.Minute)

    w.Header().Set("Content-Type", "application/json")
    w.Write(jsonResponse)
}
func getDataBySSPHandler(w http.ResponseWriter, r *http.Request) {
    // Example parameters
    userId := r.FormValue("userId")
    dateFrom := r.FormValue("dateFrom")
    dateTo := r.FormValue("dateTo")
    inventory := r.FormValue("inventory")

    if userId == "" || dateFrom == "" || dateTo == ""  {
        http.Error(w, "Missing required parameters", http.StatusNotFound)
        return
    }

    if inventory == "" {
        inventory = "totali"
    }

    cacheKey := "date:" + userId + "_" + dateFrom + "_" + dateTo + "_" + inventory

    cachedData, err := redisClient.Get(ctx, cacheKey).Result()
    if err == nil {
        log.Println("Cache hit for:", cacheKey)
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(cachedData))
        return
    }

    log.Println("Cache miss for:", cacheKey)

    rows, err := db.Query("CALL getSSPData(?, ?, ?, ?)", userId, dateFrom, dateTo, inventory)
    if err != nil {
        http.Error(w, "Query error", http.StatusInternalServerError)
        log.Println("Query error:", err)
        return
    }
    defer rows.Close()

    results := []keyResponse{}

    for rows.Next() {
        var res keyResponse
        if err := rows.Scan(&res.Key, &res.Requests, &res.Impressions, &res.Clicks, &res.Revenue, &res.Entrate); err != nil {
            log.Println("Error scanning row:", err)
            http.Error(w, "Internal server error", http.StatusInternalServerError)
            return
        }
        results = append(results, res)
    }

    jsonResponse, err := json.Marshal(results)
    if err != nil {
        log.Println("Error encoding JSON:", err)
        http.Error(w, "Internal server error 123", http.StatusInternalServerError)
        return
    }

    // Store result in Redis cache (expires after 5 minutes)
    redisClient.Set(ctx, cacheKey, jsonResponse, 5*time.Minute)

    w.Header().Set("Content-Type", "application/json")
    w.Write(jsonResponse)
}



func main() {

    mux := http.NewServeMux()
    mux.HandleFunc("/getDataByDomain", getDataByDomainHandler)
    mux.HandleFunc("/getDataByDate", getDataByDateHandler)
    mux.HandleFunc("/getDataBySSP", getDataBySSPHandler)

    // Configure CORS
    c := cors.New(cors.Options{
        AllowedOrigins:   []string{"http://localhost:3000"}, // Allow frontend origin
        AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
        AllowedHeaders:   []string{"Content-Type", "Authorization"},
        AllowCredentials: true,
    })

    handler := c.Handler(mux)

    log.Println("Server started on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", handler))
}
