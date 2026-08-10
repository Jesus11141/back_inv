package main

import (
	client_notification_handler "electrodocs/cmds/server/handlers/client_notification"
	clientes_handler "electrodocs/cmds/server/handlers/clientes"
	governmentnotification "electrodocs/cmds/server/handlers/government_notification"
	invoice_handler "electrodocs/cmds/server/handlers/invoice"
	signing_handler "electrodocs/cmds/server/handlers/signing"
	subscription_handler "electrodocs/cmds/server/handlers/subscription"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/cors"

	"electrodocs/internal/shared/auth"
	"electrodocs/internal/shared/database"
	"electrodocs/internal/shared/middleware"
	"electrodocs/internal/shared/users"
	inventarioAdapters "electrodocs/internal/inventario/adapters"
	inventarioService "electrodocs/internal/inventario/service"
	cajaAdapters "electrodocs/internal/caja/adapters"
	cajaService "electrodocs/internal/caja/service"
	cajaHandlers "electrodocs/internal/caja/handlers"
	ventasAdapters "electrodocs/internal/ventas/adapters"
	ventasService "electrodocs/internal/ventas/service"
	ventasHandlers "electrodocs/internal/ventas/handlers"
	subscription_adapters "electrodocs/internal/subscription/adapters"
	subscription_service "electrodocs/internal/subscription/app/service"
	inventarioHandlers "electrodocs/internal/inventario/handlers"
	reportesHandlers "electrodocs/internal/reportes/handlers"
)

// Add this helper function for OPTIONS handling
func handleOptions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.WriteHeader(http.StatusOK)
}

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  Warning: Error loading .env file:", err)
		log.Println("Continuing with environment variables from system")
	} else {
		log.Println("✅ Successfully loaded .env file")
	}

	// ============================================
	// DATABASE CONNECTION
	// ============================================
	db, err := initializeDatabase()
	if err != nil {
		log.Fatalf("❌ Failed to initialize database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("⚠️  Error closing database: %v", err)
		}
	}()
	log.Println("✅ PostgreSQL connection established")

	// ============================================
	// DEPENDENCY INJECTION - Repositories
	// ============================================
	productoRepo := inventarioAdapters.NewPostgresProductoRepository(db)
	inventarioRepo := inventarioAdapters.NewPostgresInventarioRepository(db)
	cajaRepo := cajaAdapters.NewPostgresCajaRepository(db)
	ventaRepo := ventasAdapters.NewPostgresVentaRepository(db)
	log.Println("✅ Repositories initialized")

	// ============================================
	// DEPENDENCY INJECTION - Services
	// ============================================
	inventarioSvc := inventarioService.NewInventarioService(productoRepo, inventarioRepo)
	cajaSvc := cajaService.NewCajaService(cajaRepo)
	ventaSvc := ventasService.NewVentaService(ventaRepo, inventarioRepo, cajaRepo, db)
	log.Println("✅ Business services initialized")

	// ============================================
	// HTTP HANDLERS - Auth
	// ============================================
	loginHandler := auth.NewLoginHandler(db)
	userHandler := users.NewUserHandler(db)

	// ============================================
	// HTTP HANDLERS - Legacy modules
	// ============================================
	companyRepo := subscription_adapters.NewPostgresCompanyRepository(db)
	emailSvc := subscription_adapters.NewInMemoryEmailAdapter()
	companySvc := subscription_service.NewCompanyService(companyRepo, emailSvc)
	signingHandler := signing_handler.NewSigningHandler()
	subscriptionHandler := subscription_handler.NewSubscriptionHandler(companySvc)
	invoiceHandler := invoice_handler.NewInvoiceHandlerWithDB(db)
	clientNotificationHandler := client_notification_handler.NewClientNotificationHandler()
	notificationHandler := governmentnotification.NewGovernmentHandlerWithDB(companyRepo, db)
	clientesHandler := clientes_handler.NewClientesHandler(db)

	// ============================================
	// HTTP HANDLERS - New modules
	// ============================================
	cajaHandler := cajaHandlers.NewCajaHandler(cajaSvc)
	ventaHandler := ventasHandlers.NewVentaHandler(ventaSvc)
	inventarioHandler := inventarioHandlers.NewInventarioHandler(inventarioSvc)
	reportesHandler := reportesHandlers.NewReportesHandler(db)
	log.Println("✅ HTTP handlers initialized")

	// ============================================
	// ROUTER SETUP
	// ============================================
	mux := http.NewServeMux()

	// Wrapper para validar métodos HTTP
	postOnly := func(handler http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}
			handler(w, r)
		}
	}

	// Auth routes
	mux.HandleFunc("/api/auth/login", postOnly(loginHandler.Login))
	mux.HandleFunc("/api/companies/sync", postOnly(subscriptionHandler.CreateSubscription))
	mux.Handle("/api/users", middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			userHandler.GetUsers(w, r)
		} else if r.Method == http.MethodPost {
			userHandler.CreateUser(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	// Legacy routes - Facturación electrónica (Internal microservice)
	mux.Handle("/v1/signing", http.HandlerFunc(signingHandler.HandleSigning))
	mux.Handle("/v1/subscription", http.HandlerFunc(subscriptionHandler.CreateSubscription))
	mux.Handle("/v1/builder/invoice", http.HandlerFunc(invoiceHandler.GenerateInvoice))
	mux.Handle("/v1/notifier/government", http.HandlerFunc(notificationHandler.HandleGovernmentNotification))
	mux.Handle("/v1/notifier/client", http.HandlerFunc(clientNotificationHandler.NotifyClient))
	// Internal route for automatic client notification (no auth required for internal calls)
	mux.HandleFunc("/internal/notifier/client", clientNotificationHandler.NotifyClient)
	mux.Handle("/v1/clientes", middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			clientesHandler.GetClientes(w, r)
		} else if r.Method == http.MethodPost {
			clientesHandler.CreateCliente(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	// New routes - ERP modules (Inventario, Ventas, Caja) - Protected
	sucursalesHandler := inventarioHandlers.NewSucursalesHandler(db)
	mux.Handle("/api/inventario/productos", middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			inventarioHandler.GetProductos(w, r)
		} else if r.Method == http.MethodPost {
			inventarioHandler.CreateProducto(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/api/inventario/productos/", middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			inventarioHandler.UpdateProducto(w, r)
		} else if r.Method == http.MethodDelete {
			inventarioHandler.DeleteProducto(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/api/sucursales", middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			sucursalesHandler.GetSucursales(w, r)
		} else if r.Method == http.MethodPost {
			sucursalesHandler.CreateSucursal(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/api/sucursales/", middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			sucursalesHandler.UpdateSucursal(w, r)
		} else if r.Method == http.MethodDelete {
			sucursalesHandler.DeleteSucursal(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/api/caja/apertura", middleware.AuthMiddleware(http.HandlerFunc(cajaHandler.AbrirCaja)))
	mux.Handle("/api/caja/activa", middleware.AuthMiddleware(http.HandlerFunc(cajaHandler.GetCajaActiva)))
	mux.Handle("/api/ventas/realizar", middleware.AuthMiddleware(http.HandlerFunc(ventaHandler.RealizarVenta)))

	// Reportes routes (Protected)
	mux.Handle("/api/reportes/facturas", middleware.AuthMiddleware(http.HandlerFunc(reportesHandler.GetFacturasPorFecha)))
	mux.Handle("/api/reportes/factura", middleware.AuthMiddleware(http.HandlerFunc(reportesHandler.GetFacturaDetalle)))
	mux.Handle("/api/reportes/resumen", middleware.AuthMiddleware(http.HandlerFunc(reportesHandler.GetResumenDiario)))

	log.Println("✅ Routes configured")

	// Logging middleware
	loggingMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📥 Request: %s %s", r.Method, r.URL.Path)
		mux.ServeHTTP(w, r)
	})

	// CORS middleware
	handler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}).Handler(loggingMux)

	// ============================================
	// SERVER CONFIGURATION
	// ============================================
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("")
	log.Println("========================================")
	log.Printf("🚀 Server running on http://localhost:%s", port)
	log.Println("========================================")
	log.Println("")
	log.Println("Available endpoints:")
	log.Println("  Legacy (Facturación):")
	log.Println("    POST /v1/signing")
	log.Println("    POST /v1/builder/invoice")
	log.Println("    POST /v1/notifier/government")
	log.Println("")
	log.Println("  New (ERP):")
	log.Println("    POST /api/caja/apertura")
	log.Println("    GET  /api/caja/activa")
	log.Println("    POST /api/ventas/realizar")
	log.Println("")

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("❌ Server failed to start: %v", err)
	}
}

// ============================================
// HELPER FUNCTIONS
// ============================================

// initializeDatabase establece la conexión con PostgreSQL
func initializeDatabase() (*sql.DB, error) {
	db, err := database.NewPostgresDB()
	if err != nil {
		return nil, err
	}

	// Verificar conexión
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
