package handlers

import (
	"creationapi/models"
	"creationapi/services"
	"creationapi/utils"

	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SignupHandler (c *gin.Context) {
	var req models.SignupRequest

	if err:=c.ShouldBindJSON(&req);
	err!=nil{
		c.JSON(http.StatusBadRequest,gin.H{
			"message":"Bad Request: Email and Password are required (password min 8 chars)",
			"status":"error",
		})
		return
	}


	if services.Store.CheckIfUserExists(req.Email){
		c.JSON(http.StatusConflict,gin.H{
			"message":"User Already Exists",
			"Status":"error",
		})

		return

	}
	hashedPassword,err:=services.HashPassword(req.Password)
	if err!=nil{
		log.Println("Error hashing Password:",err)
		c.JSON(http.StatusInternalServerError,gin.H{
			"message":"Internal Server Error"})
			return
		
	}

	services.Store.CreateUser(req.Email,hashedPassword)

	token, err :=utils.GenerateJWT(req.Email)
    if err != nil {
		log.Println("Error generating JWT:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not generate token"})
		return
	}

	utils.SetAuthCookie(c,token)


	c.JSON(http.StatusCreated,gin.H{
		"message":"User created and logged in successfully",
		"User":req.Email,
		"status":"success",


	})
}

func LoginHandler(c *gin.Context){
		var req models.LoginRequest

		if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Validation Failed: Email and Password are required",
			"status":  "error",
		})
		return


	}

	hashedPassword,exists:= services.GetHashedPassword(req.Email)
	if !exists || !services.CheckPasswordHash(req.Password,hashedPassword){
		c.JSON(http.StatusUnauthorized,gin.H{
			"message":"Invalid email or Password",
			"status":"error",
		})
		return
	}
	token, err := utils.GenerateJWT(req.Email)
	if err != nil {
		log.Println("Error generating JWT:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not generate token"})
		return
	}
	utils.SetAuthCookie(c, token)


	c.JSON(http.StatusOK,gin.H{
		"message":"Login Succesfully",
		"User":req.Email,
		"status":"success",
	})

}

func LogoutHandler(c *gin.Context) {
	utils.ClearAuthCookie(c)
	c.JSON(http.StatusOK, gin.H{
		"message": "Logout successful",
		"status":  "success",
	})
}

	






