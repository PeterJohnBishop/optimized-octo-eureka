package main

import (
	"log"
	pb "optimized-octo-eureka/google_transit"
	"optimized-octo-eureka/server"
	"os"

	"google.golang.org/protobuf/proto"
)

var (
	routeMenuData   []*pb.RouteView
	RouteDetailData map[string][]*pb.RouteDetail
	tripDetailData  map[string]*pb.RouteDetail
)

func LoadMenuData(filepath string) {

	data, err := os.ReadFile(filepath)
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	collection := &pb.RouteViewCollection{}
	if err := proto.Unmarshal(data, collection); err != nil {
		log.Fatalf("Failed to parse: %v", err)
	}

	routeMenuData = collection.Routes

	log.Printf("Loaded %d routes for the main menu.\n", len(collection.Routes))
}

func LoadDetailData(filepath string) {

	data, err := os.ReadFile(filepath)
	if err != nil {
		log.Fatalf("Failed to read data file: %v", err)
	}

	collection := &pb.RouteDetailCollection{}
	if err := proto.Unmarshal(data, collection); err != nil {
		log.Fatalf("Failed to parse Protobuf: %v", err)
	}

	RouteDetailData = make(map[string][]*pb.RouteDetail)
	tripDetailData = make(map[string]*pb.RouteDetail)

	for _, detail := range collection.Details {
		RouteDetailData[detail.RouteId] = append(RouteDetailData[detail.RouteId], detail)

		tripDetailData[detail.TripId] = detail
	}

	log.Printf("Loaded %d route details into memory.\n", len(collection.Details))
}

func main() {
	log.Println("optimized-octo-eureka")
	LoadMenuData("./google_transit/routes_only.pb")
	LoadDetailData("./google_transit/route_details.pb")
	server.ServeGin(routeMenuData, RouteDetailData, tripDetailData)
}
