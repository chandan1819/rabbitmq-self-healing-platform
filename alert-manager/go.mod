module github.com/rabbitmq-anomaly-detection/alert-manager

go 1.21

require (
	github.com/gorilla/mux v1.8.0
	github.com/slack-go/slack v0.12.3
	gopkg.in/gomail.v2 v2.0.0-20160411212932-81ebce5c23df
	github.com/stretchr/testify v1.8.4
	github.com/rabbitmq-anomaly-detection/common v0.0.0
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/gorilla/websocket v1.4.2 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	gopkg.in/alexcesaro/quotedprintable.v3 v3.0.0-20150716171945-2caba252f4dc // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/rabbitmq-anomaly-detection/common => ../common