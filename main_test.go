package main

import (
	"encoding/json"
	"log"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/djhworld/go-lambda-invoke/golambdainvoke"
)

func TestApp(t *testing.T) {
	response, err := golambdainvoke.Run(8001, "payload")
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
