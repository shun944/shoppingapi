package apperrors

import (
	"encoding/json"
	"errors"
	"net/http"
)

// エラー発生時のレスポンス処理を一括で
func ErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *AppError
	if !errors.As(err, &appErr) {
		appErr = &AppError{
			ErrCode: Unkown,
			Message: "An unknown error occurred",
			Err:     err,
		}
	}

	var statusCode int

	// TODO: errCodeに応じてステータスコードを設定
	statusCode = http.StatusInternalServerError

	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(appErr)

}
