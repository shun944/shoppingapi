package apperrors

type ErrCode string

const (
	Unkown ErrCode = "U000"

	// service
	GetDataFailed ErrCode = "S001"
	NAData        ErrCode = "S002"

	// controller
	InvalidQueryParam   ErrCode = "C001"
	ReqBodyDecodeFailed ErrCode = "C002"
)
