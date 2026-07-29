package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)


var groupie = "https://groupietrackers.herokuapp.com/api"



func getGroupie( c *gin.Context) {

	resp, err := http.GET(groupie)
	err != nil {
c.IndentedJSON(http.StatusInternalServerError, gin.H{"error":err.Error()},)
return
	}
	
}

func main() {
	router :=gin.Default()
	router.GET("/groupie",getGroupie)

	router.Run("localhost:8080")
}