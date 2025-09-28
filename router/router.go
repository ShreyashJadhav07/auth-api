package router

import (
	"creationapi/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter () *gin.Engine{

	r:=gin.Default()

	authGroup:=r.Group("/api/auth")
	{
		authGroup.POST("/signup",handlers.SignupHandler)
		authGroup.POST("/login",handlers.LoginHandler)
		authGroup.POST("/logout",handlers.LogoutHandler)

	}

	return r
	



}

