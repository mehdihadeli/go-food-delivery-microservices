module github.com/mehdihadeli/go-food-delivery-microservices/internal/contracts

go 1.27.4

replace github.com/mehdihadeli/go-food-delivery-microservices/internal/platform => ../platform/

require (
	github.com/mehdihadeli/go-food-delivery-microservices/internal/platform v0.0.0-00010101000000-000000000000
	github.com/satori/go.uuid v1.2.0
)

require (
	github.com/goccy/go-json v0.12.0 // indirect
	github.com/iancoleman/strcase v0.3.0 // indirect
	gopkg.in/check.v1 v1.0.0-20201130134442-10cb98267c6c // indirect
)
