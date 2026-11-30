// Package handler HTTP 处理器; 对外 JSON 一律 camelCase, 外层 { code, data, msg }
package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"random-api-go/service"

	"github.com/woodchen-ink/go-web-utils/resputil"
)

// 对外业务码
const (
	CodeInvalidRequest = 40001
	CodeUnauthorized   = 40101
	CodeCSRFFailed     = 40301
	CodeNotFound       = 40401
	CodeConflict       = 40901
	CodeRateLimited    = 42901
	CodeInternal       = 50001
	CodeUpstreamFailed = 50201
)

const bodyLimit = 1 << 20

// Handler 所有 HTTP 处理器共享的依赖
type Handler struct {
	svc *service.Services
}

func New(svc *service.Services) *Handler {
	return &Handler{svc: svc}
}

func ok(w http.ResponseWriter, data any) {
	resputil.OK(w, data)
}

var empty = struct{}{}

// fail 服务层错误映射为对外业务码; 原始原因只进日志
func fail(w http.ResponseWriter, r *http.Request, err error) {
	if e := service.AsError(err); e != nil {
		switch e.Kind {
		case service.KindInvalid:
			resputil.FailStatus(w, http.StatusBadRequest, CodeInvalidRequest, e.Msg)
		case service.KindNotFound:
			resputil.FailStatus(w, http.StatusNotFound, CodeNotFound, e.Msg)
		case service.KindConflict:
			resputil.FailStatus(w, http.StatusConflict, CodeConflict, e.Msg)
		case service.KindUpstream:
			log.Printf("%s %s 上游失败: %s", r.Method, r.URL.Path, e.Reason)
			resputil.FailStatus(w, http.StatusBadGateway, CodeUpstreamFailed, e.Msg)
		}
		return
	}
	log.Printf("%s %s 内部错误: %v", r.Method, r.URL.Path, err)
	resputil.FailStatus(w, http.StatusInternalServerError, CodeInternal, "internal error")
}

// decode 解析 JSON 请求体; 失败统一 40001, 不把解析报错回给前端
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, bodyLimit)).Decode(dst); err != nil {
		resputil.FailStatus(w, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
		return false
	}
	return true
}

// pathID 读取路由里的 {id}
func pathID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		resputil.FailStatus(w, http.StatusNotFound, CodeNotFound, "not found")
		return 0, false
	}
	return uint(id), true
}
