package main

import (
	_ "embed"
	"fmt"
	"github.com/vlaDMR-duk/URL---Shortener-with-Go/handler"
	"github.com/vlaDMR-duk/URL---Shortener-with-Go/store"
	"github.com/gin-gonic/gin"
)

// index.html derleme sırasında programın içine gömülür
//go:embed index.html
var indexPage []byte

func main() {
	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.Data(200, "text/html; charset=utf-8", indexPage)
	})

	r.POST("/create-short-url", func(c *gin.Context) {
		handler.CreateShortUrl(c)
	})

	r.GET("/:shortUrl", func(c *gin.Context) {
		handler.HandleShortUrlRedirect(c)
	})

	// Note that store initialization happens here
	store.InitializeStore()

	err := r.Run(":9808")
	if err != nil {
		panic(fmt.Sprintf("Failed to start the web server - Error: %v", err))
	}

}