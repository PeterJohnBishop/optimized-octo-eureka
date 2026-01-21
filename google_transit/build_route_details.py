import csv
import polyline  
import gtfs_pb2  
from collections import defaultdict

FILES = {
    'shapes': 'shapes.txt',
    'trips': 'trips.txt',
    'routes': 'routes.txt',
    'stops': 'stops.txt',
    'stop_times': 'stop_times.txt'
}
OUTPUT_FILE = 'route_details.pb'

def read_csv(filename):
    print(f"Reading {filename}...")
    with open(filename, 'r', encoding='utf-8-sig') as f:
        reader = csv.DictReader(f)
        return list(reader)

def main():
    print("Processing Shapes")
    
    raw_shapes = defaultdict(list)
    
    for row in read_csv(FILES['shapes']):
        s_id = row['shape_id']
        lat = float(row['shape_pt_lat'])
        lon = float(row['shape_pt_lon'])
        seq = int(row['shape_pt_sequence'])
        
        raw_shapes[s_id].append((seq, lat, lon))

    encoded_shapes = {}
    
    for s_id, points in raw_shapes.items():
        points.sort(key=lambda x: x[0])
        coords = [(p[1], p[2]) for p in points]
        encoded_shapes[s_id] = polyline.encode(coords)

    print(f"   > Compressed {len(encoded_shapes)} unique shapes.")
    
    print("Mapping Trips to Shapes")
    
    shape_to_trip = {}
    shape_to_route = {}
    trip_headsigns = {}

    trips_data = read_csv(FILES['trips'])
    for row in trips_data:
        s_id = row['shape_id']
        t_id = row['trip_id']
        r_id = row['route_id']
        
        if s_id not in shape_to_trip and s_id in encoded_shapes:
            shape_to_trip[s_id] = t_id
            shape_to_route[s_id] = r_id
            trip_headsigns[t_id] = row.get('trip_headsign', '')

    relevant_trip_ids = set(shape_to_trip.values())

  
    print("Adding Route Data")
    routes_lookup = {row['route_id']: row for row in read_csv(FILES['routes'])}

    print("Adding Stop Data")
    stops_lookup = {}
    for row in read_csv(FILES['stops']):
        s = gtfs_pb2.Stop()
        s.stop_id = row['stop_id']
        s.stop_name = row['stop_name']
        s.stop_lat = float(row['stop_lat'])
        s.stop_lon = float(row['stop_lon'])
        stops_lookup[row['stop_id']] = s

    print("Linking Stops to Shapes")
    
    trip_stops = defaultdict(list)
    
    stop_times_rows = read_csv(FILES['stop_times'])
    
    stop_times_rows.sort(key=lambda x: (x['trip_id'], int(x['stop_sequence'])))

    for row in stop_times_rows:
        t_id = row['trip_id']
        if t_id in relevant_trip_ids:
            s_id = row['stop_id']
            if s_id in stops_lookup:
                stop_msg = stops_lookup[s_id]
                trip_stops[t_id].append(stop_msg)

    print("Generating PB")
    
    collection = gtfs_pb2.RouteDetailCollection() 

    for shape_id, polyline_str in encoded_shapes.items():
        trip_id = shape_to_trip.get(shape_id)
        route_id = shape_to_route.get(shape_id)
        
        if not trip_id or not route_id:
            continue

        route_info = routes_lookup.get(route_id, {})

        detail = collection.details.add()
        
        detail.route_id = route_id
        detail.trip_id = trip_id
        detail.shape_id = shape_id
        
        detail.route_short_name = route_info.get('route_short_name', '')
        detail.route_long_name = route_info.get('route_long_name', '')
        detail.route_color = route_info.get('route_color', '000000') # Default black
        detail.route_text_color = route_info.get('route_text_color', 'FFFFFF')
        detail.trip_headsign = trip_headsigns.get(trip_id, '')

        detail.encoded_polyline = polyline_str

        if trip_id in trip_stops:
            detail.stops.extend(trip_stops[trip_id])

    print(f"Writing {len(collection.details)} route variations to {OUTPUT_FILE}...")
    with open(OUTPUT_FILE, 'wb') as f:
        f.write(collection.SerializeToString())
    
    print("Success!")

if __name__ == "__main__":
    main()