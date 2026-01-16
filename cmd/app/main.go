package main

import (
	"context"
	"employee-manager-go/internal/handlers"
	"employee-manager-go/internal/middleware"
	"employee-manager-go/internal/repositories"
	"employee-manager-go/internal/services"
	"employee-manager-go/pkg/database"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"
)

func main() {
	dsn := "root:Aa@123456@tcp(127.0.0.1:3306)/employee_go"
	db, err := database.ConnectDB(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Repository
	empRepo := repositories.NewEmployeeRepository(db)

	// Service
	empService := services.NewEmployeeService(empRepo)

	// Handler
	empHandler := handlers.NewEmployeeHandler(empService)

	mux := http.NewServeMux()

	mux.HandleFunc("/employees", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			empHandler.Create(w, r)
		case http.MethodGet:
			empHandler.List(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/employees/", func(w http.ResponseWriter, r *http.Request) {
		pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(pathParts) < 2 {
			http.Error(w, "Missing employee ID", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			empHandler.GetDetail(w, r)
		case http.MethodPut:
			empHandler.Update(w, r)
		case http.MethodDelete:
			empHandler.Delete(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/employees/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			empHandler.Search(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/employees/export", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			empHandler.Export(w, r)
		}
	})

	// Repository
	deptRepo := repositories.NewDepartmentRepository(db)

	// Service
	deptService := services.NewDepartmentService(deptRepo)

	// Handler
	deptHandler := handlers.NewDepartmentHandler(deptService)

	// Route cho Department
	mux.HandleFunc("/departments", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			deptHandler.Create(w, r)
		} else if r.Method == http.MethodGet {
			deptHandler.List(w, r)
		}
	})

	mux.HandleFunc("/departments/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/employees") && r.Method == http.MethodGet {
			deptHandler.ListEmployees(w, r)
		}
	})

	var handler http.Handler = mux
	handler = middleware.Logging(handler)
	handler = middleware.BasicAuth(handler)
	handler = middleware.Recover(handler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	go func() {
		log.Println("Server starting on :8080...")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
	log.Println("Server exited properly")
}
