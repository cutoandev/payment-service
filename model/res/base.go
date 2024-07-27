package res

import "gitlab.com/greensys1/common/lang"

// Response struct for return
type Response struct {
  Status  int                    `json:"status,omitempty"`
  Message string                 `json:"message,omitempty"`
  Data    map[string]interface{} `json:"data,omitempty"`
}

// Message return Response model
func Message(httpCode int, path string, locale string) Response {
  return Response{
    Status:  httpCode,
    Message: string(lang.I18n().T(locale, path)),
  }
}

// Data return Response model with Data
func Data(httpCode int, path string, locale string, data map[string]interface{}) Response {
  return Response{
    Status:  httpCode,
    Message: string(lang.I18n().T(locale, path)),
    Data:    data,
  }
}
