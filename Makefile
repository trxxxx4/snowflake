include .env
export

generate:
	go run ./cmd/generator

proxy-run:
	go run ./cmd/proxy -backendsQty 3

runtime: build-backend
	@./bin/backend -port ":8001" -path="./data/items.json" & P1=$$!; \
	./bin/backend -port ":8002" -path="./data/items.json" & P2=$$!; \
	./bin/backend -port ":8003" -path="./data/items.json" & P3=$$!; \
	trap 'kill $$P1 $$P2 $$P3 2>/dev/null' EXIT INT TERM; \
	wait

build-backend:
	go build -o ./bin/backend ./cmd/backend


start-backend-1:
	go run ./cmd/backend -port ":8001" -path="./data/items.json"

start-backend-2:
	go run ./cmd/backend -port ":8002" -path="./data/items.json"

start-backend-3:
	go run ./cmd/backend -port ":8003" -path="./data/items.json"
