package main

import (
	"encoding/json"
	"log"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/djhworld/go-lambda-invoke/golambdainvoke"
)

func TestApp(t *testing.T) {
	response, err := golambdainvoke.Run(golambdainvoke.Input{
		Port: 8001,
		Payload: events.APIGatewayProxyRequest{
			Body: `{
				"message": {
					"chat": { "id": 391551269 },
					"from": { "is_bot": false, "username": "Test User" },
					"text": "/search кольцо", 
					"entities": [{"type": "bot_command", "offset": 0, "length": 7}]
				}
			}`,
		},
	})
	if err != nil {
		log.Println(err)
		t.FailNow()
	}

	var actual events.APIGatewayProxyResponse
	if err = json.Unmarshal(response, &actual); err != nil {
		log.Println(err)
		t.FailNow()
	}

	if actual.StatusCode != 200 {
		log.Println(actual)
		t.FailNow()
	}
}
