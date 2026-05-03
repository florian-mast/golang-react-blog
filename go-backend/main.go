package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

type post struct {
    ID     string  `json:"id"`
    Title  string  `json:"title"`
    Content  string `json:"content"`
    PublishedDate string `json:"publishedDate"`
}

var posts = []post{
    {ID: "1", Title: "Blue Train", Content: "John Coltrane", PublishedDate: "04.05.2026"},
    {ID: "2", Title: "Jeru", Content: "Gerry Mulligan", PublishedDate: "02.04.2026"},
    {ID: "3", Title: "Sarah Vaughan and Clifford Brown", Content: "Sarah Vaughan", PublishedDate: "23.04.2026"},
}

// getPosts - list of all postss as JSON.
func getPosts(c *gin.Context) {
    c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
    c.IndentedJSON(http.StatusOK, posts)
}

// postPost -  adds an post from JSON received in the request body.
func postPost(c *gin.Context) {
    var newPost post

    // Call BindJSON to bind the received JSON to
    // newPosts.
    if err := c.BindJSON(&newPost); err != nil {
        return
    }

    // Add the new album to the slice.
    posts = append(posts, newPost)
    c.IndentedJSON(http.StatusCreated, newPost)
}

// getPostByID locates the post whose ID value matches the id
// parameter sent by the client, then returns that album as a response.
func getPostByID(c *gin.Context) {
    id := c.Param("id")

    // Loop over the list of albums, looking for
    // an post whose ID value matches the parameter.
    for _, a := range posts {
        if a.ID == id {
            c.IndentedJSON(http.StatusOK, a)
            return
        }
    }
    c.IndentedJSON(http.StatusNotFound, gin.H{"message": "post not found"})
}

func main() {
  router := gin.Default()
  router.GET("/ping", func(c *gin.Context) {
    c.JSON(200, gin.H{
      "message": "pong",
    })
  })


  router.GET("/posts", getPosts);
  router.GET("/posts/:id", getPostByID)

  router.POST("/post", postPost)


  router.Run() // listens on 0.0.0.0:8080 by default
}