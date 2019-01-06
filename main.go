package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"./nsdclient"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/external"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/s3manager"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load(".env.local")
	godotenv.Load()

	cfg, err := external.LoadDefaultAWSConfig(external.WithSharedConfigProfile("personal"))
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err.Error())
	}

	authCookies, err := fetchCookiesFromS3(cfg)
	if err != nil {
		log.Fatalf("unable to fetch cookies from S3, %v", err.Error())
	}

	nc := nsdclient.New(authCookies)

	authCookies, err = nc.Login(os.Getenv("NSD_USERNAME"), os.Getenv("NSD_PASSWORD"))
	if err != nil {
		log.Fatalf("unable to login, %v", err.Error())
	}

	// securities, err := nc.FetchInstruments()
	// if err != nil {
	// 	log.Fatalf("unable to fetch securities, %v", err.Error())
	// }

	// log.Printf("%+v", securities)

	companies, err := nc.FetchCompanies()
	if err != nil {
		log.Fatalf("unable to fetch companies, %v", err.Error())
	}

	log.Printf("%+v", companies)

	// cookiesBytes, _ := json.Marshal(authCookies)
	// cookiesReader := bytes.NewReader(cookiesBytes)

	// uploader := s3manager.NewUploader(cfg)

	// uploader.Upload(&s3manager.UploadInput{
	// 	Bucket: aws.String("nsdclient"),
	// 	Key:    aws.String("auth_cookies.json"),
	// 	Body:   cookiesReader,
	// })

	// svc := dynamodb.New(cfg)

	// Build the request with its input parameters
	// req := svc.GetItemRequest(&dynamodb.GetItemInput{
	// 	TableName: aws.String("Instruments"),
	// 	Key: map[string]dynamodb.AttributeValue{
	// 		"ISIN": {
	// 			S: aws.String("RU0009029540"),
	// 		},
	// 	},
	// })

	// av, err := dynamodbattribute.MarshalMap(authCookies)
	// if err != nil {
	// 	panic("Got error marshalling map: " + err.Error())
	// }

	// // Create item in table Movies
	// input := &dynamodb.PutItemInput{
	// 	Item:      av,
	// 	TableName: aws.String("Auth"),
	// }

	// req := svc.PutItemRequest(input)

	// // Send the request, and get the response or error back
	// resp, err := req.Send()
	// if err != nil {
	// 	panic("failed to put item, " + err.Error())
	// }

	// fmt.Println("Response", resp)

	// nsdClient := newNsdClient(cookies)

	// body := url.Values{
	// 	"_csrf":               {token},
	// 	"LoginForm[username]": {os.Getenv("NSD_USERNAME")},
	// 	"LoginForm[password]": {os.Getenv("NSD_PASSWORD")},
	// }

	// req, err := http.NewRequest("POST", "https://nsddata.ru/ru", strings.NewReader(body.Encode()))
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_14_2) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/71.0.3578.98 Safari/537.36")
	// res, err := nsdClient.Do(req)

	// if err != nil {
	// 	log.Fatal(err)
	// }
	// defer res.Body.Close()

	// if res.StatusCode != 200 {
	// 	log.Fatalf("status code error: %d %s", res.StatusCode, res.Status)
	// }

	// result, err := ioutil.ReadAll(res.Body)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fmt.Println(string(result))
}

func fetchCookiesFromS3(cfg aws.Config) (authCookies []*http.Cookie, err error) {
	cookiesBuffer := &aws.WriteAtBuffer{}

	downloader := s3manager.NewDownloader(cfg)
	_, err = downloader.Download(cookiesBuffer, &s3.GetObjectInput{
		Bucket: aws.String("nsdclient"),
		Key:    aws.String("auth_cookies.json"),
	})
	if err != nil {
		return
	}

	err = json.Unmarshal(cookiesBuffer.Bytes(), &authCookies)
	return
}
