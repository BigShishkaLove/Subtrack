package httperr

import "github.com/gin-gonic/gin"

type Renderer interface {
	Render(c *gin.Context, e *Error)
}

type RendererFunc func(c *gin.Context, e *Error)

func (f RendererFunc) Render(c *gin.Context, e *Error) { f(c, e) }

type Response struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors,omitempty"`
}

var JSONRenderer Renderer = RendererFunc(func(c *gin.Context, e *Error) {
	c.JSON(e.Status, Response{Code: e.Code, Message: e.Message, Errors: e.Fields})
})
