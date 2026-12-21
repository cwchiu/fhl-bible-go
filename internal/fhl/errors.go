package fhl

import "errors"

var (
	ErrInvalidQuery                 = errors.New("invalid qb query")
	ErrUnexpectedStatus             = errors.New("unexpected HTTP status")
	ErrInvalidContentType           = errors.New("invalid response content type")
	ErrResponseTooLarge             = errors.New("response body exceeds size limit")
	ErrInvalidJSON                  = errors.New("invalid JSON response")
	ErrAPIStatus                    = errors.New("unsuccessful FHL API status")
	ErrInvalidResponse              = errors.New("invalid qb response")
	ErrInvalidCommentaryQuery       = errors.New("invalid sc query")
	ErrInvalidSCResponse            = errors.New("invalid sc response")
	ErrInvalidWordsQuery            = errors.New("invalid qp query")
	ErrInvalidQPResponse            = errors.New("invalid qp response")
	ErrInvalidSearchQuery           = errors.New("invalid se query")
	ErrInvalidSEResponse            = errors.New("invalid se response")
	ErrInvalidDictQuery             = errors.New("invalid sd query")
	ErrInvalidSDResponse            = errors.New("invalid sd response")
	ErrInvalidCommentarySearchQuery = errors.New("invalid ssc query")
	ErrInvalidSSCResponse           = errors.New("invalid ssc response")
	ErrCommentarySearchTooMany      = errors.New("commentary search matched too many records")
	ErrInvalidTopicQuery            = errors.New("invalid st query")
	ErrInvalidSTResponse            = errors.New("invalid st response")
	ErrInvalidApocryphaQuery        = errors.New("invalid apocrypha query")
	ErrInvalidQSubResponse          = errors.New("invalid qsub response")
	ErrInvalidSESubResponse         = errors.New("invalid sesub response")
)
