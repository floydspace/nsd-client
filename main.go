package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"

	"./nsdclient"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/external"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/s3manager"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
)

func main() {
	lambda.Start(Handler)
}

// Handler is our lambda handler invoked by the `lambda.Start` function call
func Handler(ctx context.Context, event events.APIGatewayProxyRequest) (response events.APIGatewayProxyResponse, _ error) {
	godotenv.Load(".env.local")
	godotenv.Load()

	// Provide success response by default due to avoid telegram retry request
	response = events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       "ok",
	}

	update, err := parseTgbotBody(event.Body)
	if err != nil {
		log.Errorf("unable to parse body, %v", err)
		return
	}

	if update.Message == nil {
		response.Body = "no message, ignore"
		return
	}

	bot, err := tgbotapi.NewBotAPI(os.Getenv("TGBOT_API_TOKEN"))
	if err != nil {
		log.Errorf("unable to instantinate a bot, %v", err)
		return
	}

	cfg, err := external.LoadDefaultAWSConfig(external.WithSharedConfigProfile("personal"))
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err.Error())
	}

	authCookies, err := fetchCookiesFromS3(cfg)
	// if err != nil {
	// 	log.Fatalf("unable to fetch cookies from S3, %v", err.Error())
	// }

	nc := nsdclient.New(authCookies)

	// securities, err := nc.FetchInstruments()
	// if err != nil {
	// 	log.Fatalf("unable to fetch securities, %v", err.Error())
	// }

	// log.Printf("%+v", securities)

	var companies []nsdclient.CompanyItem
	var isLogout bool
	var attempt int
	for ; attempt < 3; attempt++ {
		log.Printf("attempt N %v", attempt)
		companies, isLogout, err = nc.FetchCompanies()
		if isLogout {
			authCookies, err := nc.Login(os.Getenv("NSD_USERNAME"), os.Getenv("NSD_PASSWORD"))
			if err != nil {
				log.Fatalf("unable to login, %v", err.Error())
			}
			err = putCookiesToS3(cfg, authCookies)
			if err != nil {
				log.Fatalf("unable to put cookies to S3, %v", err.Error())
			}
			continue
		}
		if err != nil {
			log.Fatalf("unable to fetch companies, %v", err.Error())
		}
		break
	}

	log.Printf("%v", len(companies))

	msg := tgbotapi.NewMessage(update.Message.Chat.ID, update.Message.Text)
	msg.ReplyToMessageID = update.Message.MessageID

	_, err = bot.Send(msg)
	if err != nil {
		log.Errorf("unable to send a message, %v", err)
		return
	}

	return
}

func parseTgbotBody(body string) (update tgbotapi.Update, err error) {
	log.Info(body)
	err = json.Unmarshal([]byte(body), &update)
	return
}

func fetchCookiesFromS3(cfg aws.Config) (authCookies []*http.Cookie, err error) {
	cookiesBuffer := &aws.WriteAtBuffer{}

	_, err = s3manager.NewDownloader(cfg).Download(cookiesBuffer, &s3.GetObjectInput{
		Bucket: aws.String(os.Getenv("S3_BUCKET")),
		Key:    aws.String("auth_cookies.json"),
	})
	if err != nil {
		return
	}

	err = json.Unmarshal(cookiesBuffer.Bytes(), &authCookies)
	return
}

func putCookiesToS3(cfg aws.Config, authCookies []*http.Cookie) (err error) {
	cookiesBytes, _ := json.Marshal(authCookies)

	_, err = s3manager.NewUploader(cfg).Upload(&s3manager.UploadInput{
		Bucket: aws.String(os.Getenv("S3_BUCKET")),
		Key:    aws.String("auth_cookies.json"),
		Body:   bytes.NewReader(cookiesBytes),
	})

	return
}
