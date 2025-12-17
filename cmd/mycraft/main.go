package main

import (
	"context"
	"log"
	"mycraft-api/internal/config"
	"mycraft-api/internal/db"
	"mycraft-api/internal/domain/laborcosts"
	"mycraft-api/internal/domain/parts"
	"mycraft-api/internal/domain/partsassembly"
	"mycraft-api/internal/domain/productassemblylabor"
	"mycraft-api/internal/domain/sumprices"
	"mycraft-api/internal/domain/task1"
	"mycraft-api/internal/domain/task2"
	"mycraft-api/internal/domain/task3"
	apphttp "mycraft-api/internal/http"
	"mycraft-api/internal/http/handlers"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()

	database := db.Open(cfg.DBDSN)
	defer database.Close()

	partsRepo := parts.NewRepository(database)
	partsService := parts.NewService(partsRepo)
	partsHandler := handlers.NewPartsHandlers(partsService)

	laborcostsRepo := laborcosts.NewRepository(database)
	laborcostsService := laborcosts.NewService(laborcostsRepo)
	laborcostsHandler := handlers.NewLaborcostsHandlers(laborcostsService)

	partsassemblyRepo := partsassembly.NewRepository(database)
	partsassemblyService := partsassembly.NewService(partsassemblyRepo)
	partsassemblyHandler := handlers.NewPartsassemblyHandler(partsassemblyService)

	sumpricesRepo := sumprices.NewRepository(database)
	sumpricesService := sumprices.NewService(sumpricesRepo)
	sumpricesHandler := handlers.NewSumpricesHandlers(sumpricesService)

	productAssemblyLaborRepo := productassemblylabor.NewRepository(database)
	productAssemblyLaborService := productassemblylabor.NewService(productAssemblyLaborRepo)
	productAssemblyLaborHandler := handlers.NewProductAssemblyLaborHandler(productAssemblyLaborService)

	task1Repo := task1.NewRepository(database)
	task1Service := task1.NewService(task1Repo)
	task1Handler := handlers.NewTask1Handler(task1Service)

	task2Repo := task2.NewRepository(database)
	task2Service := task2.NewService(task2Repo)
	task2Handler := handlers.NewTask2Handler(task2Service)

	task3Repo := task3.NewRepository(database)
	task3Service := task3.NewService(task3Repo)
	task3Handler := handlers.NewTask3Handler(task3Service)

	router := apphttp.NewRouter(partsHandler, laborcostsHandler, partsassemblyHandler, sumpricesHandler, productAssemblyLaborHandler, task1Handler, task2Handler, task3Handler)

	srv := &http.Server{
		Addr:         cfg.Addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on %s", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
