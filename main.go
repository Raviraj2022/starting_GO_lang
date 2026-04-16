package main

import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

type User struct{
	ID        int               `json:"id"`
	Name      string             `json:name`
}

var users = []User{}
var idCounter = 1

func main(){
	r := gin.Default()

	r.POST("/user", func(c *gin.Context){
		var user User
		c.BindJSON(&user)

		user.ID = idCounter
		idCounter++
		users = append(users, user)
		c.JSON(http.StatusCreated, user)
	})
	r.GET("/users", func(c *gin.Context){
		c.JSON(http.StatusOK, users)
	})

	r.PUT("/user/:id", func(c *gin.Context){
		id, _ := strconv.Atoi(c.Param("id"))
		var updated User
		c.BindJSON(&updated)

		for i, u := range users {
			if u.ID == id {
				users[i].Name = updated.Name
				c.JSON(http.StatusOK, users[i])
				return;
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error":"User Not Found"})
	})

	r.DELETE("/user/:id", func(c *gin.Context){
		id, _ := strconv.Atoi(c.Param("id"))

		for i, u := range users{
			if u.ID == id{
                users = append(users[:i], users[i+1:]...)
				c.JSON(http.StatusOK, gin.H{"message" : "Deleted"})
			  return
	}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "User Not Found"})
	})

	r.Run(":8080")
}