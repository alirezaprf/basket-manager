package main

import (
	"shoplist/db"
	"shoplist/handlers"
)

func main() {

	db.Init()
	// for i := 0; i < 10; i++ {
	// 	db.CreateBasket(&models.Basket{Data: "data_" + strconv.Itoa(i), State: false})
	// }
	// fmt.Println("Get")
	// fmt.Println("--------------------------------------")
	// baskets, _ := db.GetBaskets()
	// for _, b := range baskets {
	// 	fmt.Printf("%+v\n", b)
	// }
	// fmt.Println("--------------------------------------")

	handlers.ServerStart()
}
