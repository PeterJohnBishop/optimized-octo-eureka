import csv
import gtfs_pb2

INPUT_FILE = 'routes.txt'
OUTPUT_FILE = 'routes_only.pb'

def main():
    print(f"Reading {INPUT_FILE}...")
    
    collection = gtfs_pb2.RouteItemCollection()

    with open(INPUT_FILE, 'r', encoding='utf-8-sig') as f:
        reader = csv.DictReader(f)
        
        count = 0
        for row in reader:
            view = collection.routes.add()
            
            view.route_id = row['route_id']
            view.route_short_name = row.get('route_short_name', '')
            view.route_long_name = row.get('route_long_name', '')
            
            view.route_color = row.get('route_color', 'FFFFFF') 
            view.route_text_color = row.get('route_text_color', '000000')
            view.route_type = int(row.get('route_type') or 0)            
            count += 1

    print(f"Serialized {count} routes.")
    
    print(f"Writing to {OUTPUT_FILE}...")
    with open(OUTPUT_FILE, 'wb') as f:
        f.write(collection.SerializeToString())
    
    print("Success!")

if __name__ == "__main__":
    main()