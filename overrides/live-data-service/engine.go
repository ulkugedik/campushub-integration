package stream

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"time"
)

type Event struct {
	Timestamp string `json:"timestamp"`
	UserID    string `json:"userId"`
	EventID   string `json:"eventId"`
	Action    string `json:"action"`
}

// StartDataStream CSV'yi okur ve durdurulana kadar saniyede 'ratePerSecond' kadar veri pompalar
func StartDataStream(filepath string, ratePerSecond int, outChan chan<- Event, stopChan <-chan struct{}) {
	if ratePerSecond <= 0 {
		ratePerSecond = 25
	}

	file, err := os.Open(filepath)
	if err != nil {
		fmt.Printf("Hata: Veri dosyası açılamadı: %v\n", err)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	_, _ = reader.Read() // Başlık satırını atla

	delay := time.Second / time.Duration(ratePerSecond)
	ticker := time.NewTicker(delay)
	defer ticker.Stop()

	fmt.Printf("🚀 Veri akışı saniyede %d kayıt hızıyla başlatıldı...\n", ratePerSecond)

	for {
		select {
		case <-stopChan:
			fmt.Println("🛑 Veri akışı durduruldu.")
			return

		case <-ticker.C:
			record, err := reader.Read()
			if err == io.EOF {
				// Demo sırasında akış kesilmesin diye dosyanın başına dön
				_, _ = file.Seek(0, io.SeekStart)
				reader = csv.NewReader(file)
				_, _ = reader.Read() // Başlık satırını atla
				continue
			}
			if err != nil || len(record) < 4 {
				continue
			}

			event := Event{
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				UserID:    record[1],
				EventID:   record[2],
				Action:    record[3],
			}

			select {
			case outChan <- event:
			case <-stopChan:
				fmt.Println("🛑 Veri akışı durduruldu.")
				return
			}
		}
	}
}