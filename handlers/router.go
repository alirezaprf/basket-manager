package handlers

import (
	"github.com/labstack/echo/v4"
)

func ServerStart() {
	router := echo.New()

	BasketRouter(router)

	// router.Run("localhost:8080")
	router.Start("0.0.0.0:1323")
}
