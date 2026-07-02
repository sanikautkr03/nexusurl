package routes

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

func NewReverseProxy(target string) (gin.HandlerFunc, error) {
	proxy, err := newReverseProxy(target)
	if err != nil {
		return nil, err
	}

	return func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	}, nil
}

func newReverseProxy(target string) (*httputil.ReverseProxy, error) {
	targetURL, err := url.Parse(target)
	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		trimmedPath := strings.TrimPrefix(req.URL.Path, "/auth")
		if trimmedPath == "" {
			trimmedPath = "/"
		}
		req.URL.Path = strings.TrimRight(targetURL.Path, "/") + trimmedPath
		req.Host = targetURL.Host
	}

	return proxy, nil
}
