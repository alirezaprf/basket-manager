package configs

import "os"

var JWT_SECRET = []byte(os.Getenv("BASKET_JWT_SECRET"))