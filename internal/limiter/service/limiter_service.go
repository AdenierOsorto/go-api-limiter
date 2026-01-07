package service

import (
	"context"
	"sync"
	"time"

	utils "github.com/AdenierOsorto/go-api-limiter/goutils"
	"github.com/AdenierOsorto/go-api-limiter/internal/limiter/entity"
	"github.com/sanservices/apilogger/v2"
)

// GetThing gives you a thing from storage
func (s *Service) PostOverload(ctx context.Context, PostOverload entity.PostOverload) error {

	var wg sync.WaitGroup
	// sem := make(chan struct{}, PostOverload.Chunk) // dynamic concurrent DB calls

	i := 0
	for i < PostOverload.ReqTries {
		wg.Add(1)
		// sem <- struct{}{}
		go func(index int) {
			defer wg.Done()
			// defer func() { <-sem }()
			var respBody interface{}

			if PostOverload.Method == "GET" {
				startTime := time.Now()
				apilogger.Infof(ctx, apilogger.LogCatServiceOutput, `starting GET request to %s the number of request is: %d`, PostOverload.Url, index+1)

				err := utils.Get(PostOverload.Url, &respBody, PostOverload.ApiKey, PostOverload.Authorization)
				if err != nil {
					apilogger.Error(ctx, apilogger.LogCatServiceOutput, err)
					return
				}

				apilogger.Infof(ctx, apilogger.LogCatServiceOutput, `GET request #%d completed in %s`, index+1, time.Since(startTime).String())
			}
			if PostOverload.Method == "POST" {
				startTime := time.Now()
				if PostOverload.MultiURLS {
					apilogger.Infof(ctx, apilogger.LogCatServiceOutput, `starting POST request to %s the number of request is: %d`, PostOverload.Url, index+1)
					for _, url := range PostOverload.Urls {
						go func(gUrl string) {
							apilogger.Infof(ctx, apilogger.LogCatServiceOutput, `starting POST request to %s the number of request is: %d`, gUrl, index+1)
							err := utils.Get(gUrl, &respBody, PostOverload.ApiKey, PostOverload.Authorization)
							if err != nil {
								apilogger.Error(ctx, apilogger.LogCatServiceOutput, err)
								return
							}
							apilogger.Infof(ctx, apilogger.LogCatServiceOutput, `POST request %s #%d completed in %s`, gUrl, index+1, time.Since(startTime).String())
						}(url)
					}

				} else {
					err := utils.Post(PostOverload.Url, PostOverload.ReqBody, &respBody, PostOverload.ApiKey, PostOverload.Authorization)
					if err != nil {
						apilogger.Error(ctx, apilogger.LogCatServiceOutput, err)
						return
					}

				}
				apilogger.Infof(ctx, apilogger.LogCatServiceOutput, `POST request #%d completed in %s`, index+1, time.Since(startTime).String())
			}

		}(i)
		i++
	}

	wg.Wait()

	return nil

}

func (s *Service) PostReadAndAsyncFile(ctx context.Context, fileAsync entity.PostReadAndAsyncFile) error {
	var respBody interface{}

	file, err := utils.ReadCSVAsInterface(fileAsync.FilePath)
	if err != nil {
		apilogger.Error(ctx, apilogger.LogCatServiceOutput, err)
		return err
	}

	for _, v := range file {
		//"CampaignID","AdvocateEmail","Email","EventNumberReferee","EventNumberAdvocate"

		reqBody := map[string]interface{}{
			"email":                 v["Email"],
			"advocate_email":        v["AdvocateEmail"],
			"order_number_referee":  v["EventNumberReferee"],
			"order_number_advocate": v["EventNumberAdvocate"],
			"campaign_id":           v["CampaignID"],
		}

		err = utils.Post(fileAsync.Url, reqBody, &respBody, fileAsync.ApiKey, "")
		if err != nil {
			apilogger.Error(ctx, apilogger.LogCatServiceOutput, err)
			return err
		}
	}

	return nil
}
