package main

import "github.com/siriphun/proc-finance/routes"

func main() {
	r := routes.SetupRouter()
	r.Run(":8081") // PROC RUN port 8081
}
