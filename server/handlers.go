package server

import (
	"fmt"
	"net/http"
	pb "optimized-octo-eureka/google_transit"

	"github.com/gin-gonic/gin"
)

func handleRouteMenuData(routes []*pb.RouteItem) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, routes)
	}
}

func handleAllRoutes(routeData map[string][]*pb.RouteDetail) gin.HandlerFunc {
	return func(c *gin.Context) {
		data := routeData
		if data == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "No route data"})
		}
		c.JSON(http.StatusOK, data)
	}
}

func handleRouteById(routeData map[string][]*pb.RouteDetail) gin.HandlerFunc {
	return func(c *gin.Context) {
		routeID := c.Param("route_id")
		details, found := routeData[routeID]
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Route not found"})
			return
		}
		c.JSON(http.StatusOK, details)
	}
}

func handleTripDataById(tripdData map[string]*pb.RouteDetail) gin.HandlerFunc {
	return func(c *gin.Context) {
		tripID := c.Param("trip_id")
		detail, found := tripdData[tripID]
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Trip not found"})
			return
		}
		c.JSON(http.StatusOK, detail)
	}
}

// GET /vehiclepositions
func HandleVehiclePosition(c *gin.Context) {
	feed, err := FetchVehiclePosition()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Error fetching VehiclePositions: %v", err)})
		return
	}

	var results []VehiclePositionEntity

	for _, entity := range feed.Entity {
		if entity.Vehicle == nil {
			continue
		}

		v := entity.Vehicle

		results = append(results, VehiclePositionEntity{
			ID: entity.GetId(),
			Vehicle: VehiclePosition{
				Trip: TripDescriptor{
					TripID:               v.GetTrip().GetTripId(),
					RouteID:              v.GetTrip().GetRouteId(),
					DirectionID:          int(v.GetTrip().GetDirectionId()),
					ScheduleRelationship: int(v.GetTrip().GetScheduleRelationship()),
				},
				Vehicle: VehicleDescriptor{
					ID:    v.GetVehicle().GetId(),
					Label: v.GetVehicle().GetLabel(),
				},
				Position: GeoPosition{
					Latitude:  float64(v.GetPosition().GetLatitude()),
					Longitude: float64(v.GetPosition().GetLongitude()),
					Bearing:   float64(v.GetPosition().GetBearing()),
				},
				StopID:          v.GetStopId(),
				CurrentStatus:   int(v.GetCurrentStatus()),
				Timestamp:       int64(v.GetTimestamp()),
				OccupancyStatus: int(v.GetOccupancyStatus()),
			},
		})
	}

	c.JSON(http.StatusOK, results)
}

// GET /alerts
func HandleAlert(c *gin.Context) {
	feed, err := FetchAlerts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Error fetching Alerts: %v", err)})
		return
	}

	var results []AlertEntity

	for _, entity := range feed.Entity {
		if entity.Alert == nil {
			continue
		}

		var activePeriods []ActivePeriod
		for _, ap := range entity.Alert.ActivePeriod {
			activePeriods = append(activePeriods, ActivePeriod{
				Start: int64(ap.GetStart()),
				End:   int64(ap.GetEnd()),
			})
		}

		var informedEntities []InformedEntity
		for _, ie := range entity.Alert.InformedEntity {
			informedEntities = append(informedEntities, InformedEntity{
				AgencyID:  ie.GetAgencyId(),
				RouteID:   ie.GetRouteId(),
				RouteType: int(ie.GetRouteType()),
				StopID:    ie.GetStopId(),
			})
		}

		var headerTranslations []Translation
		if entity.Alert.HeaderText != nil {
			for _, t := range entity.Alert.HeaderText.Translation {
				headerTranslations = append(headerTranslations, Translation{
					Text:     t.GetText(),
					Language: t.GetLanguage(),
				})
			}
		}

		var descTranslations []Translation
		if entity.Alert.DescriptionText != nil {
			for _, t := range entity.Alert.DescriptionText.Translation {
				descTranslations = append(descTranslations, Translation{
					Text:     t.GetText(),
					Language: t.GetLanguage(),
				})
			}
		}

		results = append(results, AlertEntity{
			ID: entity.GetId(),
			Alert: Alert{
				ActivePeriod:    activePeriods,
				InformedEntity:  informedEntities,
				Cause:           int(entity.Alert.GetCause()),
				Effect:          int(entity.Alert.GetEffect()),
				HeaderText:      TranslatedString{Translation: headerTranslations},
				DescriptionText: TranslatedString{Translation: descTranslations},
			},
		})
	}

	c.JSON(http.StatusOK, results)
}

// GET /tripupdates
func HandleTripUpdate(c *gin.Context) {
	feed, err := FetchTripUpdates()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Error fetching TripUpdates: %v", err)})
		return
	}

	var results []TripUpdateEntity

	for _, entity := range feed.Entity {
		if entity.TripUpdate == nil {
			continue
		}

		tu := entity.TripUpdate

		// Map StopTimeUpdates
		var stopTimeUpdates []StopTimeUpdate
		for _, stu := range tu.StopTimeUpdate {
			stopTimeUpdates = append(stopTimeUpdates, StopTimeUpdate{
				StopSequence:         int(stu.GetStopSequence()),
				StopID:               stu.GetStopId(),
				Arrival:              StopTimeEvent{Time: int64(stu.GetArrival().GetTime())},
				Departure:            StopTimeEvent{Time: int64(stu.GetDeparture().GetTime())},
				ScheduleRelationship: int(stu.GetScheduleRelationship()),
			})
		}

		results = append(results, TripUpdateEntity{
			ID: entity.GetId(),
			TripUpdate: TripUpdate{
				Trip: TripDescriptor{
					TripID:               tu.GetTrip().GetTripId(),
					RouteID:              tu.GetTrip().GetRouteId(),
					DirectionID:          int(tu.GetTrip().GetDirectionId()),
					ScheduleRelationship: int(tu.GetTrip().GetScheduleRelationship()),
				},
				Vehicle: VehicleDescriptor{
					ID:    tu.GetVehicle().GetId(),
					Label: tu.GetVehicle().GetLabel(),
				},
				StopTimeUpdate: stopTimeUpdates,
				Timestamp:      int64(tu.GetTimestamp()),
			},
		})
	}

	c.JSON(http.StatusOK, results)
}
