package main

import (
	//"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	_ "github.com/ClickHouse/clickhouse-go"
	"github.com/Nerzal/gocloak/v13"
)

type ReportData struct {
	ID              uint32  `json:"id"`
	UserID          uint32  `json:"user_id"`
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	Age             uint32  `json:"age"`
	Gender          string  `json:"gender"`
	Country         string  `json:"country"`
	Address         string  `json:"address"`
	Phone           string  `json:"phone"`
	ProsthesisType  string  `json:"prosthesis_type"`
	MuscleGroup     string  `json:"muscle_group"`
	SignalFrequency uint32  `json:"signal_frequency"`
	SignalDuration  uint32  `json:"signal_duration"`
	SignalAmplitude float64 `json:"signal_amplitude"`
	SignalTime      string  `json:"signal_time"`
}

type app struct {
	keycloak *gocloak.GoCloak
	chDB     *sql.DB
	realm    string
	clientID string
	clientSecret string
}

// JWTHeader представляет структуру заголовка JWT
type JWTHeader struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ"`
	KeyID     string `json:"kid"`
}

// JWTPayload представляет структуру полезной нагрузки JWT
type JWTPayload struct {
	Exp               int64  `json:"exp"`
	Iat               int64  `json:"iat"`
	AuthTime          int64  `json:"auth_time"`
	JTI               string `json:"jti"`
	Iss               string `json:"iss"`
	Sub               string `json:"sub"`
	Typ               string `json:"typ"`
	AZP               string `json:"azp"`
	Nonce             string `json:"nonce"`
	SessionState      string `json:"session_state"`
	ACR               string `json:"acr"`
	AllowedOrigins    []string `json:"allowed-origins"`
	RealmAccess       struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
	Scope           string `json:"scope"`
	SID             string `json:"sid"`
	EmailVerified   bool   `json:"email_verified"`
	Name            string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
	GivenName       string `json:"given_name"`
	FamilyName      string `json:"family_name"`
	Email           string `json:"email"`
}

// ParseJWT парсит JWT токен и возвращает заголовок и полезную нагрузку
func ParseJWT(token string) (*JWTHeader, *JWTPayload, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, nil, fmt.Errorf("неверный формат токена")
	}

	// Декодируем заголовок
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, nil, fmt.Errorf("ошибка декодирования заголовка: %v", err)
	}

	var header JWTHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, nil, fmt.Errorf("ошибка парсинга заголовка: %v", err)
	}

	// Декодируем полезную нагрузку
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, nil, fmt.Errorf("ошибка декодирования payload: %v", err)
	}

	var payload JWTPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return nil, nil, fmt.Errorf("ошибка парсинга payload: %v", err)
	}

	return &header, &payload, nil
}

func main() {
	// Инициализация Keycloak
	keycloakClient := gocloak.NewClient("http://127.0.0.1:8080") // Замените на URL вашего Keycloak
	realm := "reports-realm"
	clientID := "reports-api"
	clientSecret := "oNwoLQdvJAvRcL89SydqCWCe5ry1jMgq"

	// Подключение к ClickHouse
	connStr := "tcp://localhost:9431?database=default&username=default"
	chDB, err := sql.Open("clickhouse", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer chDB.Close()

	app := &app{
		keycloak: keycloakClient,
		chDB:     chDB,
		realm:    realm,
		clientID: clientID,
		clientSecret: clientSecret,
	}

//http.HandleFunc("/reports", app.reportsHandler)
http.HandleFunc("/reports", corsMiddleware(app.reportsHandler))
	log.Println("Server started on :8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}

// corsMiddleware добавляет CORS заголовки ко всем ответам
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Устанавливаем CORS заголовки
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Если это OPTIONS запрос, просто возвращаем успешный статус
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Вызываем следующий обработчик
		next(w, r)
	}
}


func (a *app) reportsHandler(w http.ResponseWriter, r *http.Request) {
	// Разрешаем только GET и OPTIONS методы
	if r.Method != "GET" && r.Method != "OPTIONS" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// OPTIONS уже обработан в middleware, поэтому здесь только GET
	if r.Method == "GET" {
		a.handleGetReports(w, r)
	}
}

func (a *app) handleGetReports(w http.ResponseWriter, r *http.Request) {
	
	fmt.Println(r)
	// Проверка аутентификации
	token := extractToken(r)
	fmt.Println(token)
	if token == "" {
		http.Error(w, "Missing authorization header", http.StatusUnauthorized)
		fmt.Println("Missing authorization header")

		return
	}
	
	

	// Верификация токена
	// ctx := context.Background()
	// userInfo, err := a.keycloak.GetUserInfo(ctx, token, a.realm)
	// if err != nil {
	// 	http.Error(w, "Invalid token", http.StatusUnauthorized)
	// 	fmt.Println("Invalid token", err)

	// 	return
	// }
	
	_, payload, err := ParseJWT(token)
	if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	// Получение имени пользователя из Keycloak
	username := payload.Email
	fmt.Println(payload.Email)

	// Выполнение запроса к ClickHouse
	query := `
		SELECT id, user_id, name, email, age, gender, country, address, phone,
		       prosthesis_type, muscle_group, signal_frequency, signal_duration,
		       signal_amplitude, signal_time
		FROM reports_data 
		WHERE email = ?`
	rows, err := a.chDB.Query(query, username)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var reports []ReportData
	for rows.Next() {
		var rd ReportData
		err := rows.Scan(
			&rd.ID, &rd.UserID, &rd.Name, &rd.Email, &rd.Age, &rd.Gender,
			&rd.Country, &rd.Address, &rd.Phone, &rd.ProsthesisType,
			&rd.MuscleGroup, &rd.SignalFrequency, &rd.SignalDuration,
			&rd.SignalAmplitude, &rd.SignalTime,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		reports = append(reports, rd)
	}

	// Отправка результата
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reports)
}

func extractToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	//fmt.Println("AH", authHeader)
	if authHeader == "" {
		return ""
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return ""
	}

	return parts[1]
}
