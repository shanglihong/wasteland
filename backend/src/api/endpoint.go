package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
	"github.com/shanglihong/wasteland/backend/src/common/apperr"
)

const (
	// CodeOK 表示 HTTP 业务请求成功时的统一响应码。
	CodeOK = "OK"

	defaultMaxJSONBodyBytes     int64 = 64 << 10 // 64 KiB
	defaultInternalErrorMessage       = "服务内部错误，请稍后重试"
)

// Response 定义 HTTP 正常返回的通用外层响应对象。
type Response struct {
	Code string `json:"code"`
	Data any    `json:"data,omitempty"`
}

// ResponseErr 定义 HTTP 异常返回的通用错误响应对象。
type ResponseErr struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// EndpointFunc 定义统一的应用层调用签名：ctx + req -> (resp, error)。
type EndpointFunc[Req any, Resp any] func(ctx context.Context, req Req) (Resp, error)

type bindErrorCoder interface {
	BindErrorCode() string
}

var (
	jsonMarshalerType   = reflect.TypeFor[json.Marshaler]()
	jsonUnmarshalerType = reflect.TypeFor[json.Unmarshaler]()
)

// Handle 将统一签名的应用方法包装为 Gin HandlerFunc。
// 专注 JSON 请求体解析、业务调用、统一错误输出与通用 Response 正常响应渲染。
func Handle[Req any, Resp any](fn EndpointFunc[Req, Resp]) gin.HandlerFunc {
	errCode := resolveBindErrorCode[Req]()
	needJSON := hasJSONFields(reflect.TypeFor[Req]())
	respIsEmpty := !hasJSONFields(reflect.TypeFor[Resp]())

	return func(c *gin.Context) {
		if fn == nil {
			WriteError(c, nil)
			return
		}

		var req Req
		if needJSON {
			decoded, err := decodeJSONBody[Req](c.Writer, c.Request, defaultMaxJSONBodyBytes, errCode)
			if err != nil {
				WriteError(c, err)
				return
			}
			req = decoded
		}

		resp, err := fn(c.Request.Context(), req)
		if err != nil {
			WriteError(c, err)
			return
		}

		if respIsEmpty {
			WriteSuccess(c, nil)
			return
		}
		WriteSuccess(c, resp)
	}
}

// DecodeJSON 使用统一的大小限制与严格单对象规则解析请求体 JSON，供混合路径/查询参数处理器复用。
func DecodeJSON[T any](c *gin.Context) (T, error) {
	return decodeJSONBody[T](c.Writer, c.Request, defaultMaxJSONBodyBytes, resolveBindErrorCode[T]())
}

// DecodeJSONWithLimit 允许指定自定义请求体大小上限解析 JSON（用于思维导图等大负载接口）。
func DecodeJSONWithLimit[T any](c *gin.Context, maxBytes int64) (T, error) {
	if maxBytes <= 0 {
		maxBytes = defaultMaxJSONBodyBytes
	}
	return decodeJSONBody[T](c.Writer, c.Request, maxBytes, resolveBindErrorCode[T]())
}

// WriteSuccess 使用通用 Response 结构输出 200 OK JSON 响应（data 为 nil 时自动省略 data 字段）。
func WriteSuccess(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code: CodeOK,
		Data: data,
	})
}

// WriteError 将应用层错误统一转换为协议约定的标准 JSON 错误响应，绝不向客户端泄露底层原因。
func WriteError(c *gin.Context, err error) {
	spec := resolveHTTPError(err)
	c.JSON(spec.HTTPStatus, ResponseErr{
		Code:    spec.Code,
		Message: spec.Message,
	})
}

func decodeJSONBody[T any](w http.ResponseWriter, r *http.Request, maxBytes int64, errCode string) (T, error) {
	var zero T
	if r == nil || r.Body == nil {
		return zero, bindError(apperr.KindEmptyRequestBody, errCode, nil)
	}

	limitedBody := http.MaxBytesReader(w, r.Body, maxBytes)
	decoder := json.NewDecoder(limitedBody)

	var req T
	if err := decoder.Decode(&req); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return zero, apperr.Of(apperr.KindRequestBodyTooLarge, err)
		}
		if errors.Is(err, io.EOF) {
			return zero, bindError(apperr.KindEmptyRequestBody, errCode, err)
		}
		return zero, bindError(apperr.KindInvalidRequestBody, errCode, err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return zero, apperr.Of(apperr.KindRequestBodyTooLarge, err)
		}
		return zero, bindError(apperr.KindInvalidRequestBody, errCode, err)
	}
	return req, nil
}

func bindError(kind apperr.Kind, errCode string, cause error) *apperr.Error {
	appErr := apperr.Of(kind, cause)
	if errCode != "" && errCode != apperr.CodeInvalidParams {
		appErr.Code = errCode
	}
	return appErr
}

func resolveBindErrorCode[Req any]() string {
	var zero Req
	if coder, ok := any(zero).(bindErrorCoder); ok {
		if code := coder.BindErrorCode(); code != "" {
			return code
		}
	}
	if coder, ok := any(&zero).(bindErrorCoder); ok {
		if code := coder.BindErrorCode(); code != "" {
			return code
		}
	}
	return apperr.CodeInvalidParams
}

func hasJSONFields(t reflect.Type) bool {
	return hasJSONFieldsVisited(t, nil)
}

func hasJSONFieldsVisited(t reflect.Type, visited map[reflect.Type]bool) bool {
	if t == nil {
		return false
	}
	if implementsJSONCodec(t) {
		return true
	}
	if t.Kind() != reflect.Struct {
		return true
	}
	if visited[t] {
		return false
	}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if tag, ok := field.Tag.Lookup("json"); ok && tag == "-" {
			continue
		}
		if field.Anonymous {
			ft := field.Type
			for ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				if visited == nil {
					visited = make(map[reflect.Type]bool)
				}
				visited[t] = true
				if hasJSONFieldsVisited(ft, visited) {
					return true
				}
			}
		}
		if field.IsExported() {
			return true
		}
	}
	return false
}

func implementsJSONCodec(t reflect.Type) bool {
	if t.Implements(jsonMarshalerType) || t.Implements(jsonUnmarshalerType) {
		return true
	}
	ptr := reflect.PointerTo(t)
	return ptr.Implements(jsonMarshalerType) || ptr.Implements(jsonUnmarshalerType)
}
