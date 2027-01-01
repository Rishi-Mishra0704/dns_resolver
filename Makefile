NAME ?= www.github.com

.PHONY: run test fuzz build tidy serve

run:
	go run . $(NAME)

test:
	go test ./...

fuzz:
	go test ./dns -fuzz=FuzzParse -fuzztime=30s

build:
	go build -o resolver.exe .

tidy:
	go mod tidy

serve:
	go run . serve 