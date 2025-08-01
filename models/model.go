package models

type GetShortenReq struct {
	Url string `json:"url"`
}
type GetShortenRes struct {
	Message     string `json:"message"`
	OriginalURL string `json:"original_url"`
	ShortCode   string `json:"short_code"`
}

type ErrRes struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
