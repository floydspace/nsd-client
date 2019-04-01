package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"bitbucket.org/VictorKorzunin/nsd-client-bot/nsdclient"
	"bitbucket.org/VictorKorzunin/nsd-client-bot/tghelper"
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

	tg, ok := tghelper.New(event.Body)
	if !ok {
		return
	}

	if tg.NoMessage() {
		response.Body = "no message, ignore"
		return
	}

	if tg.IsMessageFromBot() {
		response.Body = "user is bot, ignore"
		return
	}

	cfg, err := external.LoadDefaultAWSConfig(external.WithSharedConfigProfile("default"))
	if err != nil {
		log.Errorf("unable to load SDK config, %v", err.Error())
		return
	}

	authCookies, _ := fetchCookiesFromS3(cfg)
	nc := nsdclient.New(authCookies)

	tg.AddCommandHandler("start", func(update tgbotapi.Update) *tgbotapi.MessageConfig {
		text := fmt.Sprintf("Привет, %s. Меня зовут НРД бот. "+
			"У меня ты можешь попросить информацию о ценных бумагах и их эмитентах "+
			"из официальной базы Национального Расчетного Депозитария.\n"+
			"Ты можешь получить список доступных действий по комманде /help.",
			update.Message.From.String(),
		)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
		return &msg
	})

	tg.AddCommandHandler("help", func(update tgbotapi.Update) *tgbotapi.MessageConfig {
		text := "Cписок доступных комманд:\n" +
			"/start - показать приветствие.\n" +
			"/help - ты уже знаешь эту комманду.\n" +
			"/search <input> - поиск ценной бумаги."
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
		return &msg
	})

	tg.AddCommandHandler("search", func(update tgbotapi.Update) *tgbotapi.MessageConfig {
		args := update.Message.CommandArguments()

		text := "Найденные ценные бумаги:"
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
		if len(args) > 2 {
			var instruments []nsdclient.InstrumentItem
			var isLogout bool
			var attempt int
			for ; attempt < 3; attempt++ {
				log.Debugf("attempt N %v", attempt)
				instruments, isLogout, err = nc.FetchInstruments(&args)
				if isLogout {
					authCookies, err := nc.Login(os.Getenv("NSD_USERNAME"), os.Getenv("NSD_PASSWORD"))
					if err != nil {
						log.Errorf("unable to login, %v", err.Error())
						return nil
					}
					err = putCookiesToS3(cfg, authCookies)
					if err != nil {
						log.Errorf("unable to put cookies to S3, %v", err.Error())
						return nil
					}
					continue
				}
				if err != nil {
					log.Errorf("unable to fetch instruments, %v", err.Error())
					return nil
				}
				break
			}

			var rows [][]tgbotapi.InlineKeyboardButton
			for _, instrument := range instruments {
				rows = append(rows, tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData(instrument.InstrumentName, strconv.Itoa(instrument.ID)),
				))
			}

			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
		} else {
			msg.Text = "Введи не менее 3 символов для поиска."
		}

		return &msg
	})

	tg.AddCommandHandler("search", func(update tgbotapi.Update) *tgbotapi.MessageConfig {
		args := update.Message.CommandArguments()

		text := "Найденные эмитенты:"
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
		if len(args) > 2 {
			var companies []nsdclient.CompanyItem
			var isLogout bool
			var attempt int
			for ; attempt < 3; attempt++ {
				log.Debugf("attempt N %v", attempt)
				companies, isLogout, err = nc.FetchCompanies(&args)
				if isLogout {
					authCookies, err := nc.Login(os.Getenv("NSD_USERNAME"), os.Getenv("NSD_PASSWORD"))
					if err != nil {
						log.Errorf("unable to login, %v", err.Error())
						return nil
					}
					err = putCookiesToS3(cfg, authCookies)
					if err != nil {
						log.Errorf("unable to put cookies to S3, %v", err.Error())
						return nil
					}
					continue
				}
				if err != nil {
					log.Errorf("unable to fetch instruments, %v", err.Error())
					return nil
				}
				break
			}

			var rows [][]tgbotapi.InlineKeyboardButton
			for _, company := range companies {
				rows = append(rows, tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData(company.ShortNameNoLegal, strconv.Itoa(company.ID)),
				))
			}

			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
		} else {
			msg.Text = "Введи не менее 3 символов для поиска."
		}

		return &msg
	})

	ok = tg.HandleCommand()
	if !ok {
		log.Error("unable to handle command")
	}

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
