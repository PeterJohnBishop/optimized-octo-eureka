package server

import (
	"fmt"
	"log"
	pb "optimized-octo-eureka/google_transit"
	"os"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func ServeGin(routeMenuData []*pb.RouteView, routeData map[string][]*pb.RouteDetail, tripData map[string]*pb.RouteDetail) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	addProtobufRoutes(r, routeMenuData, routeData, tripData)

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	log.Printf("Serving Gin at :%s", port)
	srv := fmt.Sprintf(":%s", port)
	r.Run(srv)
}
