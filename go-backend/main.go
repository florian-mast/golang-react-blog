package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

type post struct {
    ID     string  `json:"id"`
    Title  string  `json:"title"`
    Content  string `json:"content"`
    Excerpt string `json:"excerpt"`
    PublishedDate string `json:"publishedDate"`
}

var posts = []post{
    {ID: "1", Title: "Breaking news", Excerpt: "Suspendisse suscipit maximus mauris",
    Content: "Suspendisse suscipit maximus mauris. Curabitur commodo pretium eleifend. Nulla facilisi. Quisque nec ante diam. Integer a augue auctor lacus porta tincidunt eu a lacus. Cras a condimentum massa, commodo commodo dolor. Nulla non vulputate tellus. Suspendisse potenti. Sed pellentesque lacus nec viverra euismod. Duis id tempus eros. Praesent suscipit ipsum ut sodales dapibus. Curabitur fermentum tortor non felis ornare interdum. Duis vel tempor arcu. Aliquam vulputate gravida imperdiet.",
    PublishedDate: "04.05.2026"},
    {ID: "2", Title: "You will not believe this", Excerpt: "Aliquam erat volutpat", Content: "Aliquam erat volutpat. Cras sit amet lacinia eros. Nullam lacus tortor, sollicitudin quis ullamcorper a, tincidunt ac turpis. Curabitur cursus velit sit amet neque feugiat efficitur. Mauris orci massa, semper sit amet arcu vitae, dapibus laoreet justo. Aenean rutrum lacinia laoreet. Proin dapibus accumsan posuere. Nulla a consectetur lorem. Sed vel volutpat diam, quis lobortis mi. Maecenas euismod ex neque, id ullamcorper ex lobortis nec. Duis eget tincidunt lectus, et volutpat nisl. Morbi vitae tortor vel libero tristique euismod. Proin ullamcorper lobortis mauris, a pharetra sem rutrum eget. Proin accumsan, lorem eu faucibus finibus, quam neque varius nunc, id sollicitudin libero sem vitae tellus. ", PublishedDate: "02.04.2026"},
    {ID: "3", Title: "Absolutely Surprising", Excerpt: "Duis mi arcu, sollicitudin ac ante", Content: "Duis mi arcu, sollicitudin ac ante sed, bibendum tempor sapien. Nunc sit amet sagittis magna. Integer mollis diam in ultricies pharetra. Nunc porttitor, augue et tincidunt pretium, odio purus commodo augue, sit amet cursus nibh elit ac felis. Aliquam eget eros ac orci lacinia interdum feugiat quis orci. Nunc in purus iaculis elit scelerisque sollicitudin. Mauris pellentesque pretium purus in condimentum. Aenean cursus ac lorem et pellentesque. Phasellus bibendum augue vitae imperdiet tempor. Integer vitae venenatis ipsum, eu egestas quam. Nulla vitae faucibus ante. Ut tincidunt vehicula fermentum. ", PublishedDate: "23.04.2026"},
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