package handlers

import (
	"net/http"
	"shoplist/db"
	"shoplist/models"
	"strconv"

	"github.com/labstack/echo/v4"
)

func default_error(c echo.Context) error {
	return c.String(http.StatusInternalServerError, "Something went wrong")
}

// BasketRouter os responsible to bind everey api endpoint related to /basket
func BasketRouter(router *echo.Echo) {
	router.GET("/basket/", get_baskets)         // returns a list of baskets
	router.POST("/basket/", create_basket)      // creates a new basket
	router.PATCH("/basket/:id", update_basket)  // updates the given basket
	router.GET("/basket/:id", get_my_basket)    // reutrns the given basket
	router.DELETE("/basket/:id", delete_basket) //deletes the given backset
}

func get_baskets(c echo.Context) error {
	baskets, err := db.GetBaskets()
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, baskets)

}
func create_basket(c echo.Context) error {

	b := models.Basket{}

	c.Bind(&b)

	err := db.CreateBasket(&b)
	if err != nil {
		return default_error(c)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"id": b.ID,
	})

}
func update_basket(c echo.Context) error {
	id := c.Param("id")
	id = id + id
	return default_error(c)
}
func get_my_basket(c echo.Context) error {
	id := c.Param("id")
	id = id + id
	return default_error(c)
}
func delete_basket(c echo.Context) error {
	id_param := c.Param("id")
	id, err := strconv.ParseUint(id_param, 10, 64)

	if err != nil{
		return c.String(http.StatusBadRequest , "Param Id is missing/invalid")
	}
	b := models.Basket{
		ID: uint(id),
	}
	deleted , err := db.DeleteBasket(&b)
	if err != nil {
		return default_error(c)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"id": id,
		"deleted" : deleted,
	})
}
