// leak-demo — вспомогательный модуль для демонстрации динамического анализа
// горутинных утечек с помощью go tool pprof.
//
// Запуск:
//
//	go run ./cmd/leak-demo
//
// Затем в другом терминале:
//
//	# вызвать утечку несколько раз
//	for i in $(seq 1 10); do curl -s http://localhost:6060/leak; done
//
//	# посмотреть профиль горутин
//	curl -s "http://localhost:6060/debug/pprof/goroutine?debug=1"
package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof" // регистрирует /debug/pprof/* эндпоинты
	"runtime"
	"time"
)

// leakyHandler запускает горутину, заблокированную на чтении из канала,
// который никогда не закрывается. Каждый запрос к /leak создаёт одну такую
// горутину — намеренная утечка для демонстрации pprof.
func leakyHandler(w http.ResponseWriter, r *http.Request) {
	go func() {
		ch := make(chan struct{})
		<-ch // блокируется навсегда, горутина никогда не завершится
	}()
	fmt.Fprintf(w, "handled; goroutines now: %d\n", runtime.NumGoroutine())
}

func main() {
	http.HandleFunc("/leak", leakyHandler)
	// /debug/pprof/* подключён автоматически через импорт net/http/pprof

	go func() {
		for {
			time.Sleep(2 * time.Second)
			fmt.Printf("[monitor] goroutines: %d\n", runtime.NumGoroutine())
		}
	}()

	fmt.Println("leak-demo listening on :6060")
	fmt.Println("  GET /leak                          — создаёт горутинную утечку")
	fmt.Println("  GET /debug/pprof/goroutine?debug=1 — профиль всех горутин")
	if err := http.ListenAndServe(":6060", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}
