module backend-API

go 1.25.1

replace authmodule => ./authmodule

require (
	authmodule v1.0.0
	github.com/MarceloPetrucio/go-scalar-api-reference v0.0.0-20240521013641-ce5d2efe0e06
	github.com/go-playground/validator/v10 v10.27.0
	github.com/lib/pq v1.10.9
	golang.org/x/crypto v0.43.0
	nhooyr.io/websocket v1.8.10
)

require (
	github.com/gabriel-vasile/mimetype v1.4.8 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	github.com/stretchr/testify v1.11.1 // indirect
	golang.org/x/net v0.46.0 // indirect
	golang.org/x/sys v0.37.0 // indirect
	golang.org/x/text v0.30.0 // indirect
)
