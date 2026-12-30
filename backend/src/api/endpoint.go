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

// HandleOption 定义 api.Handle / api.HandleWith 的可选配置项。
type HandleOption func(*handleOptions)

type fieldBinding struct {
	source    string // "param" 或 "query"
	key       string
	fieldName string
}

type resolvedFieldBinding struct {
	source string
	key    string
	index  []int
}

type handleOptions struct {
	maxBodyBytes int64
	optionalJSON bool
	bindings     []fieldBinding
}

// WithMaxBodyBytes 自定义 JSON 请求体大小上限（默认 64 KiB，适用于思维导图等大负载接口）。
func WithMaxBodyBytes(maxBytes int64) HandleOption {
	return func(o *handleOptions) {
		if maxBytes > 0 {
			o.maxBodyBytes = maxBytes
		}
	}
}

// WithOptionalJSON 允许请求体为空；仅当请求体非空时解析 JSON，非法 JSON 仍返回 400。
func WithOptionalJSON() HandleOption {
	return func(o *handleOptions) {
		o.optionalJSON = true
	}
}

// WithParam 声明将路径参数 c.Param(paramName) 绑定到 Req 的指定 string 字段（注册期预解析并强校验字段）。
func WithParam(paramName string, fieldName string) HandleOption {
	return func(o *handleOptions) {
		o.bindings = append(o.bindings, fieldBinding{
			source:    "param",
			key:       paramName,
			fieldName: fieldName,
		})
	}
}

// WithQuery 声明将查询参数 c.Query(queryName) 绑定到 Req 的指定 string 字段（注册期预解析并强校验字段）。
func WithQuery(queryName string, fieldName string) HandleOption {
	return func(o *handleOptions) {
		o.bindings = append(o.bindings, fieldBinding{
			source:    "query",
			key:       queryName,
			fieldName: fieldName,
		})
	}
}

// Handle 将统一签名的应用方法包装为 Gin HandlerFunc。
// 专注 JSON 请求体解析、路径/查询参数绑定、业务调用、统一错误输出与通用 Response 正常响应渲染。
func Handle[Req any, Resp any](fn EndpointFunc[Req, Resp], opts ...HandleOption) gin.HandlerFunc {
	return HandleWith(fn, nil, opts...)
}

// HandleWith 在 Handle 基础上支持通过 bind 回调从 gin.Context 填充需要自定义校验或转换的请求参数。
// 执行顺序：JSON 解码 -> WithParam/WithQuery 字段绑定 -> bind 回调 -> 调用 fn -> 统一响应渲染。
func HandleWith[Req any, Resp any](
	fn EndpointFunc[Req, Resp],
	bind func(c *gin.Context, req *Req) error,
	opts ...HandleOption,
) gin.HandlerFunc {
	cfg := handleOptions{
		maxBodyBytes: defaultMaxJSONBodyBytes,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	reqType := reflect.TypeFor[Req]()
	resolvedBindings := resolveFieldBindings(reqType, cfg.bindings)
	errCode := resolveBindErrorCode[Req]()
	needJSON := hasJSONFields(reqType)
	respIsEmpty := !hasJSONFields(reflect.TypeFor[Resp]())

	return func(c *gin.Context) {
		if fn == nil {
			WriteError(c, nil)
			return
		}

		var req Req
		if needJSON {
			if !cfg.optionalJSON || (c.Request != nil && c.Request.Body != nil && c.Request.ContentLength != 0) {
				decoded, err := decodeJSONBody[Req](c.Writer, c.Request, cfg.maxBodyBytes, errCode)
				if err != nil {
					if !(cfg.optionalJSON && apperr.IsKind(err, apperr.KindEmptyRequestBody)) {
						WriteError(c, err)
						return
					}
				} else {
					req = decoded
				}
			}
		}

		if len(resolvedBindings) > 0 {
			val := reflect.ValueOf(&req).Elem()
			for _, b := range resolvedBindings {
				if b.source == "query" {
					val.FieldByIndex(b.index).SetString(c.Query(b.key))
				} else {
					val.FieldByIndex(b.index).SetString(c.Param(b.key))
				}
			}
		}

		if bind != nil {
			if err := bind(c, &req); err != nil {
				WriteError(c, err)
				return
			}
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

func resolveFieldBindings(reqType reflect.Type, bindings []fieldBinding) []resolvedFieldBinding {
	if len(bindings) == 0 {
		return nil
	}
	if reqType == nil || reqType.Kind() != reflect.Struct {
		panic("api.WithParam/WithQuery requires struct Req type")
	}
	resolved := make([]resolvedFieldBinding, 0, len(bindings))
	for _, b := range bindings {
		field, ok := reqType.FieldByName(b.fieldName)
		if !ok || !field.IsExported() || field.Type.Kind() != reflect.String {
			panic("api.WithParam/WithQuery invalid string field: " + reqType.String() + "." + b.fieldName)
		}
		resolved = append(resolved, resolvedFieldBinding{
			source: b.source,
			key:    b.key,
			index:  field.Index,
		})
	}
	return resolved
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
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return zero, apperr.Of(apperr.KindRequestBodyTooLarge, err)
		}
		if errors.Is(err, io.EOF) {
			return zero, bindError(apperr.KindEmptyRequestBody, errCode, err)
		}
		return zero, bindError(apperr.KindInvalidRequestBody, errCode, err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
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
	for field := range t.Fields() {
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
