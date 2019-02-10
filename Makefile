.PHONY: build clean deploy

build:
	env GOOS=linux go build -ldflags="-s -w" -o bin/main main.go

clean:
	rm -rf ./bin

deploy: clean build
	sls deploy --verbose --env local

test:
	~/go/bin/godotenv -f .env.local go test -count=1