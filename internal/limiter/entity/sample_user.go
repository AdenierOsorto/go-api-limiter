package entity

type PostOverload struct {
	Url           string
	Urls          []string
	ApiKey        string
	Chunk         int
	ReqTries      int
	Method        string
	Authorization string
	MultiURLS     bool
	ReqBody       interface{}
}

type PostReadAndAsyncFile struct {
	Url      string
	ApiKey   string
	FilePath string
}
