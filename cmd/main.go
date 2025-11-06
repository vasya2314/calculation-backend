package main

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/vasya2314/calculation-backend/internal/calculationService"
	"github.com/vasya2314/calculation-backend/internal/db"
	"github.com/vasya2314/calculation-backend/internal/handlers"
	"log"
)

func main() {
	database, err := db.InitDB()

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	e := echo.New()

	calcRepo := calculationService.NewCalculationRepository(database)
	calcService := calculationService.NewCalculationService(calcRepo)
	calcHandler := handlers.NewCalculationHandler(calcService)

	e.Use(middleware.CORS())
	e.Use(middleware.Logger())

	e.GET("/calculations", calcHandler.GetCalculations)
	e.POST("/calculations", calcHandler.PostCalculations)
	e.PATCH("/calculations/:id", calcHandler.PatchCalculations)
	e.DELETE("/calculations/:id", calcHandler.DeleteCalculations)

	err = e.Start("localhost:8080")

	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
