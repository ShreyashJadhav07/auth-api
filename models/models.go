package models

import "time"

const MinPasswordLength = 8

const JWTExpiration = 24 * time.Hour


type SignupRequest struct{
	Email string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"` 

}

type LoginRequest struct{
	Email string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type JWTClaims struct{
	Email string `json:"email"`

}
