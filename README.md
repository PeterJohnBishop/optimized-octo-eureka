# optimized-octo-eureka

// generate python code from proto
protoc --python_out=. gtfs.proto

// generate go code from proto
protoc --go_out=. --go_opt=paths=source_relative gtfs.proto