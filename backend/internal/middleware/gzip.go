package middleware

import (
	"compress/gzip"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// gzipResponseWriter wraps gin.ResponseWriter and compresses all body writes.
type gzipResponseWriter struct {
	gin.ResponseWriter
	writer *gzip.Writer
}

func (g *gzipResponseWriter) Write(data []byte) (int, error) {
	return g.writer.Write(data)
}

func (g *gzipResponseWriter) WriteString(s string) (int, error) {
	return g.writer.Write([]byte(s))
}

// Gzip compresses JSON responses for clients that accept gzip, reducing
// transfer size for list endpoints and the overview dashboard (typically
// 5-10x smaller payloads). Clients without Accept-Encoding: gzip pass through
// untouched.
func Gzip() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ctx.Request.Method == http.MethodHead ||
			!strings.Contains(ctx.GetHeader("Accept-Encoding"), "gzip") {
			ctx.Next()
			return
		}

		ctx.Header("Content-Encoding", "gzip")
		ctx.Header("Vary", "Accept-Encoding")

		gz, err := gzip.NewWriterLevel(ctx.Writer, gzip.DefaultCompression)
		if err != nil {
			ctx.Next()
			return
		}
		ctx.Writer = &gzipResponseWriter{ResponseWriter: ctx.Writer, writer: gz}
		defer func() {
			_ = gz.Close()
		}()
		ctx.Next()
	}
}
