package url

import "time"

type Url struct {
	ID        int64
	UserID    int64
	LongUrl   string
	ShortCode string
	CreatedAt time.Time
}

type UrlCreationRequest struct {
	Longurl string `json:"long_url"`
}

type DeleteUrlRequest struct {
	ShortCode string `json:"short_code"`
}

type UrlFetchResponse struct {
	ID        string
	UserId    string
	Longurl   string
	ShortCode string
	CreateAt  time.Time
}

type UrlCreationResponse struct {
	ShortURL string `json:"short_url"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
