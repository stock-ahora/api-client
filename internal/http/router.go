package httpserver

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/stock-ahora/api-stock/internal/http/handlers"
	"github.com/stock-ahora/api-stock/internal/service/ETL_service"
	"github.com/streadway/amqp"
	"gorm.io/gorm"
)

const HealthPath = "/api/v1" + "/health"

func NewRouter(dbTransactional *gorm.DB, dbEtl *gorm.DB, connMQ *amqp.Connection, channel *amqp.Channel, urlConnectionMQ string) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)
	h := handlers.NewStatusHandler()

	_ = ETL_service.NewEtlService(dbTransactional, dbEtl)

	initHealthRoutes(r, h)

	return r
}

func initHealthRoutes(r *chi.Mux, h *handlers.StatusHandler) {
	r.Get(HealthPath, func(w http.ResponseWriter, r *http.Request) {
		h.Health(w)
	})
}

//func initTestGateway(r *chi.Mux, handler handlers.StatusHandler) {
//	r.Get("/test-gateway", func(w http.ResponseWriter, r *http.Request) {
//		if CheckNATGateway() {
//			w.WriteHeader(http.StatusOK)
//			w.Write([]byte("NAT Gateway is working"))
//		} else {
//			w.WriteHeader(http.StatusServiceUnavailable)
//			w.Write([]byte("NAT Gateway is not working"))
//		}
//	})
//}

// /test-gateway
func initRequestRoutes() {

}

//func configListener(connMQ *amqp.Connection, ch *amqp.Channel, requestService request.RequestService, urlConnectionMQ string) {
//	go func() {
//		listener := consumer.NewListener(connMQ, ch, "service.queue", requestService, 5, urlConnectionMQ)
//
//		if err := listener.SetupListener([]string{eventservice.RequestTopic}); err != nil {
//			log.Fatalf("❌ Error en setup listener: %v", err)
//		}
//
//		if err := listener.StartListening(); err != nil {
//			log.Fatalf("❌ Error en listener: %v", err)
//		}
//	}()
//}

func CheckNATGateway() bool {
	client := http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get("https://www.google.com")
	if err != nil {
		log.Printf("❌ Error al conectar con Google (NAT Gateway puede estar fallando): %v", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("✅ NAT Gateway funcionando correctamente, conexión a Google exitosa")
		return true
	}

	log.Printf("❌ Error al conectar con Google, código de estado HTTP: %d", resp.StatusCode)
	return false
}
