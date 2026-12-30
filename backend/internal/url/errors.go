package url

import "net/http"

// Error is an error that is safe to show to the user, with its HTTP status.
// Any other error is logged and sent as a generic 500.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

var (
	ErrInvalidBody        = &Error{http.StatusBadRequest, "invalid request body"}
	ErrInvalidURL         = &Error{http.StatusBadRequest, "url not valid"}
	ErrInvalidScheme      = &Error{http.StatusBadRequest, "URL must start with http:// or https://"}
	ErrInvalidHostName    = &Error{http.StatusBadRequest, "invalid host name"}
	ErrUserInfoNotAllowed = &Error{http.StatusBadRequest, "URL must not contain a username or password"}
	ErrSelfReference      = &Error{http.StatusBadRequest, "URL cannot point to this shortener"}
	ErrURLAlreadyExists   = &Error{http.StatusConflict, "you have already shortened this URL"}
	ErrInternal           = &Error{http.StatusInternalServerError, "internal server error"}
	ErrURLNotFound        = &Error{http.StatusNotFound, "short URL not found"}
	ErrorNoRowsAffected   = &Error{http.StatusNotFound, "no rows found"}
)
