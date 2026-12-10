.PHONY: fe be

fe:
	cd frontend && npm run dev

be:
	cd backend && go run ./src/main
