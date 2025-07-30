package dto

import "github.com/AdenierOsorto/go-api-limiter/internal/limiter/entity"

type GetOverloadRS struct {
	// in: body
	Url    string `json:"url"`
	ApiKey string `json:"apiKey"`
	Chunk  int    `json:"Chunk"`
}

type PostOverloadRS struct {
	// in: body
	Body struct {
		Url      string      `json:"url"`
		ApiKey   string      `json:"apiKey"`
		Chunk    int         `json:"Chunk"`
		ReqTries int         `json:"reqTries"`
		Method   string      `json:"method"`
		ReqBody  interface{} `json:"reqBody"`
	}
}

func (r *PostOverloadRS) ToConvertPostOverload() entity.PostOverload {
	return entity.PostOverload{
		Url:      r.Body.Url,
		ApiKey:   r.Body.ApiKey,
		Chunk:    r.Body.Chunk,
		ReqTries: r.Body.ReqTries,
		Method:   r.Body.Method,
		ReqBody:  r.Body.ReqBody,
	}
}
