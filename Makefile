.PHONY: build
build:
	env GOOS=linux go build -ldflags="-s -w" -o bin/main main.go

.PHONY: clean
clean:
	rm -rf ./bin

.PHONY: deploy
deploy: clean build
	sls deploy --verbose --env local

.PHONY: test
test:
	~/go/bin/godotenv -f .env.local go test -count=1
