package api

import (
	"app/log"
	"encoding/json"
	"net/http"
	"strings"
)

// The `HelloMessage` function is a method of the `Server` struct in the `api` package. It is used to
// handle HTTP requests to a specific endpoint.
func (s *Server) HelloMessage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Hello api of MYbitly"})
}

// The `PostShorten` function in the provided code snippet is a method of the `Server` struct in the
// `api` package. It is used to handle HTTP POST requests to a specific endpoint ("/shorten").
func (s *Server) PostShorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Error("[POST] (/shorten) Использован не тот метод запроса")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Error(`[POST] (/shorten) "В body запроса не было передана ссылка на ресурс или была передана неправильно"`)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid Json"})
		return
	}
	SC, err := s.Manager.AddURL(req.URL)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Error(`[POST] (/shorten) "` + err.Error() + `"`)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusOK)
	log.Info(`[POST] (\shorten) "Короткая ссылка создана"`)
	json.NewEncoder(w).Encode(map[string]string{"short_url": SC})
}

// The `GetShortCode` function in the provided code snippet is a method of the `Server` struct in the
// `api` package. It is used to handle HTTP GET requests to a specific endpoint ("/{short_code}").
func (s *Server) GetShortCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		log.Error(`[GET] (/{short_code}) "Использован не тот метод запроса"`)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	SC := strings.Split(r.URL.Path, "/")
	if len(SC) == 1 {
		w.WriteHeader(http.StatusBadRequest)
		log.Error(`[GET] (/{short_code}) "В body запроса не было передана ссылка на ресурс или была передана неправильно"`)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid URL"})
		return
	}
	OURL, err := s.Manager.FindByShortCode(SC[1])
	s.Manager.IncreaseClicks(SC[1])
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Error(`[GET] (/{short_code}) "` + err.Error() + `"`)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	log.Info(`[GET] (/{short_code}) "Пользователь успешно перенаправлен"`)
	http.Redirect(w, r, (*OURL).OriginalUrl, http.StatusFound)
}

// The `GetStatsByShortCode` function is a method of the `Server` struct in the `api` package. It is
// used to handle HTTP GET requests to a specific endpoint ("/stats/{short_code}").
func (s *Server) GetStatsByShortCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		log.Error(`[GET] (/stats/{short_code}) "Использован не тот метод запроса"`)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	SC := strings.Split(r.URL.Path, "/")
	if len(SC) == 1 {
		w.WriteHeader(http.StatusBadRequest)
		log.Error(`[GET] (/stats/{short_code}) "В body запроса не было передана ссылка на ресурс или была передана неправильно"`)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid URL"})
		return
	}
	OURL, err := s.Manager.FindByShortCode(SC[2])
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Error(`[GET] (/stats/{short_code}) "` + err.Error() + `"`)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusOK)
	log.Info(`[GET] (/stats/{short_code}) "Статистика успешно отправлена"`)
	json.NewEncoder(w).Encode(OURL)
}
