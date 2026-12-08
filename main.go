package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// create a router to define the application's build
	router := gin.Default()

	// load out html templates
	router.LoadHTMLGlob("templates/*")

	// define the route handler; We will create a route for the index page and a inline route handler
	router.GET("/", func(c *gin.Context) {
		// call the html method of our context (gin.Context) to render a template
		// Set the HTTP status to 200 (OK), use the index.html template, and pass the data index.html uses. So, title.
		c.HTML(http.StatusOK, "index.html", gin.H{"title": "Home Page"})
	},
	)

	router.Run()
}
