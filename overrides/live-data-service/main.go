package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"campushub-live-data/internal/stream"
	"campushub-live-data/internal/ws"
)

type StartRequest struct {
	Rate int `json:"rate"`
}

var (
	streamMu  sync.Mutex
	isRunning bool
	stopChan  chan struct{}
)

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func startStream(rate int, eventChan chan stream.Event) bool {
	streamMu.Lock()
	defer streamMu.Unlock()

	if isRunning {
		return false
	}
	if rate <= 0 {
		rate = 25 // Varsayılan: 25 kayıt/sn
	}

	stopChan = make(chan struct{})
	isRunning = true
	go stream.StartDataStream("data/events_converted.csv", rate, eventChan, stopChan)
	return true
}

func stopStream() bool {
	streamMu.Lock()
	defer streamMu.Unlock()

	if !isRunning {
		return false
	}

	close(stopChan)
	isRunning = false
	return true
}

func main() {
	fmt.Println("CampusHub Live Data Service başlatılıyor...")

	eventChan := make(chan stream.Event, 256)

	// Kanaldan gelen olayları JSON'a çevirip internal/ws üzerinden tüm istemcilere yayınla
	go func() {
		for e := range eventChan {
			payload, err := json.Marshal(e)
			if err != nil {
				log.Printf("JSON serileştirme hatası: %v", err)
				continue
			}
			ws.BroadcastMessage(payload)
		}
	}()

	// 1. Sağlık Kontrolü (JSON Formatında)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"service": "live-data-service",
			"status":  "UP",
			"version": "1.0.0",
			"running": isRunning,
		})
	})

	// 2. WebSocket Bağlantı Noktası (internal/ws/server.go)
	http.HandleFunc("/ws", ws.ServeWS)

	// 3. Canlı Veri Akışını Başlat (POST /stream/start)
	http.HandleFunc("/stream/start", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		rate := 25
		var req StartRequest
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.Rate > 0 {
				rate = req.Rate
			}
		}

		started := startStream(rate, eventChan)
		w.Header().Set("Content-Type", "application/json")
		if !started {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status":  "ALREADY_RUNNING",
				"message": "Veri akışı zaten çalışıyor.",
			})
			return
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "STARTED",
			"rate":    rate,
			"message": fmt.Sprintf("Canlı akış saniyede %d olay hızıyla başlatıldı.", rate),
		})
	})

	// 4. Canlı Veri Akışını Durdur (POST /stream/stop)
	http.HandleFunc("/stream/stop", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		stopped := stopStream()
		w.Header().Set("Content-Type", "application/json")
		if !stopped {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status":  "ALREADY_STOPPED",
				"message": "Veri akışı zaten durdurulmuş durumda.",
			})
			return
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "STOPPED",
			"message": "Canlı veri akışı durduruldu.",
		})
	})

	port := ":8080"
	fmt.Printf("Sunucu %s portunda dinleniyor...\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Sunucu başlatılamadı: %v", err)
	}
}