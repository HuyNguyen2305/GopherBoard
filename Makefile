.PHONY: mongo backend frontend test race

mongo:
	docker compose up -d mongo

backend:
	# Uses the Stockfish in tools/stockfish if present; set MONGO_URI to use MongoDB.
	cd backend && if [ -f ../tools/stockfish/stockfish.exe ] && [ -z "$$STOCKFISH_PATH" ]; then export STOCKFISH_PATH=../tools/stockfish/stockfish.exe; fi; go run ./cmd/server

frontend:
	cd frontend && npm install && npm run dev

test:
	cd backend && go test ./...

# The race detector is the most useful tool when learning goroutines.
race:
	cd backend && go test -race ./...
