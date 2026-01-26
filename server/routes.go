package server

import (
	pb "optimized-octo-eureka/google_transit"

	"github.com/gin-gonic/gin"
)

func addProtobufRoutes(r *gin.Engine, routeMenuData []*pb.RouteItem, routeData map[string][]*pb.RouteDetail, tripData map[string]*pb.RouteDetail) {
	r.GET("/routes", handleRouteMenuData(routeMenuData))
	r.GET("/routes/all", handleAllRoutes(routeData))
	r.GET("/routes/:route_id", handleRouteById(routeData))
	r.GET("/trips/:trip_id", handleTripDataById(tripData))

	r.GET("/alerts", HandleAlert)
	r.GET("/tripupdates", HandleTripUpdate)
	r.GET("/vehiclepositions", HandleVehiclePosition)
}
