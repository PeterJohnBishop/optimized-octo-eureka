package main

import (
	"log"
	pb "optimized-octo-eureka/google_transit"
	"os"

	"google.golang.org/protobuf/proto"
)

var (
	RouteCache map[string][]*pb.RouteDetail
	TripCache  map[string]*pb.RouteDetail
)

func LoadData(filepath string) {

	data, err := os.ReadFile(filepath)
	if err != nil {
		log.Fatalf("Failed to read data file: %v", err)
	}

	collection := &pb.RouteDetailCollection{}
	if err := proto.Unmarshal(data, collection); err != nil {
		log.Fatalf("Failed to parse Protobuf: %v", err)
	}

	RouteCache = make(map[string][]*pb.RouteDetail)
	TripCache = make(map[string]*pb.RouteDetail)

	for _, detail := range collection.Details {
		RouteCache[detail.RouteId] = append(RouteCache[detail.RouteId], detail)

		TripCache[detail.TripId] = detail
	}

	log.Printf("Loaded %d route details into memory.\n", len(collection.Details))
}

func main() {
	log.Println("optimized-octo-eureka")
	LoadData("optimized-octo-eureka/google_transit/route_details.pb")
}
