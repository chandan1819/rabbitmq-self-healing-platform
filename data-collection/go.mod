module github.com/rabbitmq-anomaly-detection/data-collection

go 1.21

require (
	github.com/fsnotify/fsnotify v1.7.0
	github.com/gorilla/mux v1.8.0
	github.com/rabbitmq-anomaly-detection/common v0.0.0
	github.com/segmentio/kafka-go v0.4.47
)

replace github.com/rabbitmq-anomaly-detection/common => ../common