package handlers

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func NewRouter() *echo.Echo {
	router := echo.New()
	router.Use(middleware.BodyLimit("64K"))

	AuthRouter(router)
	BasketRouter(router)

	return router
}

func ServerStart() {
	router := NewRouter()
	router.Logger.Fatal(router.Start("127.0.0.1:1323"))
}
